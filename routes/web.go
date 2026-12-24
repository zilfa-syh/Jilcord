package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/voice"
	"app/models"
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
	route.Get("/voice/ice", voice.ICE).Middleware(auth.Authenticate{}, middleware.ThrottlePerMinute(30))
	Community(route)
	Social(route)
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
