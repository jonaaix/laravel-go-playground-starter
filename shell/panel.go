package shell

import (
	"cmp"
	"net/http"
	"slices"

	"github.com/cape-ui/laravel-go/search"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
	"app/support/heroicons"
)

type Panel struct {
	ID      string
	Label   string
	Primary string
	Pages   []*Page
	Account *Page
	Logout  string
	Search  search.Endpoint
	Opened  func(r *web.Request, user *models.User, page *Page) error
}

type RequireAccess struct{}

func (RequireAccess) Handle(r *web.Request, next web.Next) *web.Response {
	if user := r.User[models.User](); user == nil || !user.CanAccessAdminPanel() {
		return web.Fail(auth.DenyWithStatus(http.StatusForbidden))
	}

	return next(r)
}

func (p *Panel) Routes(route *routing.Router) {
	inside := route.Prefix(Path).Middleware(auth.Authenticate{}, RequireAccess{})

	for _, page := range p.Pages {
		shown := inside.Get("/"+page.Slug, p.show(page))
		if page.Slug == "" {
			shown.Name("dashboard")
		}
		if page.Routes != nil {
			page.Routes(inside.Prefix("/" + page.Slug))
		}
	}

	inside.Prefix("/shell").Group(func(route *routing.Router) {
		route.Get("/search", p.Search.Search)
		route.Patch("/preferences", updatePreferences)
		route.Get("/notifications", listNotifications)
		route.Post("/notifications/read-all", readAllNotifications)
		route.Post("/notifications/{notification}/read", readNotification)
	})

	inside.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func (p *Panel) show(page *Page) web.Handler {
	return func(r *web.Request) *web.Response {
		if err := p.Opened(r, r.User[models.User](), page); err != nil {
			r.Report(err)
		}

		props, err := page.Props(r, p)
		if err != nil {
			return web.Fail(err)
		}
		inertia.Share(r, "page", map[string]any{"title": page.Title, "breadcrumbs": page.breadcrumbs()})

		return inertia.Render(page.Component, props)
	}
}

func (p *Panel) Share(r *web.Request) (inertia.Props, error) {
	user := r.User[models.User]()
	props := inertia.Props{
		"app":          map[string]any{"name": config.From(r).App.Name},
		"locale":       config.From(r).App.Locale,
		"csrfToken":    r.Session().Token(),
		"translations": map[string]string{},
		"auth":         map[string]any{"user": identityOf(user)},
		"flash": map[string]any{
			"success": r.Session().Get("success"),
			"error":   r.Session().Get("error"),
			"status":  r.Session().Get("status"),
		},
		"shell": nil,
	}
	if user == nil {
		return props, nil
	}

	frame, err := p.frame(r, user)
	if err != nil {
		return nil, err
	}
	props["shell"] = frame

	return props, nil
}

func identityOf(user *models.User) map[string]any {
	if user == nil {
		return nil
	}

	return map[string]any{"id": user.ID, "name": user.Name, "email": user.Email, "initials": user.Initials()}
}

func (p *Panel) frame(r *web.Request, user *models.User) (map[string]any, error) {
	frame := map[string]any{
		"panel":          map[string]any{"id": p.ID, "label": p.Label, "primary": p.Primary, "homeUrl": Path},
		"navigation":     []navigationItem{},
		"searchUrl":      nil,
		"notifications":  nil,
		"preferences":    map[string]any{"appearance": appearanceOf(user)},
		"preferencesUrl": Path + "/shell/preferences",
		"accountUrl":     nil,
		"logoutUrl":      p.Logout,
	}
	if !user.CanAccessAdminPanel() {
		return frame, nil
	}

	unread, err := notifications.Unread(r, user.ID)
	if err != nil {
		return nil, err
	}

	frame["navigation"] = p.navigation()
	frame["searchUrl"] = Path + "/shell/search"
	frame["accountUrl"] = p.Account.URL()
	frame["notifications"] = map[string]any{
		"unread":     unread,
		"channel":    notifications.Channel(*user),
		"indexUrl":   Path + "/shell/notifications",
		"readUrl":    Path + "/shell/notifications/__ID__/read",
		"readAllUrl": Path + "/shell/notifications/read-all",
	}

	return frame, nil
}

func (p *Panel) navigation() []navigationItem {
	pinned := slices.DeleteFunc(slices.Clone(p.Pages), func(page *Page) bool { return page.NavigationSort == 0 })
	slices.SortStableFunc(pinned, func(a, b *Page) int { return cmp.Compare(a.NavigationSort, b.NavigationSort) })

	items := make([]navigationItem, 0, len(pinned))
	for _, page := range pinned {
		items = append(items, navigationItem{Label: page.Title, URL: page.URL(), Icon: heroicons.Markup(page.Icon)})
	}

	return items
}
