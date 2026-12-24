package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/media"
	"app/handlers/social"
)

func Social(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(r *routing.Router) {
		r.Get("/social", social.Show)
		r.Get("/social/{conversation}", social.Show)
		friends := social.Friends{}
		r.Post("/friends", friends.Store).Middleware(middleware.ThrottlePerMinute(15).WithBucket("friend-requests"))
		r.Patch("/friends/{user}", friends.Update)
		r.Delete("/friends/{user}", friends.Destroy)
		blocks := social.Blocks{}
		r.Post("/blocks/{user}", blocks.Store).Middleware(middleware.ThrottlePerMinute(30).WithBucket("block"))
		r.Delete("/blocks/{user}", blocks.Destroy)
		r.Post("/conversations", social.Conversations{}.Store).Middleware(middleware.ThrottlePerMinute(20).WithBucket("conversations"))
		r.Get("/conversations/{conversation}/messages", social.Messages{}.Index)
		r.Post("/conversations/{conversation}/messages", social.Messages{}.Store).Middleware(middleware.ThrottlePerMinute(60).WithBucket("direct-messages"))
		r.Post("/conversations/{conversation}/read", social.Reads{}.Store)
		r.Post("/conversations/{conversation}/media", media.Store).Limits(web.Limits{Body: 1024}).Middleware(middleware.ThrottlePerMinute(30).WithBucket("media-tokens"))
		r.Post("/conversations/{conversation}/voice", social.VoiceSignals{}.Store).Limits(web.Limits{Body: 16 << 10}).Middleware(middleware.ThrottlePerMinute(60).WithBucket("voice-signals"))
		r.Get("/conversations/{conversation}/voice/access", social.VoiceAccess{}.Show).Middleware(middleware.ThrottlePerMinute(120).WithBucket("voice-access"))
		r.Get("/voice/incoming", social.VoiceInvites{}.Index).Middleware(middleware.ThrottlePerMinute(90).WithBucket("voice-inbox"))
		r.Post("/notifications/read", social.Notifications{}.Store)
		r.Post("/notifications/{notification}/read", social.Notifications{}.Store)
	})
}
