package panel_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
)

func TestTheProfileIsUpdated(t *testing.T) {
	client, user := signedIn(t)
	other := client.Create(factories.User)

	client.From("/admin/account").Put("/admin/user/profile-information", url.Values{"name": {"New Name"}, "email": {user.Email}}).
		AssertRedirect("/admin/account").
		AssertSessionHas("status", "profile-information-updated")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "New Name"})

	client.From("/admin/account").Put("/admin/user/profile-information", url.Values{"name": {"New Name"}, "email": {other.Email}}).
		AssertProp("errors.updateProfileInformation.email", "The email has already been taken.")
}

func TestThePasswordChangeNeedsTheCurrentOne(t *testing.T) {
	client, user := signedIn(t)
	form := url.Values{
		"current_password":      {"wrong"},
		"password":              {"another password"},
		"password_confirmation": {"another password"},
	}

	client.From("/admin/account").Put("/admin/user/password", form).
		AssertProp("errors.updatePassword.current_password", "The provided password does not match your current password.")

	form.Set("current_password", factories.Password)
	client.From("/admin/account").Put("/admin/user/password", form).AssertSessionHas("status", "password-updated")
	client.NewBrowser().Post("/admin/login", credentials(user, "another password")).AssertAuthenticatedAs(user)
}

func TestSigningOutOtherSessionsNeedsThePassword(t *testing.T) {
	client := newClient(t)
	user := client.Create(factories.User)
	elsewhere := client.NewBrowser()
	elsewhere.Post("/admin/login", credentials(&user, factories.Password)).AssertRedirect("/admin")
	client.Post("/admin/login", credentials(&user, factories.Password)).AssertRedirect("/admin")

	client.DeleteJSON("/admin/account/sessions", object{"password": "wrong"}).AssertStatus(422)
	elsewhere.Get("/admin").AssertOK()

	client.From("/admin/account").DeleteJSON("/admin/account/sessions", object{"password": factories.Password}).AssertRedirect("/admin/account")
	elsewhere.Get("/admin").AssertRedirect("/admin/login")
	client.Get("/admin").AssertOK()
}

func TestExpiredSessionsAreLeftOut(t *testing.T) {
	client, user := signedIn(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database", "SESSION_LIFETIME": "120"}))
	for address, age := range map[string]time.Duration{"203.0.113.7": time.Hour, "203.0.113.8": 121 * time.Minute} {
		if err := db.Table("sessions").Insert(client.Context(), db.Values{
			"id": address, "user_id": user.ID, "ip_address": address, "payload": "", "last_activity": now.Add(-age),
		}); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/admin/account").AssertSee("203.0.113.7").AssertDontSee("203.0.113.8")
}
