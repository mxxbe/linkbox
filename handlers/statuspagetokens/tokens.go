package statuspagetokens

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/monitoring"
)

// Update gives the page a new token. The old address stops working at once.
func Update(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.StatusPage](r, "status_page")
	if err != nil {
		return web.Fail(err)
	}

	if page.UserID != models.CurrentUser(r).ID {
		return web.Fail(web.Errorf(http.StatusNotFound, "Not Found"))
	}

	if err := model.Update(r, &page, db.Values{"token": monitoring.NewShareToken()}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("status-pages.index")
}
