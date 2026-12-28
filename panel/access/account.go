package access

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/passwords"
)

type profile struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (p *profile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(p,
		rule.Field(&p.Name, rule.Required, rule.Max(255)),
		rule.Field(&p.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(r.User[models.User]().ID)),
	), nil
}

func updateProfile(r *web.Request) *web.Response {
	given, err := r.ValidateIn[profile]("updateProfileInformation")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, r.User[models.User](), db.Values{"name": given.Name, "email": given.Email}); err != nil {
		return web.Fail(err)
	}

	return done(r, "profile-information-updated")
}

type passwordChange struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (c *passwordChange) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.CurrentPassword, rule.Required, auth.CurrentPassword.Message("The provided password does not match your current password.")),
		rule.Field(&c.Password, rule.Required, passwords.Acceptable, rule.Confirmed),
	)
}

func updatePassword(r *web.Request) *web.Response {
	given, err := r.ValidateIn[passwordChange]("updatePassword")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, given.Password); err != nil {
		return web.Fail(err)
	}

	return done(r, "password-updated")
}

func enableTwoFactor(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return done(r, "two-factor-authentication-enabled")
}

func disableTwoFactor(r *web.Request) *web.Response {
	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return done(r, "two-factor-authentication-disabled")
}

type setupCode struct {
	Code string `json:"code"`
}

func (c *setupCode) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Code, rule.Required))
}

func finishTwoFactorSetup(r *web.Request) *web.Response {
	given, err := r.Validate[setupCode]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.ConfirmTwoFactor(r, given.Code); err != nil {
		return web.Fail(err)
	}

	return done(r, "two-factor-authentication-confirmed")
}

func pendingSetup(r *web.Request) (*auth.TwoFactorSetup, error) {
	setup, err := auth.PendingTwoFactorSetup(r)
	if err == nil && setup == nil {
		return nil, auth.DenyAsNotFound()
	}

	return setup, err
}

func showQRCode(r *web.Request) *web.Response {
	setup, err := pendingSetup(r)
	if err != nil {
		return web.Fail(err)
	}
	svg, err := setup.QRCodeSVG()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"svg": svg, "url": setup.OTPAuthURL()})
}

func showSecretKey(r *web.Request) *web.Response {
	setup, err := pendingSetup(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"secretKey": setup.Secret()})
}

func showRecoveryCodes(r *web.Request) *web.Response {
	codes := []string{}
	if credentials := r.User[models.User]().TwoFactorCredentials(); credentials != nil {
		codes = append(codes, credentials.RecoveryCodes()...)
	}

	return web.JSON(codes)
}

func regenerateRecoveryCodes(r *web.Request) *web.Response {
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}

	return done(r, "recovery-codes-generated")
}
