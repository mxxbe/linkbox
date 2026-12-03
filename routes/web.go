package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/links"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/status"
	"app/handlers/statuspages"
	"app/handlers/statuspagetokens"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.RedirectRoute("dashboard")
	})

	route.Get("/status/{token}", status.Show).Name("status.show").
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("status"))

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("login"))
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("register"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", links.Index).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Resource("status-pages", routing.Resource{
			Index:   statuspages.Index,
			Store:   statuspages.Store,
			Edit:    statuspages.Edit,
			Update:  statuspages.Update,
			Destroy: statuspages.Destroy,
		})
		route.Post("/status-pages/{status_page}/token", statuspagetokens.Update).Name("status-pages.token")

		route.Resource("links", routing.Resource{
			Show:    links.Show,
			Store:   links.Store,
			Edit:    links.Edit,
			Update:  links.Update,
			Destroy: links.Destroy,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
