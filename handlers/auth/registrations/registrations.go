package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Registration struct {
	Name     string `json:"name"`
	Username string `json:"username" transform:"lowercase"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Registration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(64)),
		rule.Field(&f.Username, rule.Required, rule.Regex("^[a-z0-9_]{3,32}$"), model.Unique[models.User]()),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(*web.Request) *web.Response { return inertia.Render("Auth/Register") }

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Registration]()
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: form.Name, Username: form.Username, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("username", "The username or email is already registered.")
		}
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntended("/app")
}
