package access

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
	"app/shell"
	"app/support/useragent"
)

const (
	knownDevice         = "known_device_"
	knownDeviceLifetime = 5 * 365 * 24 * time.Hour
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (c *credentials) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Email, rule.Required),
		rule.Field(&c.Password, rule.Required),
	)
}

func showSignIn(r *web.Request) *web.Response {
	open, err := models.RegistrationOpen(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/SignIn", inertia.Props{
		"canRegister": open,
		"urls": map[string]string{
			"login":          loginPath,
			"register":       registerPath,
			"forgotPassword": forgotPasswordPath,
		},
		"status": r.Session().Get("status"),
	})
}

func (l Links) signIn(r *web.Request) *web.Response {
	given, err := r.Validate[credentials]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, given.Email, given.Password, given.Remember); err != nil {
		return web.Fail(err)
	}

	return l.signedIn(r)
}

func (l Links) signedIn(r *web.Request) *web.Response {
	user := r.User[models.User]()

	if r.CookieValue(knownDevice+user.AuthIdentifier()) == "" {
		err := notifications.Send(r, notifications.NewSignIn{
			Agent: useragent.Parse(r.UserAgent()),
			IP:    r.IP(),
			URL:   l.Account.URL(),
		}, *user)
		if err != nil {
			r.Report(err)
		}
	}

	return auth.RedirectIntended(shell.Path).WithCookie(deviceCookie(user))
}

func deviceCookie(user *models.User) *http.Cookie {
	return cookie.New(knownDevice+user.AuthIdentifier(), "1", knownDeviceLifetime)
}

func signOut(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)

	return web.Redirect(loginPath)
}

func showChallenge(r *web.Request) *web.Response {
	user, err := auth.ChallengedUser[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Redirect(loginPath)
	}

	return inertia.Render("Auth/TwoFactorChallenge", inertia.Props{
		"urls": map[string]string{"challenge": challengePath, "login": loginPath},
	})
}

type challengeAnswer struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func (a *challengeAnswer) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.Code, rule.When(a.RecoveryCode == "", rule.Required)),
	)
}

func (l Links) completeChallenge(r *web.Request) *web.Response {
	given, err := r.Validate[challengeAnswer]()
	if err != nil {
		return web.Fail(err)
	}

	if given.RecoveryCode != "" {
		given.Code = given.RecoveryCode
	}

	if err := auth.CompleteTwoFactorChallenge(r, given.Code); err != nil {
		return web.Fail(err)
	}

	return l.signedIn(r)
}

type registration struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (l Links) notifyAboutRegistration(ctx context.Context, registered models.User) error {
	recipients, err := models.PanelUsers().WhereNe("id", registered.ID).Get(ctx)
	if err != nil {
		return err
	}

	return notifications.Send(ctx, notifications.UserRegistered{
		User: registered,
		URL:  l.Users.URL() + "?" + searchFor(registered.Email),
	}, recipients...)
}
