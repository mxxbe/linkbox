package monitoring

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.laravel.com/httpclient"

	"app/models"
)

const titleScanSize = 128 << 10

// ProbeSettings come from the environment, see services.New.
type ProbeSettings struct {
	// Timeout is how long one probe may take, from DNS lookup to the last byte.
	Timeout time.Duration
	// UserAgent tells the probed site who is calling.
	UserAgent string
}

var titlePattern = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// cacheHeaders are the response headers that CDNs use to say whether they served from cache.
var cacheHeaders = []string{"CF-Cache-Status", "X-Cache", "X-Cache-Status", "X-Vercel-Cache"}

// trace collects what the transport sees while one probe runs. Where a redirect
// makes several requests, durations add up and the last response wins.
type trace struct {
	mu        sync.Mutex
	started   time.Time
	dns       time.Duration
	connect   time.Duration
	tls       time.Duration
	ttfb      time.Duration
	redirects int
	remoteIP  string
	last      *http.Response
	certEnds  *time.Time
	issuer    string
	tlsName   string
}

type tracingTransport struct {
	base  *http.Transport
	trace *trace
}

func (t *tracingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var dnsStart, connectStart, tlsStart time.Time

	hooks := &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone: func(httptrace.DNSDoneInfo) {
			t.trace.add(&t.trace.dns, time.Since(dnsStart))
		},
		ConnectStart: func(_, _ string) { connectStart = time.Now() },
		ConnectDone: func(_, _ string, err error) {
			if err == nil {
				t.trace.add(&t.trace.connect, time.Since(connectStart))
			}
		},
		TLSHandshakeStart: func() { tlsStart = time.Now() },
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err == nil {
				t.trace.add(&t.trace.tls, time.Since(tlsStart))
			}
		},
		GotConn: func(info httptrace.GotConnInfo) {
			if host, _, err := net.SplitHostPort(info.Conn.RemoteAddr().String()); err == nil {
				t.trace.mu.Lock()
				t.trace.remoteIP = host
				t.trace.mu.Unlock()
			}
		},
		GotFirstResponseByte: func() {
			t.trace.set(&t.trace.ttfb, time.Since(t.trace.started))
		},
	}

	res, err := t.base.RoundTrip(req.WithContext(httptrace.WithClientTrace(req.Context(), hooks)))
	if err != nil {
		return nil, err
	}

	t.trace.mu.Lock()
	t.trace.redirects++
	t.trace.last = res
	if res.TLS != nil && len(res.TLS.PeerCertificates) > 0 {
		cert := res.TLS.PeerCertificates[0]
		t.trace.certEnds = &cert.NotAfter
		t.trace.issuer = cert.Issuer.CommonName
		if t.trace.issuer == "" && len(cert.Issuer.Organization) > 0 {
			t.trace.issuer = cert.Issuer.Organization[0]
		}
		t.trace.tlsName = tls.VersionName(res.TLS.Version)
	}
	t.trace.mu.Unlock()

	return res, nil
}

func (tr *trace) add(field *time.Duration, d time.Duration) {
	tr.mu.Lock()
	*field += d
	tr.mu.Unlock()
}

func (tr *trace) set(field *time.Duration, d time.Duration) {
	tr.mu.Lock()
	*field = d
	tr.mu.Unlock()
}

// Probe requests the target once, on a fresh connection, and returns what it measured.
// A probe never returns an error: a failed request is a result too.
func Probe(ctx context.Context, target string, settings ProbeSettings) models.Check {
	tr := &trace{started: time.Now()}
	transport := &tracingTransport{
		trace: tr,
		base: &http.Transport{
			DialContext:         (&net.Dialer{Timeout: settings.Timeout, Control: refuseInternal}).DialContext,
			TLSHandshakeTimeout: settings.Timeout,
			DisableKeepAlives:   true,
			ForceAttemptHTTP2:   true,
		},
	}
	defer transport.base.CloseIdleConnections()

	res, err := httpclient.Transport(transport).Timeout(settings.Timeout).UserAgent(settings.UserAgent).Get(ctx, target)
	elapsed := time.Since(tr.started).Milliseconds()

	tr.mu.Lock()
	defer tr.mu.Unlock()

	if err != nil {
		message := describe(err, settings.Timeout)

		return models.Check{Error: &message, Redirects: max(tr.redirects-1, 0), RemoteIP: text(tr.remoteIP)}
	}

	status := res.Status
	size := int64(len(res.Body))
	check := models.Check{
		OK:           res.Successful() || res.Redirect(),
		StatusCode:   &status,
		ResponseMs:   &elapsed,
		SizeBytes:    &size,
		Redirects:    max(tr.redirects-1, 0),
		TLSExpiresAt: tr.certEnds,
		RemoteIP:     text(tr.remoteIP),
		TLSIssuer:    text(tr.issuer),
		TLSVersion:   text(tr.tlsName),
		FinalURL:     finalURL(target, res.URL),
	}

	if tr.ttfb > 0 {
		check.DNSMs = millis(tr.dns)
		check.ConnectMs = millis(tr.connect)
		check.TLSMs = millis(tr.tls)
		check.TTFBMs = millis(tr.ttfb)
	}

	if tr.last != nil {
		check.Protocol = text(tr.last.Proto)
	}

	check.Server = text(res.Header.Get("Server"))
	check.ContentType = text(strings.TrimSpace(strings.SplitN(res.Header.Get("Content-Type"), ";", 2)[0]))
	check.ContentEncoding = text(res.Header.Get("Content-Encoding"))
	if tr.last != nil && tr.last.Uncompressed {
		// The transport asked for gzip and unpacked it, which also removes the header.
		check.ContentEncoding = text("gzip")
	}
	check.CacheStatus = text(cacheStatus(res.Header))

	if strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "html") {
		check.Title = text(pageTitle(res.Body))
	}

	return check
}

func cacheStatus(header http.Header) string {
	for _, name := range cacheHeaders {
		if value := header.Get(name); value != "" {
			return truncate(value, 60)
		}
	}

	return ""
}

func pageTitle(body []byte) string {
	if len(body) > titleScanSize {
		body = body[:titleScanSize]
	}

	match := titlePattern.FindSubmatch(body)
	if match == nil {
		return ""
	}

	return truncate(strings.Join(strings.Fields(html.UnescapeString(string(match[1]))), " "), 200)
}

// finalURL is set only when redirects led somewhere else. Credentials and the query string are dropped.
func finalURL(target string, final *url.URL) *string {
	if final == nil {
		return nil
	}

	clean := *final
	clean.User, clean.RawQuery, clean.Fragment = nil, "", ""

	original, err := url.Parse(target)
	if err != nil {
		return nil
	}
	original.User, original.RawQuery, original.Fragment = nil, "", ""

	if clean.String() == original.String() {
		return nil
	}

	return text(truncate(clean.String(), 2000))
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}

	return string(runes[:limit])
}

func text(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

// describe keeps the reason and drops the library's "the request to <url> failed:" prefix.
func describe(err error, timeout time.Duration) string {
	if conn, ok := errors.AsType[*httpclient.ConnectionError](err); ok && conn.Timeout() {
		return fmt.Sprintf("timeout after %s", timeout)
	}

	message := err.Error()
	if i := strings.Index(message, " failed: "); i >= 0 {
		return message[i+len(" failed: "):]
	}

	return message
}

func millis(d time.Duration) *int64 {
	ms := d.Milliseconds()

	return &ms
}
