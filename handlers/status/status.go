package status

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/monitoring"
)

const cacheFor = 30 * time.Second

type publicPage struct {
	Title   string                  `json:"title"`
	Overall string                  `json:"overall"`
	Links   []monitoring.PublicLink `json:"links"`
	At      time.Time               `json:"at"`
}

// Show is open to anyone who knows the token. A wrong token looks like any other missing page.
func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")

	page, err := model.Query[models.StatusPage]().WhereEq("token", token).First(r)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}

	view, err := cache.Remember(r, "status-page:"+token, cacheFor, func(ctx context.Context) (publicPage, error) {
		return build(ctx, page)
	})
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: view.Title, Robots: "noindex, nofollow"})

	return inertia.Render("Status/Show", inertia.Props{"status": view})
}

func build(ctx context.Context, page models.StatusPage) (publicPage, error) {
	now := time.Now()

	linkIDs, err := db.Table("status_page_links").WhereEq("status_page_id", page.ID).Pluck[int64](ctx, "link_id")
	if err != nil {
		return publicPage{}, err
	}

	ids := make([]any, len(linkIDs))
	for i, id := range linkIDs {
		ids[i] = id
	}

	links, err := model.Query[models.Link]().WhereIn("id", ids).OrderBy("name").Get(ctx)
	if err != nil {
		return publicPage{}, err
	}

	checks, err := db.Table("link_checks").
		Select("link_id", "ok", "response_ms", "created_at").
		WhereIn("link_id", ids).
		WhereGe("created_at", now.Add(-monitoring.PublicWindow)).
		Get[models.Check](ctx)
	if err != nil {
		return publicPage{}, err
	}

	rows := monitoring.BuildPublic(links, checks, now)

	return publicPage{Title: page.Title, Overall: monitoring.Overall(rows), Links: rows, At: now}, nil
}
