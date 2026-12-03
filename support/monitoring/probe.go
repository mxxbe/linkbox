package monitoring

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync"
	"time"

	"go.laravel.com/httpclient"

	"app/models"
)

const probeTimeout = 10 * time.Second

// trace collects what the transport sees while one probe runs.
type trace struct {
	mu        sync.Mutex
	started   time.Time
	dns       time.Duration
	connect   time.Duration
	tls       time.Duration
	ttfb      time.Duration
	redirects int
	proto     string
	server    string
	certEnds  *time.Time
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
	t.trace.proto = res.Proto
	t.trace.server = res.Header.Get("Server")
	if res.TLS != nil && len(res.TLS.PeerCertificates) > 0 {
		ends := res.TLS.PeerCertificates[0].NotAfter
		t.trace.certEnds = &ends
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
func Probe(ctx context.Context, target string) models.Check {
	tr := &trace{started: time.Now()}
	transport := &tracingTransport{
		trace: tr,
		base: &http.Transport{
			DialContext:         (&net.Dialer{Timeout: probeTimeout, Control: refuseInternal}).DialContext,
			TLSHandshakeTimeout: probeTimeout,
			DisableKeepAlives:   true,
			ForceAttemptHTTP2:   true,
		},
	}
	defer transport.base.CloseIdleConnections()

	res, err := httpclient.Transport(transport).Timeout(probeTimeout).Get(ctx, target)
	elapsed := time.Since(tr.started).Milliseconds()

	tr.mu.Lock()
	defer tr.mu.Unlock()

	if err != nil {
		message := describe(err)

		return models.Check{Error: &message, Redirects: max(tr.redirects-1, 0)}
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
	}

	if tr.ttfb > 0 {
		check.DNSMs = millis(tr.dns)
		check.ConnectMs = millis(tr.connect)
		check.TLSMs = millis(tr.tls)
		check.TTFBMs = millis(tr.ttfb)
	}
	if tr.proto != "" {
		check.Protocol = &tr.proto
	}
	if tr.server != "" {
		server := tr.server
		check.Server = &server
	}

	return check
}

// describe keeps the reason and drops the library's "the request to <url> failed:" prefix.
func describe(err error) string {
	if conn, ok := errors.AsType[*httpclient.ConnectionError](err); ok && conn.Timeout() {
		return fmt.Sprintf("timeout after %d s", int(probeTimeout.Seconds()))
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
