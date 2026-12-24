package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/community"
	"app/handlers/media"
)

func Community(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/app", community.Show).Name("dashboard")
		route.Get("/communities/{community}", community.Show)
		route.Get("/channels/{channel}", community.Show)
		route.Post("/communities", community.Store).Middleware(middleware.ThrottlePerMinute(5))
		route.Patch("/communities/{community}", community.Update)
		route.Delete("/communities/{community}", community.Destroy)
		channels := community.Channels{}
		route.Post("/communities/{community}/channels", channels.Store).Middleware(middleware.ThrottlePerMinute(20))
		route.Patch("/channels/{channel}", channels.Update)
		route.Delete("/channels/{channel}", channels.Destroy)
		invites := community.Invites{}
		route.Post("/communities/{community}/invites", invites.Store).Middleware(middleware.ThrottlePerMinute(10))
		route.Delete("/communities/{community}/invites/{invite}", invites.Destroy)
		members := community.Members{}
		route.Post("/join", members.Store).Middleware(middleware.ThrottlePerMinute(10))
		route.Delete("/communities/{community}/members/{user}", members.Destroy)
		route.Patch("/communities/{community}/members/{user}", members.Update)
		bans := community.Bans{}
		route.Post("/communities/{community}/bans/{user}", bans.Store)
		route.Delete("/communities/{community}/bans/{user}", bans.Destroy)
		messages := community.Messages{}
		route.Get("/channels/{channel}/messages", messages.Index)
		route.Get("/channels/{channel}/messages/search", community.MessageSearch{}.Index).Middleware(middleware.ThrottlePerMinute(30).WithBucket("message-search"))
		route.Post("/channels/{channel}/messages", messages.Store).Middleware(middleware.ThrottlePerMinute(60))
		route.Patch("/messages/{message}", messages.Update).Middleware(middleware.ThrottlePerMinute(60))
		route.Delete("/messages/{message}", messages.Destroy).Middleware(middleware.ThrottlePerMinute(60))
		reactions := community.Reactions{}
		route.Put("/messages/{message}/reactions/{emoji}", reactions.Update).Middleware(middleware.ThrottlePerMinute(60))
		route.Delete("/messages/{message}/reactions/{emoji}", reactions.Destroy).Middleware(middleware.ThrottlePerMinute(60))
		pins := community.Pins{}
		route.Put("/messages/{message}/pin", pins.Update).Middleware(middleware.ThrottlePerMinute(30))
		route.Delete("/messages/{message}/pin", pins.Destroy).Middleware(middleware.ThrottlePerMinute(30))
		route.Post("/channels/{channel}/read", community.Reads{}.Store)
		route.Post("/channels/{channel}/media", media.Store).Limits(web.Limits{Body: 1024}).Middleware(middleware.ThrottlePerMinute(30).WithBucket("media-tokens"))
		route.Post("/channels/{channel}/voice/{action}", community.VoiceRoom{}.Store).
			Limits(web.Limits{Body: 16 << 10}).
			Middleware(middleware.ThrottlePerMinute(90).WithBucket("room-voice"))
	})
}
