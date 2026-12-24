package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/auth/passwords"
	"app/handlers/auth/profiles"
	"app/handlers/auth/registrations"
	"app/handlers/auth/sessions"
	"app/handlers/auth/verification"
)

func Identity(route *routing.Router) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(30).WithBucket("login"))
		route.Get("/register", registrations.Create)
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("register"))
		route.Get("/forgot-password", passwords.Create)
		route.Post("/forgot-password", passwords.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("forgot-password"))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Middleware(middleware.ThrottlePerMinute(5).WithBucket("reset-password"))
	})
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Post("/logout-others", profiles.LogoutOthers).Middleware(middleware.ThrottlePerMinute(5).WithBucket("logout-others"))
		route.Get("/profile", profiles.Edit)
		route.Post("/profile", profiles.Update).Middleware(middleware.ThrottlePerMinute(15).WithBucket("profile"))
		route.Get("/verify-email", verification.Show).Name("verification.notice")
		route.Post("/verify-email", verification.Store).Middleware(middleware.ThrottlePerMinute(3).WithBucket("verify-resend"))
		route.Get("/verify-email/{id}/{hash}", verification.Verify).Name("verification.verify").Middleware(middleware.ThrottlePerMinute(6).WithBucket("verify"))
	})
}
