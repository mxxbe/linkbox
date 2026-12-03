package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/support/monitoring"
	"app/tests"
)

func attach(t *testing.T, client *laraveltest.Client, pageID, linkID int64) {
	t.Helper()

	err := db.Table("status_page_links").Insert(client.Context(), db.Values{"status_page_id": pageID, "link_id": linkID})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAStatusPageGroupsSeveralLinksUnderOneToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	one := createLink(t, client, user.ID, "https://one.test")
	two := createLink(t, client, user.ID, "https://two.test")

	client.ActingAs(&user).
		PostJSON("/status-pages", map[string]any{"title": "Our services", "link_ids": []int64{one.ID, two.ID}}).
		AssertRedirect("/status-pages")

	page, err := model.Query[models.StatusPage]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Token) != 36 || page.Token[14] != '4' {
		t.Fatalf("token should be a v4 uuid, got %q", page.Token)
	}

	client.AssertDatabaseHas("status_page_links", db.Values{"status_page_id": page.ID, "link_id": one.ID})
	client.AssertDatabaseHas("status_page_links", db.Values{"status_page_id": page.ID, "link_id": two.ID})
}

func TestAStatusPageNeedsAtLeastOneLinkAndATitle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		PostJSON("/status-pages", map[string]any{"title": "", "link_ids": []int64{}}).
		AssertUnprocessable().
		AssertJSON(map[string]any{"errors": map[string]any{
			"title":    []string{"The title field is required."},
			"link_ids": []string{"The link ids field is required."},
		}, "message": "The title field is required. (and 1 more error)"})
}

func TestOtherUsersLinksCannotBeAddedToAStatusPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	stranger := client.Create(factories.User)
	mine := createLink(t, client, user.ID, "https://mine.test")
	theirs := createLink(t, client, stranger.ID, "https://theirs.test")

	client.ActingAs(&user).
		PostJSON("/status-pages", map[string]any{"title": "Mixed", "link_ids": []int64{mine.ID, theirs.ID}}).
		AssertRedirect("/status-pages")

	client.AssertDatabaseHas("status_page_links", db.Values{"link_id": mine.ID})
	client.AssertDatabaseMissing("status_page_links", db.Values{"link_id": theirs.ID})
}

func TestAnyoneWithTheTokenSeesThePageButNeverTheUrls(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://secret-host.test/private")

	ms := int64(120)
	for _, ok := range []bool{true, true, false} {
		check := models.Check{LinkID: link.ID, OK: ok, ResponseMs: &ms}
		if err := model.Create(client.Context(), &check); err != nil {
			t.Fatal(err)
		}
	}

	page := models.StatusPage{UserID: user.ID, Title: "Public", Token: monitoring.NewShareToken()}
	if err := model.Create(client.Context(), &page); err != nil {
		t.Fatal(err)
	}
	attach(t, client, page.ID, link.ID)

	client.NewBrowser().Get("/status/"+page.Token).
		AssertOK().
		AssertInertia("Status/Show").
		AssertProp("status.title", "Public").
		AssertProp("status.overall", "outage").
		AssertProp("status.links.0.name", "Site").
		AssertPropMissing("status.links.0.url").
		AssertPropMissing("status.links.0.error")
}

func TestAWrongTokenIsJustNotFound(t *testing.T) {
	client := tests.New(t)

	client.NewBrowser().Get("/status/" + monitoring.NewShareToken()).AssertNotFound()
	client.NewBrowser().Get("/status/not-a-token").AssertNotFound()
}

func TestANewTokenKillsTheOldAddress(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://one.test")

	page := models.StatusPage{UserID: user.ID, Title: "Rotating", Token: monitoring.NewShareToken()}
	if err := model.Create(client.Context(), &page); err != nil {
		t.Fatal(err)
	}
	attach(t, client, page.ID, link.ID)
	oldToken := page.Token

	client.ActingAs(&user).Post(fmt.Sprintf("/status-pages/%d/token", page.ID), nil).AssertRedirect("/status-pages")

	fresh, err := model.Find[models.StatusPage](client.Context(), page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Token == oldToken {
		t.Fatal("token did not change")
	}

	client.NewBrowser().Get("/status/" + oldToken).AssertNotFound()
	client.NewBrowser().Get("/status/" + fresh.Token).AssertOK()
}

func TestOtherUsersCannotTouchAStatusPage(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)
	link := createLink(t, client, owner.ID, "https://one.test")

	page := models.StatusPage{UserID: owner.ID, Title: "Mine", Token: monitoring.NewShareToken()}
	if err := model.Create(client.Context(), &page); err != nil {
		t.Fatal(err)
	}
	attach(t, client, page.ID, link.ID)

	path := fmt.Sprintf("/status-pages/%d", page.ID)
	other := client.ActingAs(&intruder)

	other.Get(path + "/edit").AssertNotFound()
	other.PutJSON(path, map[string]any{"title": "Hacked", "link_ids": []int64{link.ID}}).AssertNotFound()
	other.Post(path+"/token", nil).AssertNotFound()
	other.Delete(path).AssertNotFound()

	client.AssertDatabaseHas("status_pages", db.Values{"id": page.ID, "title": "Mine", "token": page.Token})
}

func TestAStatusPageCanBeEditedAndDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	one := createLink(t, client, user.ID, "https://one.test")
	two := createLink(t, client, user.ID, "https://two.test")

	page := models.StatusPage{UserID: user.ID, Title: "Old", Token: monitoring.NewShareToken()}
	if err := model.Create(client.Context(), &page); err != nil {
		t.Fatal(err)
	}
	attach(t, client, page.ID, one.ID)

	path := fmt.Sprintf("/status-pages/%d", page.ID)
	acting := client.ActingAs(&user)

	acting.Get(path+"/edit").AssertOK().AssertInertia("StatusPages/Edit").AssertProp("page.link_ids.0", one.ID)

	acting.PutJSON(path, map[string]any{"title": "New", "link_ids": []int64{two.ID}}).AssertRedirect("/status-pages")
	client.AssertDatabaseHas("status_pages", db.Values{"id": page.ID, "title": "New"})
	client.AssertDatabaseHas("status_page_links", db.Values{"status_page_id": page.ID, "link_id": two.ID})
	client.AssertDatabaseMissing("status_page_links", db.Values{"status_page_id": page.ID, "link_id": one.ID})

	acting.Delete(path).AssertRedirect("/status-pages")
	client.AssertDatabaseMissing("status_pages", db.Values{"id": page.ID})
	client.AssertDatabaseMissing("status_page_links", db.Values{"status_page_id": page.ID})
}

func TestGuestsCannotManageStatusPages(t *testing.T) {
	client := tests.New(t)

	client.Get("/status-pages").AssertRedirect("/login")
}
