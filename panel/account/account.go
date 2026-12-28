package account

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/panel/access"
	"app/shell"
	"app/support/isotime"
	"app/support/useragent"
)

const sessionsPath = "/sessions"

var Page = &shell.Page{
	Name:      "account",
	Title:     "Account",
	Icon:      "o-user-circle",
	Slug:      "account",
	Component: "Account/Account",
	Props:     props,
	Routes: func(route *routing.Router) {
		route.Delete(sessionsPath, signOutOthers)
	},
}

type session struct {
	Device       string  `json:"device"`
	Browser      string  `json:"browser"`
	Platform     string  `json:"platform"`
	IP           *string `json:"ip"`
	LastActiveAt *string `json:"lastActiveAt"`
	IsCurrent    bool    `json:"isCurrent"`
}

type sessionRow struct {
	ID           string
	IPAddress    *string `db:"ip_address"`
	UserAgent    *string `db:"user_agent"`
	LastActivity time.Time
}

func props(r *web.Request, _ *shell.Panel) (inertia.Props, error) {
	user := r.User[models.User]()
	sessions, err := sessionsOf(r, user.ID, r.Session().ID())
	if err != nil {
		return nil, err
	}

	urls := access.AccountURLs()
	urls["otherSessions"] = shell.Path + "/account" + sessionsPath

	return inertia.Props{
		"profile":   map[string]string{"name": user.Name, "email": user.Email},
		"twoFactor": map[string]bool{"enabled": auth.HasTwoFactor(user)},
		"sessions":  sessions,
		"status":    r.Session().Get("status"),
		"urls":      urls,
	}, nil
}

func sessionsOf(ctx context.Context, userID int64, currentID string) ([]session, error) {
	settings := config.From(ctx).Session
	if settings.Driver != "database" {
		return nil, nil
	}

	rows, err := db.Table("sessions").
		Select("id", "ip_address", "user_agent", "last_activity").
		WhereEq("user_id", userID).
		WhereGe("last_activity", date.Now(ctx).Add(-settings.Lifetime)).
		OrderByDesc("last_activity").
		Get[sessionRow](ctx)
	if err != nil {
		return nil, err
	}

	sessions := make([]session, 0, len(rows))
	for _, row := range rows {
		header := ""
		if row.UserAgent != nil {
			header = *row.UserAgent
		}
		agent := useragent.Parse(header)
		sessions = append(sessions, session{
			Device:       agent.Device,
			Browser:      agent.Browser,
			Platform:     agent.Platform,
			IP:           row.IPAddress,
			LastActiveAt: isotime.Of(&row.LastActivity),
			IsCurrent:    row.ID == currentID,
		})
	}
	slices.SortStableFunc(sessions, func(a, b session) int { return cmp.Compare(rank(a), rank(b)) })

	return sessions, nil
}

func rank(s session) int {
	if s.IsCurrent {
		return 0
	}

	return 1
}

type confirmation struct {
	Password string `json:"password"`
}

func (c *confirmation) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Password, rule.Required))
}

func signOutOthers(r *web.Request) *web.Response {
	given, err := r.ValidateIn[confirmation]("otherSessions")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.LogoutOtherDevices(r, given.Password); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "other-sessions-signed-out")
}
