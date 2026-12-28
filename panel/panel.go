package panel

import (
	"github.com/cape-ui/laravel-go/heroicons"
	"github.com/cape-ui/laravel-go/search"
	"go.laravel.com/web"

	"app/models"
	"app/panel/access"
	"app/panel/account"
	"app/panel/dashboard"
	"app/panel/logs"
	"app/panel/modules"
	"app/panel/settings"
	"app/panel/users"
	"app/shell"
)

var Admin = build()

var Access = access.Links{Account: account.Page, Users: users.Page}

func build() *shell.Panel {
	admin := &shell.Panel{
		ID:      "admin",
		Label:   "Admin",
		Primary: "blue",
		Account: account.Page,
		Logout:  access.LogoutURL,
		Opened:  recordVisit,
		Pages: []*shell.Page{
			dashboard.Page,
			modules.Page,
			users.Page,
			settings.Page,
			logs.Page,
			account.Page,
		},
	}
	admin.Search = search.Endpoint{Sources: []search.Source{modules.SearchSource(admin)}, Icons: heroicons.Set}

	return admin
}

func recordVisit(r *web.Request, user *models.User, page *shell.Page) error {
	if page.Group == nil {
		return nil
	}

	return models.RecordModuleVisit(r, user.ID, page.Ref())
}
