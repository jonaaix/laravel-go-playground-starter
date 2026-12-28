package shell

import (
	"maps"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const appearance = "appearance"

var appearances = []string{"system", "light", "dark"}

type preferenceInput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (i *preferenceInput) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.Key, rule.Required, rule.In(appearance)),
		rule.Field(&i.Value, rule.Required, rule.In(appearances...)),
	)
}

func appearanceOf(user *models.User) string {
	if user != nil && user.ShellPreferences != nil {
		if chosen, _ := user.ShellPreferences.V[appearance].(string); slices.Contains(appearances, chosen) {
			return chosen
		}
	}

	return appearances[0]
}

func updatePreferences(r *web.Request) *web.Response {
	given, err := r.Validate[preferenceInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	preferences := map[string]any{}
	if user.ShellPreferences != nil {
		maps.Copy(preferences, user.ShellPreferences.V)
	}
	preferences[given.Key] = given.Value

	if err := model.Update(r, user, db.Values{"shell_preferences": db.NewJSON(preferences)}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]any{appearance: appearanceOf(user)}})
}
