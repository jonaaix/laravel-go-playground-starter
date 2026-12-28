package welcome

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/models"
)

type page struct {
	AppName     string
	Locale      string
	SignedIn    bool
	CanRegister bool
}

func Show(r *web.Request) *web.Response {
	open, err := models.RegistrationOpen(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("welcome", page{AppName: config.From(r).App.Name, Locale: config.From(r).App.Locale, SignedIn: auth.Check(r), CanRegister: open})
}
