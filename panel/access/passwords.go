package access

import (
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/shell"
	"app/support/passwords"
)

func searchFor(text string) string {
	return url.Values{"q": {text}}.Encode()
}

func registrationOpen(r *web.Request) error {
	open, err := models.RegistrationOpen(r)
	if err == nil && !open {
		return auth.DenyAsNotFound()
	}

	return err
}

func showRegister(r *web.Request) *web.Response {
	if err := registrationOpen(r); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/Register", inertia.Props{
		"urls": map[string]string{"register": registerPath, "login": loginPath},
	})
}

func (g *registration) Rules() validation.Rules {
	return validation.For(g,
		rule.Field(&g.Name, rule.Required, rule.Max(255)),
		rule.Field(&g.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&g.Password, rule.Required, passwords.Acceptable, rule.Confirmed),
	)
}

func (l Links) register(r *web.Request) *web.Response {
	if err := registrationOpen(r); err != nil {
		return web.Fail(err)
	}
	given, err := r.Validate[registration]()
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, given.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: given.Name, Email: given.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := l.notifyAboutRegistration(r, user); err != nil {
		r.Report(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(shell.Path).WithCookie(deviceCookie(&user))
}

type resetRequest struct {
	Email string `json:"email"`
}

func (q *resetRequest) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Email, rule.Required, rule.Email))
}

func showForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{
		"urls":   map[string]string{"email": forgotPasswordPath, "login": loginPath},
		"status": r.Session().Get("status"),
	})
}

func sendResetLink(r *web.Request) *web.Response {
	given, err := r.Validate[resetRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.SendResetLink[models.User](r, given.Email); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "If an account exists for this email address, a reset link is on its way.")
}

type newPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (p *newPassword) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Token, rule.Required),
		rule.Field(&p.Email, rule.Required, rule.Email),
		rule.Field(&p.Password, rule.Required, passwords.Acceptable, rule.Confirmed),
	)
}

func showResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
		"urls":  map[string]string{"update": resetPasswordPath},
	})
}

func resetPassword(r *web.Request) *web.Response {
	given, err := r.Validate[newPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := auth.ResetPassword[models.User](r, given.Email, given.Token, given.Password); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(loginPath).With("status", "Your password has been reset.")
}

type currentPassword struct {
	Password string `json:"password"`
}

func (p *currentPassword) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.Password, rule.Required))
}

func showConfirmPassword(*web.Request) *web.Response {
	return inertia.Render("Auth/ConfirmPassword", inertia.Props{
		"urls": map[string]string{"confirm": confirmPasswordPath},
	})
}

func confirmPassword(r *web.Request) *web.Response {
	given, err := r.Validate[currentPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.ConfirmPassword(r, given.Password); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}

	return auth.RedirectIntended(shell.Path)
}
