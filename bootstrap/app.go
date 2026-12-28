package bootstrap

import (
	easybackups "github.com/jonaaix/laravel-go-easy-backups"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/panel"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/smtp"
)

func Options() laravel.Options {
	return laravel.Options{
		Register: register,
		Routes: laravel.Routes{
			Web:      routes.Web,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: configureMiddleware,
		Errors:     web.Errors{Render: renderError},
		Users:      []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Views:      resources.Views,

		Packages: []laravel.Package{easybackups.New()},

		Drivers:    []db.Driver{sqlite.Driver, mysql.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func register(app *laravel.Registrar) error {
	app.Mailer("smtp", smtp.FromEnv(app.Env()))

	return nil
}

func configureMiddleware(m *laravel.Middleware, _ *config.Config) {
	m.TrustedProxies = []string{"*"}
	m.Web.Append(auth.Session[models.User]{})
	m.Web.Append(inertia.Middleware{
		Share:          panel.Admin.Share,
		ErrorPage:      "Errors/Error",
		EncryptHistory: true,
	})
}
