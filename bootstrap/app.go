package bootstrap

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	var ingressProxies []string
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			ingressProxies = env.List("TRUSTED_PROXIES")
			name, domain := env.String("CODESPACE_NAME", ""), env.String("GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN", "")
			if cfg.App.Env == config.Local && name != "" && domain != "" && (cfg.App.URL == "http://localhost:8000" || cfg.App.URL == "http://localhost") {
				cfg.App.URL = fmt.Sprintf("https://%s-%d.%s", name, cfg.Server.Port, domain)
			}
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = append([]string{"127.0.0.1/32", "::1/128"}, ingressProxies...)
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var user any
	if u := models.CurrentUser(r); u != nil {
		user = inertia.Props{"id": u.AuthIdentifier(), "name": u.Name, "username": u.Username, "email": u.Email, "bio": u.Bio, "email_verified_at": u.EmailVerifiedAt}
	}
	return inertia.Props{
		"media_enabled": services.From(r).Media != nil,
		"unread_social": inertia.Lazy(func(ctx context.Context) (int, error) {
			u := models.CurrentUser(r)
			if u == nil {
				return 0, nil
			}
			return db.Table("social_notifications").WhereEq("user_id", u.ID).WhereNull("read_at").Count(ctx)
		}),
		"auth":   inertia.Props{"user": user},
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
