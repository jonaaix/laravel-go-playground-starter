package panel_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/notifications"
	"app/panel/dashboard"
	"app/panel/modules"
	"app/support/heroicons"
)

func TestEveryPageRendersInsideTheShell(t *testing.T) {
	client, _ := signedIn(t)

	pages := map[string]string{
		"/admin":              "Dashboard/Dashboard",
		"/admin/modules":      "Modules/Modules",
		"/admin/users":        "Users/Users",
		"/admin/app-settings": "AppSettings/AppSettings",
		"/admin/logs":         "Logs/Logs",
		"/admin/account":      "Account/Account",
	}
	for path, component := range pages {
		client.Get(path).
			AssertOK().
			AssertInertia(component).
			AssertProp("shell.panel.id", "admin").
			AssertProp("shell.logoutUrl", "/admin/logout").
			AssertPropCount("shell.navigation", 2)
	}
	client.Get("/admin/users").
		AssertPropCount("page.breadcrumbs", 2).
		AssertProp("page.breadcrumbs.0.label", "Modules").
		AssertProp("page.breadcrumbs.0.url", "/admin/modules").
		AssertProp("page.breadcrumbs.1.label", "Users")
}

func TestTheSidebarCarriesOnlyThePinnedPages(t *testing.T) {
	client, _ := signedIn(t)

	client.Get("/admin").
		AssertProp("shell.navigation.0.label", "Dashboard").
		AssertProp("shell.navigation.0.url", "/admin").
		AssertProp("shell.navigation.0.icon", heroicons.Markup(dashboard.Page.Icon)).
		AssertProp("shell.navigation.1.label", "Modules").
		AssertProp("shell.navigation.1.url", "/admin/modules").
		AssertProp("shell.navigation.1.icon", heroicons.Markup(modules.Page.Icon))
}

func TestAnUnknownAddressKeepsTheShell(t *testing.T) {
	client, _ := signedIn(t)

	client.Get("/admin/unknown").
		AssertStatus(404).
		AssertInertia("Errors/Error").
		AssertProp("error.status", 404).
		AssertPropCount("shell.navigation", 2)
}

func TestOldPanelAddressesAreForwarded(t *testing.T) {
	client := newClient(t)

	client.WithoutRedirects().Get("/admin/profile").AssertRedirect("/admin/account")
	client.WithoutRedirects().Get("/admin/password-reset/request").AssertRedirect("/admin/forgot-password")
}

func TestVisitsOfCatalogPagesBecomeQuickAccess(t *testing.T) {
	client, user := signedIn(t)

	client.Get("/admin").AssertPropCount("quickAccess", 0)
	client.Get("/admin/app-settings")
	client.Get("/admin/users")
	client.Get("/admin/users")

	client.AssertDatabaseCount("module_visits", 2)
	client.AssertDatabaseHas("module_visits", db.Values{"user_id": user.ID, "module_ref": "admin.users", "visit_count": 2})
	client.Get("/admin").
		AssertPropCount("quickAccess", 2).
		AssertProp("quickAccess.0.url", "/admin/users").
		AssertProp("quickAccess.1.url", "/admin/app-settings")
}

func TestTheModulesPageOpensWithTheSearchTerm(t *testing.T) {
	client, _ := signedIn(t)

	client.Get("/admin/modules?q=+users+").AssertProp("initial.q", "users")
}

func TestTheSearchFindsModules(t *testing.T) {
	client, _ := signedIn(t)

	client.GetJSON("/admin/shell/search?q=USER").
		AssertJSONPath("data.query", "USER").
		AssertJSONPath("data.groups.0.hits.0.url", "/admin/users")
	client.GetJSON("/admin/shell/search?q=nothing-like-this").AssertJSONCount("data.groups", 0)
	client.GetJSON("/admin/shell/search").AssertJSONCount("data.groups", 0)
	client.GetJSON("/admin/shell/search?q=" + strings.Repeat("a", 101)).AssertStatus(422)
}

func TestTheAppearanceIsRemembered(t *testing.T) {
	client, user := signedIn(t)

	client.PatchJSON("/admin/shell/preferences", object{"key": "appearance", "value": "dark"}).
		AssertJSONPath("data.appearance", "dark")
	client.Refresh(user)
	client.Get("/admin").AssertProp("shell.preferences.appearance", "dark")

	client.PatchJSON("/admin/shell/preferences", object{"key": "appearance", "value": "pink"}).AssertStatus(422)
	client.PatchJSON("/admin/shell/preferences", object{"key": "other", "value": "dark"}).AssertStatus(422)
}

type message notifications.Content

func (message) Type() string {
	return "test"
}

func (m message) Content() notifications.Content {
	return notifications.Content(m)
}

func notify(t *testing.T, client *laraveltest.Client, user models.User, sent message) {
	t.Helper()

	if err := notifications.Send(client.Context(), sent, user); err != nil {
		t.Fatal(err)
	}
}

func TestTheBellShowsOnlyOwnNotifications(t *testing.T) {
	client, user := signedIn(t)
	other := client.Create(factories.User)
	notify(t, client, *user, message{Title: "Mine", Icon: "o-users", URL: new("http://example.com/admin/users?sort=name")})
	notify(t, client, other, message{Title: "Theirs", Icon: "o-users"})

	list := client.GetJSON("/admin/shell/notifications").
		AssertJSONPath("data.unread", 1).
		AssertJSONCount("data.items", 1).
		AssertJSONPath("data.items.0.title", "Mine").
		AssertJSONPath("data.items.0.read", false)
	client.Get("/admin").AssertProp("shell.notifications.unread", 1)

	var foreign notifications.Notification
	foreign, err := notifications.Of(other.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/admin/shell/notifications/"+foreign.ID+"/read", nil).AssertStatus(404)
	client.PostJSON("/admin/shell/notifications/read-all", nil).AssertJSONPath("data.unread", 0)

	client.GetJSON("/admin/shell/notifications").AssertJSONPath("data.items.0.read", true)
	client.AssertDatabaseHas("notifications", db.Values{"id": foreign.ID, "read_at": nil})
	list.AssertOK()
}

func TestOneNotificationIsMarkedAsRead(t *testing.T) {
	client, user := signedIn(t)
	notify(t, client, *user, message{Title: "First"})
	notify(t, client, *user, message{Title: "Second"})

	first, err := notifications.Of(user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/admin/shell/notifications/"+first.ID+"/read", nil).AssertJSONPath("data.unread", 1)
}

func TestNotificationLinksStayInsideTheApplication(t *testing.T) {
	addresses := []string{"https://evil.example/admin", "//evil.example", `/\evil.example`, "javascript:alert(1)", "admin"}

	for _, address := range addresses {
		t.Run(address, func(t *testing.T) {
			client, user := signedIn(t)
			notify(t, client, *user, message{Title: "Look", Icon: "o-does-not-exist", URL: &address})

			client.GetJSON("/admin/shell/notifications").
				AssertJSONPath("data.items.0.url", nil).
				AssertJSONPathWhere("data.items.0.icon", func(icon string) bool { return strings.HasPrefix(icon, "<svg") })
		})
	}
}

func TestSettingsAreSaved(t *testing.T) {
	client, _ := signedIn(t)

	client.Get("/admin/app-settings?tab=unknown").
		AssertProp("settings.registrationEnabled", true).
		AssertProp("initial.tab", "general")
	client.PutJSON("/admin/app-settings/settings", object{"registrationEnabled": false}).
		AssertJSONPath("data.registrationEnabled", false)
	client.Get("/admin/app-settings").AssertProp("settings.registrationEnabled", false)
	client.PutJSON("/admin/app-settings/settings", object{"registrationEnabled": true}).
		AssertJSONPath("data.registrationEnabled", true)
	client.PutJSON("/admin/app-settings/settings", object{}).AssertStatus(422)
}
