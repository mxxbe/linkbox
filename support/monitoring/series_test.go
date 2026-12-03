package monitoring

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"app/models"
)

var noon = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

func check(id int64, ago time.Duration, ok bool, ms int64) models.Check {
	c := models.Check{ID: id, OK: ok, CreatedAt: noon.Add(-ago)}
	if ms > 0 {
		c.ResponseMs = ptr(ms)
	}

	return c
}

func TestBucketizeKeepsEmptyStepsAndIgnoresOldChecks(t *testing.T) {
	checks := []models.Check{
		check(1, 90*time.Minute, true, 100),
		check(2, 55*time.Minute, true, 300),
		check(3, 10*time.Minute, false, 0),
		check(4, 3*time.Hour, true, 999), // outside a 1 hour range
	}

	points := Bucketize(checks, Range{"1h", time.Hour, 10 * time.Minute}, noon)

	if len(points) != 6 {
		t.Fatalf("want 6 points, got %d", len(points))
	}
	if !points[0].T.Equal(noon.Add(-time.Hour)) {
		t.Errorf("first bucket starts at %v", points[0].T)
	}

	total := 0
	for _, p := range points {
		total += p.Checks
	}
	if total != 2 {
		t.Errorf("only the two checks inside the hour should count, got %d", total)
	}

	last := points[5]
	if last.Checks != 1 || last.Failed != 1 || last.Avg != nil {
		t.Errorf("the failed check has no time, got %+v", last)
	}
	if points[1].Checks != 0 || points[1].Avg != nil {
		t.Errorf("empty step should stay empty, got %+v", points[1])
	}
}

func TestBucketizeAveragesAndP99PerStep(t *testing.T) {
	checks := []models.Check{
		check(1, 5*time.Minute, true, 100),
		check(2, 4*time.Minute, true, 200),
		check(3, 3*time.Minute, true, 900),
	}

	points := Bucketize(checks, Range{"1h", time.Hour, 10 * time.Minute}, noon)
	step := points[5]

	if *step.Avg != 400 || *step.P99 != 900 || *step.Max != 900 {
		t.Errorf("unexpected step %+v", step)
	}
}

func TestHistogramBinsAreHalfOpen(t *testing.T) {
	checks := []models.Check{
		check(1, 0, true, 49), check(2, 0, true, 50), check(3, 0, true, 99),
		check(4, 0, true, 100), check(5, 0, true, 2000), check(6, 0, false, 0),
	}

	counts := map[string]int{}
	for _, bin := range Histogram(checks) {
		counts[bin.Label] = bin.Count
	}

	want := map[string]int{"<50": 1, "<100": 2, "<200": 1, "2k+": 1}
	for label, n := range want {
		if counts[label] != n {
			t.Errorf("bin %s = %d, want %d (all: %v)", label, counts[label], n, counts)
		}
	}
}

func TestAveragePhasesSplitsWaitAndDownload(t *testing.T) {
	c := models.Check{ResponseMs: ptr(int64(300)), TTFBMs: ptr(int64(250)), DNSMs: ptr(int64(20)), ConnectMs: ptr(int64(30)), TLSMs: ptr(int64(40))}
	withoutTimings := models.Check{ResponseMs: ptr(int64(999))}

	phases := AveragePhases([]models.Check{c, withoutTimings})

	want := Phases{DNS: 20, Connect: 30, TLS: 40, Wait: 160, Download: 50, Samples: 1}
	if phases != want {
		t.Errorf("got %+v, want %+v", phases, want)
	}
}

func TestIncidentsGroupFailedRuns(t *testing.T) {
	checks := []models.Check{
		check(1, 60*time.Minute, true, 100),
		check(2, 50*time.Minute, false, 0),
		check(3, 40*time.Minute, false, 0),
		check(4, 30*time.Minute, true, 100),
		check(5, 10*time.Minute, false, 0),
	}
	checks[1].StatusCode = ptr(503)

	incidents := Incidents(checks, noon)

	if len(incidents) != 2 {
		t.Fatalf("want 2 incidents, got %+v", incidents)
	}

	ongoing, past := incidents[0], incidents[1]
	if ongoing.End != nil || ongoing.Seconds != 600 {
		t.Errorf("ongoing incident: %+v", ongoing)
	}
	if past.End == nil || past.Seconds != 20*60 || past.Checks != 2 || past.Reason != "HTTP 503" {
		t.Errorf("past incident: %+v", past)
	}
}

func TestRangeForFallsBackTo24Hours(t *testing.T) {
	if RangeFor("nonsense").Key != "24h" || RangeFor("7d").Key != "7d" {
		t.Fatal("unexpected range")
	}
}

func TestInternalAddressesAreRefusedAtConnectTime(t *testing.T) {
	for _, address := range []string{"127.0.0.1:80", "10.0.0.1:443", "169.254.169.254:80", "[::1]:80", "[::ffff:127.0.0.1]:80", "100.64.1.1:80"} {
		if err := refuseInternal("tcp", address, nil); err == nil {
			t.Errorf("%s should be refused", address)
		}
	}

	if err := refuseInternal("tcp", "93.184.216.34:443", nil); err != nil {
		t.Errorf("public address refused: %v", err)
	}
}

func TestTracingTransportRecordsTimingsAndCertificate(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "testy")
		time.Sleep(20 * time.Millisecond)
		_, _ = w.Write([]byte("hello"))
	}))
	defer server.Close()

	tr := &trace{started: time.Now()}
	transport := &tracingTransport{base: server.Client().Transport.(*http.Transport), trace: tr}

	res, err := (&http.Client{Transport: transport}).Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()

	if tr.ttfb < 20*time.Millisecond {
		t.Errorf("ttfb %v should include the handler's wait", tr.ttfb)
	}
	if tr.tls <= 0 || tr.connect <= 0 {
		t.Errorf("tls %v connect %v should be measured", tr.tls, tr.connect)
	}
	if tr.certEnds == nil || tr.last == nil || tr.last.Header.Get("Server") != "testy" || tr.last.Proto == "" || tr.redirects != 1 {
		t.Errorf("unexpected trace %+v", tr)
	}
	if tr.remoteIP != "127.0.0.1" || tr.tlsName == "" || tr.issuer == "" {
		t.Errorf("ip %q tls %q issuer %q should be recorded", tr.remoteIP, tr.tlsName, tr.issuer)
	}
}

func TestPageTitleIsCleaned(t *testing.T) {
	body := []byte("<html><head>\n<TITLE>\n  Hello &amp;   World \n</TITLE></head></html>")

	if got := pageTitle(body); got != "Hello & World" {
		t.Errorf("got %q", got)
	}
	if got := pageTitle([]byte("no title here")); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestFinalURLOnlyWhenRedirected(t *testing.T) {
	same, _ := url.Parse("https://a.test/x?token=1")
	moved, _ := url.Parse("https://user:pw@b.test/y?secret=2#frag")

	if finalURL("https://a.test/x", same) != nil {
		t.Error("same address should give nothing")
	}
	if got := finalURL("https://a.test/x", moved); got == nil || *got != "https://b.test/y" {
		t.Errorf("got %v", got)
	}
}

func TestDescribeDropsTheLibraryPrefix(t *testing.T) {
	err := errors.New("httpclient: the request to https://a.test failed: remote error: tls: internal error")

	if got := describe(err, 10*time.Second); got != "remote error: tls: internal error" {
		t.Errorf("got %q", got)
	}
	if got := describe(errors.New("plain"), time.Second); got != "plain" {
		t.Errorf("got %q", got)
	}
}
