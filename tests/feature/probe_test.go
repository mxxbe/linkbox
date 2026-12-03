package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"app/services"
	"app/support/monitoring"
	"app/tests"
)

func TestAProbeNeverReachesTheServersOwnNetwork(t *testing.T) {
	client := tests.New(t)
	hit := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer server.Close()

	check := monitoring.Probe(client.Context(), server.URL, services.From(client.Context()).Probe)

	if hit {
		t.Fatal("the probe connected to a loopback address")
	}
	if check.OK || check.Error == nil || check.StatusCode != nil {
		t.Fatalf("expected a refused connection, got %+v", check)
	}
}
