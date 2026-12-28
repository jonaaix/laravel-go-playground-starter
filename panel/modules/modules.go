package modules

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/cape-ui/laravel-go/search"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/shell"
	"app/support/heroicons"
)

var (
	Administration = &shell.Group{Key: "administration", Label: "Administration", Icon: "o-shield-check", Accent: "180"}
	System         = &shell.Group{Key: "system", Label: "System", Icon: "o-server-stack", Accent: "muted"}
)

var groups = []*shell.Group{Administration, System}

var Page = &shell.Page{
	Name:           "modules",
	Title:          "Modules",
	Icon:           "o-squares-2x2",
	Slug:           "modules",
	Component:      "Modules/Modules",
	NavigationSort: 2,
	Props:          props,
}

type groupView struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Icon    string  `json:"icon"`
	Accent  string  `json:"accent"`
	Entries []entry `json:"entries"`
}

type entry struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Icon  string `json:"icon"`
}

func props(r *web.Request, panel *shell.Panel) (inertia.Props, error) {
	listed := []groupView{}
	for _, group := range groups {
		var entries []entry
		for _, page := range pagesOf(panel) {
			if page.Group == group {
				entries = append(entries, entry{Label: page.Title, URL: page.URL(), Icon: heroicons.Markup(page.Icon)})
			}
		}
		if len(entries) > 0 {
			listed = append(listed, groupView{
				Key:     group.Key,
				Label:   group.Label,
				Icon:    heroicons.Markup(group.Icon),
				Accent:  group.Accent,
				Entries: entries,
			})
		}
	}

	return inertia.Props{
		"groups":  listed,
		"initial": map[string]string{"q": strings.TrimSpace(r.URL.Query().Get("q"))},
	}, nil
}

func pagesOf(panel *shell.Panel) []*shell.Page {
	pages := slices.DeleteFunc(slices.Clone(panel.Pages), func(page *shell.Page) bool { return page.Group == nil })
	slices.SortStableFunc(pages, func(a, b *shell.Page) int {
		return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})

	return pages
}

func SearchSource(panel *shell.Panel) search.Source {
	return search.Source{
		Key:   "modules",
		Label: "Modules",
		Search: func(_ context.Context, query string, limit int) ([]search.Hit, error) {
			needle := strings.ToLower(query)

			var hits []search.Hit
			for _, page := range pagesOf(panel) {
				if !strings.Contains(strings.ToLower(page.Title), needle) && !strings.Contains(strings.ToLower(page.Group.Label), needle) {
					continue
				}
				if len(hits) == limit {
					break
				}
				hits = append(hits, search.Hit{
					Title:    page.Title,
					URL:      page.URL(),
					Subtitle: page.Group.Label,
					Icon:     page.Icon,
				})
			}

			return hits, nil
		},
	}
}
