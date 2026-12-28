package shell

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

const Path = "/admin"

type Group struct {
	Key    string
	Label  string
	Icon   string
	Accent string
}

type Page struct {
	Name           string
	Title          string
	Icon           string
	Slug           string
	Component      string
	Group          *Group
	NavigationSort int
	Parent         *Page
	Props          func(r *web.Request, panel *Panel) (inertia.Props, error)
	Routes         func(route *routing.Router)
}

type crumb struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type navigationItem struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Icon  string `json:"icon"`
}

func (p *Page) Ref() string {
	return "admin." + p.Name
}

func (p *Page) URL(segments ...string) string {
	url := Path
	for _, segment := range append([]string{p.Slug}, segments...) {
		if segment != "" {
			url += "/" + strings.Trim(segment, "/")
		}
	}

	return url
}

func (p *Page) breadcrumbs() []crumb {
	var trail []crumb
	for current := p; current != nil; current = current.Parent {
		trail = append([]crumb{{Label: current.Title, URL: current.URL()}}, trail...)
	}
	if len(trail) < 2 {
		return []crumb{}
	}

	return trail
}
