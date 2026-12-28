package panel_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
)

const (
	failure = `{"time":"2026-10-26T09:03:00Z","level":"error","message":"Payment failed","method":"POST","path":"/orders","stack":"goroutine 1\nmain.go:7"}`
	warning = `{"time":"2026-10-26T09:02:00Z","level":"warning","message":"Mail is slow","job":"SendInvoice","attempt":2}`
	info    = `{"time":"2026-10-26T09:01:00Z","level":"info","message":"Order placed"}`
)

func writeLog(t *testing.T, client *laraveltest.Client, name string, lines ...string) {
	t.Helper()

	directory := config.From(client.Context()).App.StoragePath("logs")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, name)
	t.Cleanup(func() { _ = os.Remove(path) })
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTheNewestLogEntriesComeFirst(t *testing.T) {
	client, _ := signedIn(t)
	writeLog(t, client, "laravel-2001-01-01.log", info, "not json at all", warning, failure)

	client.GetJSON("/admin/logs/data?day=2001-01-01").
		AssertJSONPath("data.meta.total", 4).
		AssertJSONPath("data.rows.0.message", "Payment failed").
		AssertJSONPath("data.rows.0.source", "POST /orders").
		AssertJSONPath("data.rows.0.stack", "goroutine 1\nmain.go:7").
		AssertJSONPath("data.rows.0.time", "2026-10-26T09:03:00+00:00").
		AssertJSONPath("data.rows.1.source", "SendInvoice").
		AssertJSONPath("data.rows.1.fields.0", object{"name": "attempt", "value": "2"}).
		AssertJSONPath("data.rows.2.message", "not json at all").
		AssertJSONPath("data.rows.2.time", nil)
	client.GetJSON("/admin/logs/data?day=2001-01-01&dir=asc").AssertJSONPath("data.rows.0.message", "Order placed")
}

func TestLogEntriesAreSearchedAndFiltered(t *testing.T) {
	client, _ := signedIn(t)
	writeLog(t, client, "laravel-2001-01-01.log", info, warning, failure)

	client.GetJSON("/admin/logs/data?day=2001-01-01&q=INVOICE").AssertJSONCount("data.rows", 1).AssertJSONPath("data.rows.0.message", "Mail is slow")
	client.GetJSON("/admin/logs/data?day=2001-01-01&level=error").AssertJSONCount("data.rows", 1).AssertJSONPath("data.rows.0.level", "error")
	client.GetJSON("/admin/logs/data?day=2001-01-01&level=error&q=slow").AssertJSONCount("data.rows", 0)
}

func TestLogEntriesArePaged(t *testing.T) {
	client, _ := signedIn(t)
	lines := make([]string, 0, 35)
	for number := range 35 {
		lines = append(lines, fmt.Sprintf(`{"level":"info","message":"Entry %d"}`, number+1))
	}
	writeLog(t, client, "laravel-2001-01-01.log", lines...)

	client.GetJSON("/admin/logs/data?day=2001-01-01&page=2").
		AssertJSONCount("data.rows", 5).
		AssertJSONPath("data.meta.lastPage", 2).
		AssertJSONPath("data.rows.4.message", "Entry 1")
	client.GetJSON("/admin/logs/data?day=2001-01-01&page=9").AssertJSONPath("data.meta.page", 2).AssertJSONCount("data.rows", 5)
}

func TestOnlyDailyLogFilesAreOffered(t *testing.T) {
	client, _ := signedIn(t)
	writeLog(t, client, "laravel-2001-01-01.log", info)
	writeLog(t, client, "secret.log", `{"level":"info","message":"Secret"}`)
	writeLog(t, client, "laravel-latest.log", `{"level":"info","message":"Secret"}`)

	client.Get("/admin/logs?day=2001-01-01").AssertProp("initial.day", "2001-01-01").AssertDontSee("latest")
	for _, day := range []string{"latest", "../logs/secret", "2001-01-01.log/../../secret", "%2e%2e%2fsecret"} {
		client.GetJSON("/admin/logs/data?day=" + day).AssertOK().AssertDontSee("Secret")
	}
}
