package notifications

import (
	"strings"

	"app/models"
	"app/support/useragent"
)

type NewSignIn struct {
	Agent useragent.Agent
	IP    string
	URL   string
}

func (NewSignIn) Type() string {
	return "new_sign_in"
}

func (n NewSignIn) Content() Content {
	var details []string
	for _, detail := range []string{n.Agent.Browser, n.Agent.Platform, n.IP} {
		if detail != "" {
			details = append(details, detail)
		}
	}

	return Content{
		Title: "New sign-in to your account",
		Body:  new(strings.Join(details, " · ")),
		Icon:  "o-shield-check",
		URL:   &n.URL,
	}
}

type UserRegistered struct {
	User models.User
	URL  string
}

func (UserRegistered) Type() string {
	return "user_registered"
}

func (n UserRegistered) Content() Content {
	return Content{
		Title: "New user registered",
		Body:  new(n.User.Name + " · " + n.User.Email),
		Icon:  "o-user-plus",
		URL:   &n.URL,
	}
}

type BackupFailed struct {
	URL string
}

func (BackupFailed) Type() string {
	return "backup_failed"
}

func (n BackupFailed) Content() Content {
	return Content{
		Title: "Backup failed",
		Body:  new("Details are in the log."),
		Icon:  "o-exclamation-triangle",
		URL:   &n.URL,
	}
}
