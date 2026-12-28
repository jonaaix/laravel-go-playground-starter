package panel_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var now = time.Date(2026, 10, 26, 10, 0, 0, 0, time.UTC)

type object = map[string]any

func newClient(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return tests.New(t, with...).TravelTo(now)
}

func signedIn(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, *models.User) {
	t.Helper()

	client := newClient(t, with...)
	user := client.Create(factories.User)

	return client.ActingAs(&user), &user
}
