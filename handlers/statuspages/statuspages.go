package statuspages

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/monitoring"
)

type PageForm struct {
	Title   string  `json:"title"`
	LinkIDs []int64 `json:"link_ids"`
}

func (f *PageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(120)),
		rule.Field(&f.LinkIDs, rule.Required, rule.Each(rule.Distinct)),
	)
}

type pageRow struct {
	models.StatusPage
	LinkIDs []int64 `json:"link_ids"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	pages, err := model.Query[models.StatusPage]().WhereEq("user_id", user.ID).OrderBy("title").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := withLinkIDs(r, pages)
	if err != nil {
		return web.Fail(err)
	}

	links, err := ownLinks(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StatusPages/Index", inertia.Props{"pages": rows, "links": links})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PageForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	page := models.StatusPage{UserID: user.ID, Title: form.Title, Token: monitoring.NewShareToken()}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &page); err != nil {
			return err
		}

		return syncLinks(ctx, page.ID, user.ID, form.LinkIDs)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("status-pages.index")
}

func Edit(r *web.Request) *web.Response {
	page, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := withLinkIDs(r, []models.StatusPage{page})
	if err != nil {
		return web.Fail(err)
	}

	links, err := ownLinks(r, page.UserID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StatusPages/Edit", inertia.Props{"page": rows[0], "links": links})
}

func Update(r *web.Request) *web.Response {
	page, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PageForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &page, db.Values{"title": form.Title}); err != nil {
			return err
		}

		return syncLinks(ctx, page.ID, page.UserID, form.LinkIDs)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("status-pages.index")
}

func Destroy(r *web.Request) *web.Response {
	page, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &page); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("status-pages.index")
}

// find answers 404 for another user's page, so its existence stays hidden.
func find(r *web.Request) (models.StatusPage, error) {
	page, err := model.FromRoute[models.StatusPage](r, "status_page")
	if err != nil {
		return models.StatusPage{}, err
	}

	if page.UserID != models.CurrentUser(r).ID {
		return models.StatusPage{}, web.Errorf(http.StatusNotFound, "Not Found")
	}

	return page, nil
}

func ownLinks(ctx context.Context, userID int64) ([]models.Link, error) {
	return model.Query[models.Link]().WhereEq("user_id", userID).OrderBy("name").Get(ctx)
}

// syncLinks makes the page show exactly these links. IDs of other users' links are ignored.
func syncLinks(ctx context.Context, pageID, userID int64, wanted []int64) error {
	ids := make([]any, len(wanted))
	for i, id := range wanted {
		ids[i] = id
	}

	owned, err := db.Table("links").WhereEq("user_id", userID).WhereIn("id", ids).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	if _, err := db.Table("status_page_links").WhereEq("status_page_id", pageID).Delete(ctx); err != nil {
		return err
	}

	rows := make([]db.Values, 0, len(owned))
	for _, id := range owned {
		rows = append(rows, db.Values{"status_page_id": pageID, "link_id": id})
	}

	if len(rows) == 0 {
		return nil
	}

	return db.Table("status_page_links").Insert(ctx, rows...)
}

func withLinkIDs(ctx context.Context, pages []models.StatusPage) ([]pageRow, error) {
	rows := make([]pageRow, len(pages))
	index := map[int64]int{}
	ids := make([]any, len(pages))

	for i, page := range pages {
		rows[i] = pageRow{StatusPage: page, LinkIDs: []int64{}}
		index[page.ID] = i
		ids[i] = page.ID
	}

	type pivot struct {
		StatusPageID int64 `db:"status_page_id"`
		LinkID       int64 `db:"link_id"`
	}

	pivots, err := db.Table("status_page_links").WhereIn("status_page_id", ids).Get[pivot](ctx)
	if err != nil {
		return nil, err
	}

	for _, p := range pivots {
		rows[index[p.StatusPageID]].LinkIDs = append(rows[index[p.StatusPageID]].LinkIDs, p.LinkID)
	}

	for i := range rows {
		slices.Sort(rows[i].LinkIDs)
	}

	return rows, nil
}
