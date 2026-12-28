package users

import (
	"net/http"

	"github.com/cape-ui/laravel-go/datagrid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/panel/modules"
	"app/shell"
	"app/support/isotime"
	"app/support/listing"
	"app/support/passwords"
)

const (
	section = "users_list"
	active  = "active"
	blocked = "disabled"
)

var (
	statuses = []string{active, blocked}
	columns  = []string{"name", "email", "status", "last_login_at", "created_at", "actions"}
	sorting  = listing.SortedBy("created_at", "name", "email", "last_login_at")
)

var preferences = datagrid.Preferences{Section: section, Settings: []datagrid.Setting{
	datagrid.Columns(columns...),
	datagrid.Choice("mode", []string{"table", "cards"}, "table"),
}}

var views = datagrid.ViewProfiles{Section: section, Fields: []datagrid.Field{
	datagrid.Text("q"),
	datagrid.OneOf("status", statuses),
	datagrid.OneOf("sort", sorting.Sortable),
	datagrid.OneOf("dir", []string{"asc", "desc"}),
	datagrid.OneOf("perPage", listing.PageSizes),
	datagrid.KeyList("cols", columns),
}}

var Page = &shell.Page{
	Name:      "users",
	Title:     "Users",
	Icon:      "o-users",
	Slug:      "users",
	Component: "Users/Users",
	Group:     modules.Administration,
	Parent:    modules.Page,
	Props:     props,
	Routes: func(route *routing.Router) {
		route.Get("/data", data)
		route.Post("/users", store)
		route.Put("/users/{user}", update)
		route.Delete("/users/{user}", destroy)
		route.Patch("/preferences", preferences.Update)
		route.Post("/profiles", views.Store)
		route.Patch("/profiles/{profile}", views.Update)
		route.Delete("/profiles/{profile}", views.Destroy)
	},
}

func currentID(r *web.Request) int64 {
	return r.User[models.User]().ID
}

func props(r *web.Request, _ *shell.Panel) (inertia.Props, error) {
	const base = shell.Path + "/users"

	saved, err := views.For(r, currentID(r))
	if err != nil {
		return nil, err
	}
	shared, err := views.Shared(r, r.URL.Query().Get("view"), currentID(r))
	if err != nil {
		return nil, err
	}
	remembered, err := preferences.For(r, currentID(r))
	if err != nil {
		return nil, err
	}

	state, status := stateOf(r)

	return inertia.Props{
		"dataUrl":        base + "/data",
		"storeUrl":       base + "/users",
		"updateUrl":      base + "/users/__ID__",
		"destroyUrl":     base + "/users/__ID__",
		"preferencesUrl": base + "/preferences",
		"profilesUrl":    base + "/profiles",
		"profileUrl":     base + "/profiles/__REF__",
		"profiles":       saved,
		"activeProfile":  shared,
		"preferences":    remembered,
		"perPageOptions": listing.PageSizes,
		"initial": map[string]any{
			"q": state.Q, "status": status, "sort": state.Sort, "dir": state.Dir, "page": state.Page, "perPage": state.PerPage,
		},
	}, nil
}

func stateOf(r *web.Request) (datagrid.State, string) {
	query := r.URL.Query()

	return sorting.State(query), listing.Allowed(query.Get("status"), statuses, "")
}

type row struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	EmailVerified bool    `json:"emailVerified"`
	IsDisabled    bool    `json:"isDisabled"`
	IsSelf        bool    `json:"isSelf"`
	LastLoginAt   *string `json:"lastLoginAt"`
	CreatedAt     *string `json:"createdAt"`
}

func rowFor(viewerID int64) func(models.User) row {
	return func(user models.User) row {
		return row{
			ID:            user.ID,
			Name:          user.Name,
			Email:         user.Email,
			EmailVerified: user.EmailVerifiedAt != nil,
			IsDisabled:    user.IsDisabled,
			IsSelf:        user.ID == viewerID,
			LastLoginAt:   isotime.Of(user.LastLoginAt),
			CreatedAt:     isotime.Of(user.CreatedAt),
		}
	}
}

func data(r *web.Request) *web.Response {
	state, status := stateOf(r)

	query := model.Query[models.User]().
		When(state.Q != "", func(query *model.Builder[models.User]) *model.Builder[models.User] {
			return query.WhereGroup(func(group *model.Builder[models.User]) *model.Builder[models.User] {
				return group.WhereLike("name", "%"+state.Q+"%", false).OrWhereLike("email", "%"+state.Q+"%", false)
			})
		}).
		WhereEqIf(status != "", "is_disabled", status == blocked).
		OrderByDirection(state.Sort, state.Direction()).
		OrderBy("id")

	rows, err := datagrid.Paginate(r, query.Paginate, state, datagrid.Each(rowFor(currentID(r))))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": rows})
}

type input struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Password      string `json:"password"`
	EmailVerified *bool  `json:"emailVerified"`
	IsDisabled    *bool  `json:"isDisabled"`
}

func (i *input) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.User]()
	if id := r.PathValue("user"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(i,
		rule.Field(&i.Name, rule.Required, rule.Max(255)),
		rule.Field(&i.Email, rule.Required, rule.Email, rule.Max(255), unique),
		rule.Field(&i.Password, rule.When(r.PathValue("user") == "", rule.Required), passwords.Acceptable),
		rule.Field(&i.EmailVerified, rule.Required),
		rule.Field(&i.IsDisabled, rule.Required),
	), nil
}

func store(r *web.Request) *web.Response {
	given, err := r.Validate[input]()
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, given.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:       given.Name,
		Email:      given.Email,
		Password:   hashed,
		IsDisabled: *given.IsDisabled,
	}
	if *given.EmailVerified {
		user.EmailVerifiedAt = new(date.Now(r))
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": rowFor(currentID(r))(user)}).WithStatus(http.StatusCreated)
}

func update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	given, err := r.Validate[input]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": given.Name, "email": given.Email}
	switch {
	case !*given.EmailVerified:
		values["email_verified_at"] = nil
	case user.EmailVerifiedAt == nil:
		values["email_verified_at"] = date.Now(r)
	}
	// Nobody can lock themselves out; the switch is hidden for the own row as well.
	if user.ID != currentID(r) {
		values["is_disabled"] = *given.IsDisabled
	}
	if given.Password != "" {
		if values["password"], err = hash.Make(r, given.Password); err != nil {
			return web.Fail(err)
		}
	}
	if err := model.Update(r, &user, values); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": rowFor(currentID(r))(user)})
}

func destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == currentID(r) {
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "You cannot delete your own account."))
	}
	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]int64{"id": user.ID}})
}
