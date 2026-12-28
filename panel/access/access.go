package access

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/shell"
)

const (
	loginPath           = shell.Path + "/login"
	logoutPath          = shell.Path + "/logout"
	registerPath        = shell.Path + "/register"
	forgotPasswordPath  = shell.Path + "/forgot-password"
	resetPasswordPath   = shell.Path + "/reset-password"
	challengePath       = shell.Path + "/two-factor-challenge"
	confirmPasswordPath = shell.Path + "/user/confirm-password"
	profilePath         = shell.Path + "/user/profile-information"
	passwordPath        = shell.Path + "/user/password"
	twoFactorPath       = shell.Path + "/user/two-factor-authentication"
	confirmTwoFactor    = shell.Path + "/user/confirmed-two-factor-authentication"
	qrCodePath          = shell.Path + "/user/two-factor-qr-code"
	secretKeyPath       = shell.Path + "/user/two-factor-secret-key"
	recoveryCodesPath   = shell.Path + "/user/two-factor-recovery-codes"
)

const LogoutURL = logoutPath

func AccountURLs() map[string]string {
	return map[string]string{
		"profile":                          profilePath,
		"password":                         passwordPath,
		"confirmPassword":                  confirmPasswordPath,
		"twoFactorEnable":                  twoFactorPath,
		"twoFactorConfirm":                 confirmTwoFactor,
		"twoFactorDisable":                 twoFactorPath,
		"twoFactorQrCode":                  qrCodePath,
		"twoFactorSecretKey":               secretKeyPath,
		"twoFactorRecoveryCodes":           recoveryCodesPath,
		"twoFactorRegenerateRecoveryCodes": recoveryCodesPath,
	}
}

type Links struct {
	Account *shell.Page
	Users   *shell.Page
}

func (l Links) Routes(route *routing.Router) {
	route.Redirect(shell.Path+"/password-reset/request", forgotPasswordPath)
	route.Redirect(shell.Path+"/profile", l.Account.URL())

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get(loginPath, showSignIn).Name("login")
		route.Post(loginPath, l.signIn)
		route.Get(challengePath, showChallenge).Name("two-factor.challenge")
		route.Post(challengePath, l.completeChallenge)
		route.Get(registerPath, showRegister)
		route.Post(registerPath, l.register)
		route.Get(forgotPasswordPath, showForgotPassword)
		route.Post(forgotPasswordPath, sendResetLink)
		route.Get(resetPasswordPath+"/{token}", showResetPassword).Name("password.reset")
		route.Post(resetPasswordPath, resetPassword)
	})

	route.Middleware(auth.Authenticate{}).Post(logoutPath, signOut)

	route.Middleware(auth.Authenticate{}, shell.RequireAccess{}).Group(func(route *routing.Router) {
		route.Get(confirmPasswordPath, showConfirmPassword).Name("password.confirm")
		route.Post(confirmPasswordPath, confirmPassword)
		route.Put(profilePath, updateProfile)
		route.Put(passwordPath, updatePassword)

		route.Middleware(auth.RequirePassword{}).Group(func(route *routing.Router) {
			route.Post(twoFactorPath, enableTwoFactor)
			route.Delete(twoFactorPath, disableTwoFactor)
			route.Post(confirmTwoFactor, finishTwoFactorSetup)
			route.Get(qrCodePath, showQRCode)
			route.Get(secretKeyPath, showSecretKey)
			route.Get(recoveryCodesPath, showRecoveryCodes)
			route.Post(recoveryCodesPath, regenerateRecoveryCodes)
		})
	})
}

func RecordSignIn(ctx context.Context, event auth.LoggedIn[models.User]) error {
	_, err := model.Query[models.User]().
		WhereEq("id", event.User.ID).
		Update(ctx, db.Values{"last_login_at": date.Now(ctx), "updated_at": db.Raw("updated_at")})

	return err
}

func done(r *web.Request, status string) *web.Response {
	if r.ExpectsJSON() {
		return web.NoContent()
	}

	return web.Back().With("status", status)
}
