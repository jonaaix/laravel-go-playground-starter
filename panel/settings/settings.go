package settings

import (
	"context"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/panel/modules"
	"app/shell"
)

var tabs = []string{"general"}

var Page = &shell.Page{
	Name:      "app-settings",
	Title:     "App Settings",
	Icon:      "o-cog-6-tooth",
	Slug:      "app-settings",
	Component: "AppSettings/AppSettings",
	Group:     modules.System,
	Parent:    modules.Page,
	Props:     props,
	Routes: func(route *routing.Router) {
		route.Put("/settings", update)
	},
}

type current struct {
	RegistrationEnabled bool `json:"registrationEnabled"`
}

type input struct {
	RegistrationEnabled *bool `json:"registrationEnabled"`
}

func (i *input) Rules() validation.Rules {
	return validation.For(i, rule.Field(&i.RegistrationEnabled, rule.Required))
}

func load(ctx context.Context) (current, error) {
	open, err := models.RegistrationOpen(ctx)

	return current{RegistrationEnabled: open}, err
}

func props(r *web.Request, _ *shell.Panel) (inertia.Props, error) {
	settings, err := load(r)
	if err != nil {
		return nil, err
	}

	tab := tabs[0]
	if asked := r.URL.Query().Get("tab"); slices.Contains(tabs, asked) {
		tab = asked
	}

	return inertia.Props{
		"updateUrl": shell.Path + "/app-settings/settings",
		"settings":  settings,
		"tabs":      tabs,
		"initial":   map[string]string{"tab": tab},
	}, nil
}

func update(r *web.Request) *web.Response {
	given, err := r.Validate[input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := models.SaveSetting(r, models.RegistrationEnabled, *given.RegistrationEnabled); err != nil {
		return web.Fail(err)
	}

	settings, err := load(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": settings})
}
