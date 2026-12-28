package models

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID               int64
	Name             string
	Email            string
	EmailVerifiedAt  *time.Time
	Password         string                                      `json:"-"`
	TwoFactor        *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
	IsDisabled       bool
	LastLoginAt      *time.Time
	RememberToken    *string `json:"-"`
	ShellPreferences *db.JSON[map[string]any]
	CreatedAt        *time.Time
	UpdatedAt        *time.Time
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) TwoFactorAccount() string {
	return u.Email
}

func (u User) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if u.TwoFactor == nil {
		return nil
	}

	return &u.TwoFactor.Value
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) CanAccessAdminPanel() bool {
	return !u.IsDisabled
}

func (u User) Initials() string {
	var initials strings.Builder
	for _, word := range strings.Split(u.Name, " ")[:min(2, strings.Count(u.Name, " ")+1)] {
		for _, letter := range word {
			initials.WriteRune(letter)
			break
		}
	}

	return initials.String()
}

func PanelUsers() *model.Builder[User] {
	return model.Query[User]().WhereEq("is_disabled", false)
}

type Users struct {
	auth.ModelUsers[User]
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := PanelUsers().WhereEq("email", email).First(db.Writer(ctx))

	return auth.Found(&user, err)
}

func (u Users) FindByEmail(ctx context.Context, email string) (*User, error) {
	return u.FindForLogin(ctx, email)
}
