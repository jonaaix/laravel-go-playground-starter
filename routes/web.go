package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/welcome"
	"app/panel"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	panel.Access.Routes(route)
	panel.Admin.Routes(route)
}
