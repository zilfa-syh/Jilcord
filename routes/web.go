package routes

import (
	"app/models"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"net/http"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		if models.CurrentUser(r) != nil {
			return web.Redirect("/app")
		}
		return web.Redirect("/login")
	})
	realtime(route, cfg)
	Identity(route)
	Community(route)
	Social(route)
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
