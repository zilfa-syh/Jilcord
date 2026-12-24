package profiles

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Profile struct {
	Name     string  `json:"name"`
	Username string  `json:"username" transform:"lowercase"`
	Bio      *string `json:"bio"`
}

func (f *Profile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(64)),
		rule.Field(&f.Username, rule.Required, rule.Regex("^[a-z0-9_]{3,32}$"), model.Unique[models.User]().Ignore(models.CurrentUser(r))),
		rule.Field(&f.Bio, rule.Max(300)),
	), nil
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	bio := ""
	if user.Bio != nil {
		bio = *user.Bio
	}
	return inertia.Render("Auth/Profile", inertia.Props{"email": user.Email, "verified": user.HasVerifiedEmail(), "bio": bio})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Profile]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, models.CurrentUser(r), db.Values{"name": form.Name, "username": form.Username, "bio": form.Bio}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("username", "That username is already taken.")
		}
		return web.Fail(err)
	}
	return web.Redirect("/profile").With("status", "Profil disimpan.")
}

type Confirmation struct {
	Password string `json:"password"`
}

func (f *Confirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func LogoutOthers(r *web.Request) *web.Response {
	form, err := r.Validate[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/profile").With("status", "Sesi di perangkat lain sudah berakhir.")
}
