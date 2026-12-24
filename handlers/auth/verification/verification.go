package verification

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return web.Redirect("/app")
	}
	return inertia.Render("Auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return web.Redirect("/app")
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/verify-email").With("status", "Tautan verifikasi baru sudah dikirim.")
}

func Verify(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/profile").With("status", "Email berhasil diverifikasi.")
}
