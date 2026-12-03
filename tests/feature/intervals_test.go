package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/commands"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestALinkRemembersItsInterval(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/links", url.Values{"name": {"Slow"}, "url": {"https://slow.test"}, "interval": {"900"}}).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("links", db.Values{"name": "Slow", "interval_seconds": 900})
}

func TestAMissingIntervalMeansOneMinute(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/links", url.Values{"name": {"Default"}, "url": {"https://d.test"}})

	client.AssertDatabaseHas("links", db.Values{"name": "Default", "interval_seconds": 60})
}

func TestOnlyKnownIntervalsAreAccepted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/dashboard").
		Post("/links", url.Values{"name": {"x"}, "url": {"https://x.test"}, "interval": {"7"}}).
		AssertRedirectBackWithErrors("interval")
}

func TestALinkCanBeEditedAndIsCheckedAtOnce(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://old.test")
	path := fmt.Sprintf("/links/%d", link.ID)

	client.ActingAs(&user).Get(path+"/edit").AssertOK().AssertInertia("Links/Edit").AssertProp("link.name", "Site")

	client.ActingAs(&user).
		Put(path, url.Values{"name": {"Renamed"}, "url": {"https://new.test"}, "interval": {"300"}}).
		AssertRedirect(path)

	client.AssertDatabaseHas("links", db.Values{"id": link.ID, "name": "Renamed", "url": "https://new.test", "interval_seconds": 300})
	queued.AssertPushedTimes[jobs.CheckLink](1)
}

func TestAnEditCannotPointAtTheInternalNetwork(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := createLink(t, client, user.ID, "https://old.test")

	client.ActingAs(&user).From("/").
		Put(fmt.Sprintf("/links/%d", link.ID), url.Values{"name": {"x"}, "url": {"http://10.0.0.5/admin"}, "interval": {"60"}}).
		AssertRedirectBackWithErrors("url")

	client.AssertDatabaseHas("links", db.Values{"id": link.ID, "url": "https://old.test"})
}

func TestOtherUsersCannotEditALink(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)
	link := createLink(t, client, owner.ID, "https://old.test")
	path := fmt.Sprintf("/links/%d", link.ID)

	client.ActingAs(&intruder).Get(path + "/edit").AssertNotFound()
	client.ActingAs(&intruder).Put(path, url.Values{"name": {"Hacked"}, "url": {"https://evil.test"}, "interval": {"60"}}).AssertNotFound()

	client.AssertDatabaseHas("links", db.Values{"id": link.ID, "name": "Site"})
}

func TestTheSchedulerHonoursEachLinksInterval(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	fast := createLink(t, client, user.ID, "https://fast.test")
	slow := models.Link{UserID: user.ID, Name: "Slow", URL: "https://slow.test", IntervalSeconds: 300}
	if err := model.Create(client.Context(), &slow); err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, 12, 3, 12, 0, 1, 0, time.UTC)
	ctx := client.Context()

	pushedFor := func(id int64) int {
		n := 0
		for _, job := range queued.Pushed[jobs.CheckLink]() {
			if job.Job.LinkID == id {
				n++
			}
		}

		return n
	}

	for minute := range 6 {
		tick := start.Add(time.Duration(minute)*time.Minute + time.Duration(minute)*300*time.Millisecond)
		if err := commands.DispatchDueChecks(ctx, tick); err != nil {
			t.Fatal(err)
		}
	}

	if got := pushedFor(fast.ID); got != 6 {
		t.Errorf("one minute link ran %d times in six ticks, want 6", got)
	}
	if got := pushedFor(slow.ID); got != 2 {
		t.Errorf("five minute link ran %d times in six ticks, want 2 (first tick and the fifth)", got)
	}
}
