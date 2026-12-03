package links

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/support/monitoring"
)

type StoreLink struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (f *StoreLink) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.URL, rule.Required, rule.Max(2000), rule.Func(validTarget)),
	)
}

type linkRow struct {
	ID    int64            `json:"id"`
	Name  string           `json:"name"`
	URL   string           `json:"url"`
	Stats monitoring.Stats `json:"stats"`
	Spark []*int64         `json:"spark"`
}

type ShowQuery struct {
	Range string `json:"range"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	links, err := model.Query[models.Link]().WhereEq("user_id", user.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	checks, err := model.Query[models.Check]().
		WhereIn("link_id", model.Keys(links)).
		WhereGe("created_at", time.Now().Add(-monitoring.Window)).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now()
	byLink := map[int64][]models.Check{}
	for _, check := range checks {
		byLink[check.LinkID] = append(byLink[check.LinkID], check)
	}

	rows := make([]linkRow, 0, len(links))
	for _, link := range links {
		rows = append(rows, linkRow{
			ID:    link.ID,
			Name:  link.Name,
			URL:   link.URL,
			Stats: monitoring.Summarize(byLink[link.ID]),
			Spark: monitoring.Sparkline(byLink[link.ID], now),
		})
	}

	return inertia.Render("Links/Index", inertia.Props{"links": rows})
}

func Show(r *web.Request) *web.Response {
	link, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	var query ShowQuery
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}

	span := monitoring.RangeFor(query.Range)
	now := time.Now()

	checks, err := model.Query[models.Check]().
		WhereEq("link_id", link.ID).
		WhereGe("created_at", now.Add(-span.Duration)).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recent, err := model.Query[models.Check]().
		WhereEq("link_id", link.ID).
		Latest("created_at").
		Limit(30).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	incidents := monitoring.Incidents(checks, now)
	if len(incidents) > 10 {
		incidents = incidents[:10]
	}

	var latest *models.Check
	if len(recent) > 0 {
		latest = &recent[0]
	}

	return inertia.Render("Links/Show", inertia.Props{
		"link":      link,
		"range":     span.Key,
		"ranges":    monitoring.RangeKeys(),
		"stats":     monitoring.Summarize(checks),
		"series":    monitoring.Bucketize(checks, span, now),
		"histogram": monitoring.Histogram(checks),
		"phases":    monitoring.AveragePhases(checks),
		"incidents": incidents,
		"latest":    latest,
		"checks":    recent,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreLink]()
	if err != nil {
		return web.Fail(err)
	}

	link := models.Link{UserID: models.CurrentUser(r).ID, Name: form.Name, URL: form.URL}
	if err := model.Create(r, &link); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.CheckLink{LinkID: link.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	link, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &link); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

// find answers 404 for another user's link, so its existence stays hidden.
func find(r *web.Request) (models.Link, error) {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return models.Link{}, err
	}

	if link.UserID != models.CurrentUser(r).ID {
		return models.Link{}, web.Errorf(http.StatusNotFound, "Not Found")
	}

	return link, nil
}

func validTarget(_ context.Context, field validation.Field) error {
	if monitoring.ValidateTarget(field.String()) != nil {
		return field.Fail("The :attribute must be a public http(s) address.")
	}

	return nil
}
