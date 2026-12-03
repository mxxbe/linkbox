package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/jobs"
	"app/services"
	"app/tests"
)

func TestProbeSettingsHaveSensibleDefaults(t *testing.T) {
	client := tests.New(t)

	probe := services.From(client.Context()).Probe

	if probe.Timeout != 10*time.Second || probe.UserAgent != "Linkbox/1.0 (uptime monitor)" {
		t.Errorf("unexpected defaults: %+v", probe)
	}
}

func TestProbeSettingsComeFromTheEnvironment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"PROBE_TIMEOUT":    "2500ms",
		"PROBE_USER_AGENT": "Acme-Monitor/9",
	}))

	probe := services.From(client.Context()).Probe

	if probe.Timeout != 2500*time.Millisecond || probe.UserAgent != "Acme-Monitor/9" {
		t.Errorf("settings were not read: %+v", probe)
	}
}

func TestAProbeIntroducesItselfWithTheConfiguredUserAgent(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PROBE_USER_AGENT": "Acme-Monitor/9"}))
	fake := httpclienttest.New(client).Respond("example.com/*", httpclienttest.Status(200))
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://example.com/up")

	client.Attempt(jobs.CheckLink{LinkID: link.ID}).AssertSucceeded()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("User-Agent", "Acme-Monitor/9")
	})
}
