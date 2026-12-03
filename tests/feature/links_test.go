package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func createLink(t *testing.T, client *laraveltest.Client, userID int64, address string) models.Link {
	t.Helper()

	link := models.Link{UserID: userID, Name: "Site", URL: address}
	if err := model.Create(client.Context(), &link); err != nil {
		t.Fatal(err)
	}

	return link
}

func TestAddingALinkQueuesTheFirstCheck(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/links", url.Values{"name": {"Docs"}, "url": {"https://laravel.com/go"}}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("links", map[string]any{"name": "Docs", "user_id": user.ID})
	queued.AssertPushedTimes[jobs.CheckLink](1)
}

func TestOnlyPublicAddressesCanBeMonitored(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, address := range []string{"ftp://example.com", "http://localhost:8080", "http://127.0.0.1", "http://169.254.169.254/latest", "http://10.0.0.5", "nonsense"} {
		client.ActingAs(&user).From("/dashboard").
			Post("/links", url.Values{"name": {"x"}, "url": {address}}).
			AssertRedirectBackWithErrors("url")
	}
}

func TestACheckStoresTheResponse(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("example.com/*", httpclienttest.Status(200))
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://example.com/up")

	client.Attempt(jobs.CheckLink{LinkID: link.ID}).AssertSucceeded()

	client.AssertDatabaseHas("link_checks", map[string]any{"link_id": link.ID, "ok": true, "status_code": 200})
}

func TestAServerErrorCountsAsDown(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("example.com/*", httpclienttest.Status(503))
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://example.com/up")

	client.Attempt(jobs.CheckLink{LinkID: link.ID}).AssertSucceeded()

	client.AssertDatabaseHas("link_checks", map[string]any{"link_id": link.ID, "ok": false, "status_code": 503})
}

func TestAnUnreachableHostIsStoredWithItsError(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("example.com/*", httpclienttest.FailedConnection())
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://example.com/up")

	client.Attempt(jobs.CheckLink{LinkID: link.ID}).AssertSucceeded()

	checks, err := model.Query[models.Check]().WhereEq("link_id", link.ID).Get(client.Context())
	if err != nil || len(checks) != 1 {
		t.Fatalf("want one check, got %d (%v)", len(checks), err)
	}
	if checks[0].OK || checks[0].Error == nil || checks[0].ResponseMs != nil {
		t.Fatalf("unexpected check: %+v", checks[0])
	}
}

func TestADeletedLinkIsSkippedByTheJob(t *testing.T) {
	client := tests.New(t)

	client.Attempt(jobs.CheckLink{LinkID: 999}).AssertSucceeded()
}

func TestTheDashboardShowsTheStats(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://example.com")

	for _, ms := range []int64{100, 200, 300} {
		check := models.Check{LinkID: link.ID, OK: true, ResponseMs: &ms}
		if err := model.Create(client.Context(), &check); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Links/Index").
		AssertProp("links.0.stats.avg_ms", 200).
		AssertProp("links.0.stats.p99_ms", 300).
		AssertProp("links.0.stats.checks", 3)
}

func TestOtherUsersLinksAreHidden(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)
	link := createLink(t, client, owner.ID, "https://example.com")

	path := fmt.Sprintf("/links/%d", link.ID)

	client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Links/Show")
	client.ActingAs(&intruder).Get(path).AssertNotFound()
	client.ActingAs(&intruder).Delete(path).AssertNotFound()
	client.AssertDatabaseHas("links", map[string]any{"id": link.ID})
}

func TestDeletingALinkRemovesItsChecks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://example.com")
	ms := int64(50)
	check := models.Check{LinkID: link.ID, OK: true, ResponseMs: &ms}
	if err := model.Create(client.Context(), &check); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Delete(fmt.Sprintf("/links/%d", link.ID)).AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("link_checks", map[string]any{"link_id": link.ID})
}

func TestTheDetailPageDeliversChartData(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://example.com")

	fast, slow := int64(120), int64(480)
	for _, check := range []models.Check{
		{LinkID: link.ID, OK: true, ResponseMs: &fast},
		{LinkID: link.ID, OK: true, ResponseMs: &slow},
		{LinkID: link.ID, OK: false},
	} {
		if err := model.Create(client.Context(), &check); err != nil {
			t.Fatal(err)
		}
	}

	path := fmt.Sprintf("/links/%d", link.ID)

	client.ActingAs(&user).Get(path+"?range=1h").
		AssertOK().
		AssertInertia("Links/Show").
		AssertProp("range", "1h").
		AssertProp("stats.checks", 3).
		AssertProp("stats.avg_ms", 300).
		AssertProp("incidents.0.reason", "unknown")

	client.ActingAs(&user).Get(path+"?range=bogus").AssertOK().AssertProp("range", "24h")
}
