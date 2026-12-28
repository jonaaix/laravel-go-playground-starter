package dashboard

import (
	"cmp"
	"context"
	"math"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/panel/modules"
	"app/shell"
	"app/support/heroicons"
)

const (
	quickAccessLimit = 6
	halfLife         = 14 * 24 * time.Hour
)

var Page = &shell.Page{
	Name:           "dashboard",
	Title:          "Dashboard",
	Icon:           "o-home",
	Component:      "Dashboard/Dashboard",
	NavigationSort: 1,
	Props:          props,
}

type shortcut struct {
	Label string `json:"label"`
	Group string `json:"group"`
	URL   string `json:"url"`
	Icon  string `json:"icon"`
}

func props(r *web.Request, panel *shell.Panel) (inertia.Props, error) {
	user := r.User[models.User]()
	shortcuts, err := quickAccess(r, panel, user.ID)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"userName":    user.Name,
		"quickAccess": shortcuts,
		"modulesUrl":  modules.Page.URL(),
	}, nil
}

func quickAccess(ctx context.Context, panel *shell.Panel, userID int64) ([]shortcut, error) {
	visits, err := model.Query[models.ModuleVisit]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	slices.SortStableFunc(visits, func(a, b models.ModuleVisit) int {
		return cmp.Compare(score(b, now), score(a, now))
	})

	shortcuts := []shortcut{}
	for _, visit := range visits {
		index := slices.IndexFunc(panel.Pages, func(page *shell.Page) bool {
			return page.Group != nil && page.Ref() == visit.ModuleRef
		})
		if index < 0 || len(shortcuts) == quickAccessLimit {
			continue
		}

		page := panel.Pages[index]
		shortcuts = append(shortcuts, shortcut{
			Label: page.Title,
			Group: page.Group.Label,
			URL:   page.URL(),
			Icon:  heroicons.Markup(page.Icon),
		})
	}

	return shortcuts, nil
}

func score(visit models.ModuleVisit, now time.Time) float64 {
	idle := max(0, now.Sub(visit.LastVisitedAt))

	return float64(visit.VisitCount) * math.Pow(0.5, float64(idle)/float64(halfLife))
}
