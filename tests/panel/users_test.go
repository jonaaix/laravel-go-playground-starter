package panel_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
)

func person(change object) object {
	values := object{"name": "New Person", "email": "new@example.com", "password": "a long password", "emailVerified": true, "isDisabled": false}
	for key, value := range change {
		values[key] = value
	}

	return values
}

func TestUsersAreListedFilteredAndSorted(t *testing.T) {
	client, user := signedIn(t)
	client.Create(factories.User, func(user *models.User) { user.Name = "Zoe Blocked"; user.IsDisabled = true })
	client.Create(factories.User, func(user *models.User) { user.Name = "Adam Active" })

	client.GetJSON("/admin/users/data").
		AssertJSONCount("data.rows", 3).
		AssertJSONPath("data.meta.total", 3).
		AssertJSONPath("data.rows.0.id", user.ID).
		AssertJSONPath("data.rows.0.isSelf", true)
	client.GetJSON("/admin/users/data?status=disabled").AssertJSONCount("data.rows", 1).AssertJSONPath("data.rows.0.name", "Zoe Blocked")
	client.GetJSON("/admin/users/data?status=active").AssertJSONCount("data.rows", 2)
	client.GetJSON("/admin/users/data?q=ADAM").AssertJSONCount("data.rows", 1).AssertJSONPath("data.rows.0.name", "Adam Active")
	client.GetJSON("/admin/users/data?sort=name&dir=desc").AssertJSONPath("data.rows.0.name", "Zoe Blocked")
	client.GetJSON("/admin/users/data?page=99").AssertJSONPath("data.meta.page", 1).AssertJSONCount("data.rows", 3)
	client.Get("/admin/users?q=adam&sort=password&perPage=7").
		AssertProp("initial.q", "adam").
		AssertProp("initial.sort", "created_at").
		AssertProp("initial.perPage", 30)
}

func TestAUserIsCreatedAndCanSignIn(t *testing.T) {
	client, _ := signedIn(t)

	client.PostJSON("/admin/users/users", person(nil)).AssertStatus(201).AssertJSONPath("data.name", "New Person")
	client.AssertDatabaseHas("users", db.Values{"email": "new@example.com", "is_disabled": false})

	created := models.User{Email: "new@example.com"}
	client.NewBrowser().Post("/admin/login", credentials(&created, "a long password")).AssertRedirect("/admin").AssertAuthenticated()
}

func TestInvalidUsersAreRefused(t *testing.T) {
	client, user := signedIn(t)

	cases := map[string]object{
		"name":          {"name": ""},
		"email":         {"email": user.Email},
		"password":      {"password": "short"},
		"emailVerified": {"emailVerified": nil},
	}
	for field, change := range cases {
		client.PostJSON("/admin/users/users", person(change)).AssertStatus(422).AssertInvalid(field)
	}
	client.PostJSON("/admin/users/users", person(object{"password": ""})).AssertInvalid("password")
	client.AssertDatabaseCount("users", 1)
}

func TestAUserIsChanged(t *testing.T) {
	client, _ := signedIn(t)
	other := client.Create(factories.User)
	path := fmt.Sprintf("/admin/users/users/%d", other.ID)

	client.PutJSON(path, person(object{"email": other.Email, "password": "", "emailVerified": false, "isDisabled": true})).
		AssertOK().
		AssertJSONPath("data.isDisabled", true).
		AssertJSONPath("data.emailVerified", false)

	before := other.Password
	client.Refresh(&other)
	if other.Password != before || !other.IsDisabled || other.Name != "New Person" {
		t.Fatalf("unexpected user after the change: %+v", other)
	}
	client.PutJSON("/admin/users/users/99999", person(nil)).AssertStatus(404)
}

func TestNobodyLocksThemselvesOut(t *testing.T) {
	client, user := signedIn(t)
	path := fmt.Sprintf("/admin/users/users/%d", user.ID)

	client.PutJSON(path, person(object{"email": user.Email, "isDisabled": true})).AssertJSONPath("data.isDisabled", false)
	client.DeleteJSON(path).AssertStatus(422)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_disabled": false})
}

func TestAUserIsDeleted(t *testing.T) {
	client, _ := signedIn(t)
	other := client.Create(factories.User)

	client.DeleteJSON(fmt.Sprintf("/admin/users/users/%d", other.ID)).AssertOK()
	client.AssertDatabaseMissing("users", db.Values{"id": other.ID})
}

func TestTableSettingsAreRememberedPerUser(t *testing.T) {
	client, _ := signedIn(t)
	other := client.Create(factories.User)

	client.Get("/admin/users").AssertProp("preferences.mode", "table")
	client.PatchJSON("/admin/users/preferences", object{"key": "mode", "value": "cards"}).AssertJSONPath("data.mode", "cards")
	client.PatchJSON("/admin/users/preferences", object{"key": "columns", "value": "-email,-email"}).AssertJSONPath("data.columns", "-email")

	client.Get("/admin/users").AssertProp("preferences.mode", "cards").AssertProp("preferences.columns", "-email")
	client.NewBrowser().ActingAs(&other).Get("/admin/users").AssertProp("preferences.mode", "table")

	client.PatchJSON("/admin/users/preferences", object{"key": "mode", "value": "list"}).AssertStatus(422)
	client.PatchJSON("/admin/users/preferences", object{"key": "columns", "value": "password"}).AssertStatus(422)
	client.PatchJSON("/admin/users/preferences", object{"key": "other", "value": "x"}).AssertStatus(422)
}

type savedView struct {
	Data struct {
		Profile struct {
			Ref string `json:"ref"`
		} `json:"profile"`
	} `json:"data"`
}

func TestViewsAreSavedAndShared(t *testing.T) {
	client, _ := signedIn(t)
	other := client.Create(factories.User)
	colleague := client.NewBrowser().ActingAs(&other)

	view := client.PostJSON("/admin/users/profiles", object{"name": "Blocked", "payload": object{"status": "disabled", "sort": "password", "extra": 1}}).
		AssertOK().
		AssertJSONPath("data.profile.payload", object{"status": "disabled"}).
		JSON[savedView]()
	path := "/admin/users/profiles/" + view.Data.Profile.Ref

	client.PatchJSON(path, object{"name": "Renamed", "is_default": true}).
		AssertJSONPath("data.profile.name", "Renamed").
		AssertJSONPath("data.profile.is_default", true)

	second := client.PostJSON("/admin/users/profiles", object{"name": "Second", "payload": object{}}).JSON[savedView]()
	client.PatchJSON("/admin/users/profiles/"+second.Data.Profile.Ref, object{"is_default": true}).AssertOK()
	client.AssertDatabaseHas("datatable_view_profiles", db.Values{"name": "Renamed", "is_default": false})

	colleague.Get("/admin/users?view="+view.Data.Profile.Ref).
		AssertProp("activeProfile.name", "Renamed").
		AssertPropCount("profiles", 0)
	colleague.PatchJSON(path, object{"name": "Taken"}).AssertStatus(403)
	colleague.DeleteJSON(path).AssertStatus(403)

	client.DeleteJSON(path).AssertJSONCount("data.profiles", 1)
	client.PostJSON("/admin/users/profiles", object{"name": "", "payload": object{}}).AssertStatus(422)
}
