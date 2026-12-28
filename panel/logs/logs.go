package logs

import (
	"context"
	"fmt"
	"slices"

	"github.com/cape-ui/laravel-go/datagrid"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/panel/modules"
	"app/shell"
	"app/support/dailylog"
	"app/support/isotime"
	"app/support/listing"
)

const stack = "stack"

var sorting = newestFirst()

var Page = &shell.Page{
	Name:      "logs",
	Title:     "Logs",
	Icon:      "o-document-text",
	Slug:      "logs",
	Component: "Logs/Logs",
	Group:     modules.System,
	Parent:    modules.Page,
	Props:     props,
	Routes: func(route *routing.Router) {
		route.Get("/data", data)
	},
}

func newestFirst() datagrid.Listing {
	sorted := listing.SortedBy("time")
	sorted.Descending = true

	return sorted
}

type row struct {
	ID      string           `json:"id"`
	Time    *string          `json:"time"`
	Level   string           `json:"level"`
	Message string           `json:"message"`
	Source  string           `json:"source"`
	Fields  []dailylog.Field `json:"fields"`
	Stack   string           `json:"stack"`
}

func directory(ctx context.Context) dailylog.Directory {
	return dailylog.Directory(config.From(ctx).App.StoragePath("logs"))
}

func stateOf(r *web.Request, days []string) (state datagrid.State, level, day string) {
	query := r.URL.Query()
	newest := ""
	if len(days) > 0 {
		newest = days[0]
	}

	return sorting.State(query), listing.Allowed(query.Get("level"), dailylog.Levels, ""), listing.Allowed(query.Get("day"), days, newest)
}

func props(r *web.Request, _ *shell.Panel) (inertia.Props, error) {
	days, err := directory(r).Days()
	if err != nil {
		return nil, err
	}
	state, level, day := stateOf(r, days)

	return inertia.Props{
		"dataUrl":        shell.Path + "/logs/data",
		"days":           days,
		"levels":         dailylog.Levels,
		"perPageOptions": listing.PageSizes,
		"initial": map[string]any{
			"q": state.Q, "level": level, "day": day, "sort": state.Sort, "dir": state.Dir, "page": state.Page, "perPage": state.PerPage,
		},
	}, nil
}

func data(r *web.Request) *web.Response {
	days, err := directory(r).Days()
	if err != nil {
		return web.Fail(err)
	}
	state, level, day := stateOf(r, days)
	if day == "" {
		return web.JSON(map[string]any{"data": datagrid.All([]row{})})
	}

	fetch := func(ctx context.Context, page pagination.Page) (*pagination.Paginator[dailylog.Entry], error) {
		filter := dailylog.Filter{Search: state.Q, Level: level}
		entries, total, err := directory(ctx).Read(day, filter, state.Dir == "desc", page.Offset(), page.Size)

		return pagination.New(entries, total, page), err
	}
	rows, err := datagrid.Paginate(r, fetch, state, datagrid.Each(rowOf(day)))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": rows})
}

func rowOf(day string) func(dailylog.Entry) row {
	return func(entry dailylog.Entry) row {
		shown := row{
			ID:      fmt.Sprintf("%s:%d", day, entry.Offset),
			Level:   entry.Level,
			Message: entry.Message,
			Source:  sourceOf(entry.Fields),
			Fields:  []dailylog.Field{},
		}
		if !entry.Time.IsZero() {
			shown.Time = isotime.Of(&entry.Time)
		}
		for _, field := range entry.Fields {
			if field.Name == stack {
				shown.Stack = field.Value
				continue
			}
			shown.Fields = append(shown.Fields, field)
		}

		return shown
	}
}

func sourceOf(fields []dailylog.Field) string {
	value := func(name string) string {
		index := slices.IndexFunc(fields, func(field dailylog.Field) bool { return field.Name == name })
		if index < 0 {
			return ""
		}

		return fields[index].Value
	}

	if path := value("path"); path != "" {
		return value("method") + " " + path
	}
	for _, name := range []string{"job", "task", "command"} {
		if source := value(name); source != "" {
			return source
		}
	}

	return ""
}
