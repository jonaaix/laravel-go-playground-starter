package panel_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
)

func credentials(user *models.User, password string) url.Values {
	return url.Values{"email": {user.Email}, "password": {password}}
}

func TestPanelUsersSignIn(t *testing.T) {
	client := newClient(t)
	user := client.Create(factories.User)

	client.Post("/admin/login", credentials(&user, factories.Password)).
		AssertRedirect("/admin").
		AssertAuthenticatedAs(&user)

	client.Refresh(&user)
	if user.LastLoginAt == nil || !user.LastLoginAt.Equal(now) {
		t.Fatalf("last sign-in is %v", user.LastLoginAt)
	}
}

func TestSignInIsRefused(t *testing.T) {
	cases := map[string]struct {
		change   func(*models.User)
		password string
	}{
		"wrong password":   {func(*models.User) {}, "something else"},
		"disabled account": {func(user *models.User) { user.IsDisabled = true }, factories.Password},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			client := newClient(t)
			user := client.Create(factories.User, test.change)

			client.From("/admin/login").Post("/admin/login", credentials(&user, test.password)).
				AssertRedirect("/admin/login").
				AssertInvalid("email").
				AssertGuest()
		})
	}
}

func TestGuestsAreSentToTheSignInPage(t *testing.T) {
	client := newClient(t)

	for _, path := range []string{"/admin", "/admin/users", "/admin/account", "/admin/unknown"} {
		client.Get(path).AssertRedirect("/admin/login")
	}
	client.Get("/admin/users/data").AssertRedirect("/admin/login")
	client.GetJSON("/admin/users/data").AssertStatus(401)
}

func TestAccountsWithoutPanelAccessStayOutside(t *testing.T) {
	client := newClient(t)
	user := client.Create(factories.User, func(user *models.User) { user.IsDisabled = true })
	client = client.ActingAs(&user)

	client.Get("/admin").
		AssertStatus(403).
		AssertInertia("Errors/Error").
		AssertProp("error.status", 403).
		AssertProp("shell.navigation", []any{}).
		AssertProp("shell.searchUrl", nil).
		AssertProp("shell.notifications", nil)
	for _, path := range []string{"/admin/users", "/admin/users/data", "/admin/logs/data", "/admin/shell/search", "/admin/user/two-factor-recovery-codes"} {
		client.Get(path).AssertStatus(403)
	}
	client.Put("/admin/user/profile-information", url.Values{"name": {"Changed"}, "email": {user.Email}}).AssertStatus(403)
	client.AssertDatabaseMissing("users", db.Values{"name": "Changed"})
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login").AssertGuest()
}

func TestANewDeviceIsAnnouncedOnce(t *testing.T) {
	client := newClient(t)
	user := client.Create(factories.User)

	client.WithHeader("User-Agent", "Mozilla/5.0 (Macintosh) Firefox/140.0").Post("/admin/login", credentials(&user, factories.Password))
	client.AssertDatabaseCount("notifications", 1)
	client.Get("/admin/shell/notifications").
		AssertJSONPath("data.unread", 1).
		AssertJSONPath("data.items.0.title", "New sign-in to your account").
		AssertJSONPath("data.items.0.url", "/admin/account")

	client.Post("/admin/logout", nil)
	client.Post("/admin/login", credentials(&user, factories.Password))
	client.AssertDatabaseCount("notifications", 1)
}

func TestTwoFactorIsTurnedOnAndOff(t *testing.T) {
	client, user := signedIn(t)

	client.PostJSON("/admin/user/two-factor-authentication", nil).AssertStatus(423)
	client.PostJSON("/admin/user/confirm-password", object{"password": "wrong"}).AssertStatus(422)
	client.PostJSON("/admin/user/confirm-password", object{"password": factories.Password}).AssertNoContent()

	setup := client.PostJSON("/admin/user/two-factor-authentication", nil).AssertNoContent()
	client.GetJSON("/admin/user/two-factor-qr-code").AssertOK().AssertSee("svg")
	client.GetJSON("/admin/user/two-factor-secret-key").AssertOK().AssertSee("secretKey")
	client.PostJSON("/admin/user/confirmed-two-factor-authentication", object{"code": "abc"}).AssertStatus(422)
	client.PostJSON("/admin/user/confirmed-two-factor-authentication", object{"code": setup.TwoFactorCode()}).AssertNoContent()

	client.Refresh(user)
	client.Get("/admin/account").AssertProp("twoFactor.enabled", true)
	codes := client.GetJSON("/admin/user/two-factor-recovery-codes").AssertOK().JSON[[]string]()
	if len(codes) != 8 {
		t.Fatalf("%d recovery codes", len(codes))
	}

	client.DeleteJSON("/admin/user/two-factor-authentication", nil).AssertNoContent()
	client.Refresh(user)
	if auth.HasTwoFactor(user) {
		t.Fatal("two-factor is still on")
	}
}

func TestSigningInAsksForTheSecondFactor(t *testing.T) {
	client, user := signedIn(t)
	client = client.PasswordConfirmed()
	setup := client.PostJSON("/admin/user/two-factor-authentication", nil)
	client.PostJSON("/admin/user/confirmed-two-factor-authentication", object{"code": setup.TwoFactorCode()}).AssertNoContent()
	client.Refresh(user)
	codes := client.GetJSON("/admin/user/two-factor-recovery-codes").JSON[[]string]()
	answer := url.Values{"recovery_code": {codes[0]}}

	visitor := client.NewBrowser()
	visitor.Post("/admin/login", credentials(user, factories.Password)).AssertRedirect("/admin/two-factor-challenge").AssertGuest()
	visitor.Get("/admin").AssertRedirect("/admin/login")
	visitor.Post("/admin/two-factor-challenge", url.Values{"code": {"000000"}}).AssertInvalid("code").AssertGuest()
	visitor.Post("/admin/two-factor-challenge", answer).AssertRedirect("/admin").AssertAuthenticatedAs(user)

	again := client.NewBrowser()
	again.Post("/admin/login", credentials(user, factories.Password))
	again.Post("/admin/two-factor-challenge", answer).AssertInvalid("code").AssertGuest()
}

func TestDisabledUsersCannotResetTheirPassword(t *testing.T) {
	client := newClient(t)
	mails := mailtest.New(client)
	user := client.Create(factories.User)
	disabled := client.Create(factories.User, func(user *models.User) { user.IsDisabled = true })

	client.Post("/admin/forgot-password", url.Values{"email": {disabled.Email}}).AssertSessionPresent("status")
	if sent := mails.Queued[auth.ResetPasswordEmail](); len(sent) != 0 {
		t.Fatal("a disabled user received a reset link")
	}

	client.Post("/admin/forgot-password", url.Values{"email": {user.Email}}).AssertSessionPresent("status")
	link, err := url.Parse(mails.Queued[auth.ResetPasswordEmail]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI()).AssertInertia("Auth/ResetPassword").AssertProp("email", user.Email)

	client.Post("/admin/reset-password", url.Values{
		"token":                 {strings.TrimPrefix(link.Path, "/admin/reset-password/")},
		"email":                 {user.Email},
		"password":              {"another password"},
		"password_confirmation": {"another password"},
	}).AssertRedirect("/admin/login")
	client.Post("/admin/login", credentials(&user, "another password")).AssertAuthenticatedAs(&user)
}

func TestRegistrationFollowsTheSetting(t *testing.T) {
	client := newClient(t)
	colleague := client.Create(factories.User)
	form := url.Values{
		"name":                  {"New Person"},
		"email":                 {"new@example.com"},
		"password":              {"a long password"},
		"password_confirmation": {"a long password"},
	}

	if err := models.SaveSetting(client.Context(), models.RegistrationEnabled, false); err != nil {
		t.Fatal(err)
	}
	client.Get("/").AssertDontSee("/admin/register")
	client.Get("/admin/login").AssertProp("canRegister", false)
	client.Get("/admin/register").AssertStatus(404)
	client.Post("/admin/register", form).AssertStatus(404)
	client.AssertDatabaseMissing("users", db.Values{"email": "new@example.com"})

	if err := models.SaveSetting(client.Context(), models.RegistrationEnabled, true); err != nil {
		t.Fatal(err)
	}
	client.Get("/").AssertSee("/admin/register")
	client.Get("/admin/register").AssertInertia("Auth/Register")
	client.Post("/admin/register", form).AssertRedirect("/admin")
	client.AssertDatabaseHas("users", db.Values{"email": "new@example.com", "is_disabled": false})
	client.Get("/admin").AssertOK()
	client.AssertDatabaseHas("notifications", db.Values{"notifiable_id": colleague.ID})

	client.Post("/admin/logout", nil)
	client.Post("/admin/login", url.Values{"email": {"new@example.com"}, "password": {"a long password"}})
	client.AssertDatabaseCount("notifications", 1)
}
