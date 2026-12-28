package panel_test

import (
	"net/url"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/notifications"
)

func TestANotificationReachesTheOpenPanel(t *testing.T) {
	client, user := signedIn(t)
	broadcasts := broadcasttest.New(client)
	client.Get("/admin").AssertProp("shell.notifications.channel", notifications.Channel(*user))

	notify(t, client, *user, message{Title: "Look"})

	sent := broadcasts.Broadcasts()
	if len(sent) != 1 || sent[0].Name != notifications.ArrivedEvent {
		t.Fatalf("unexpected broadcasts: %+v", sent)
	}
	if channel := sent[0].Channels[0].String(); channel != "private-"+notifications.Channel(*user) {
		t.Errorf("sent to %s", channel)
	}
	if _, leaked := sent[0].Payload()["title"]; leaked {
		t.Error("the content left the server")
	}
}

func TestOnlyTheOwnChannelIsOpen(t *testing.T) {
	reverb := laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test",
		"REVERB_APP_SECRET":    "test",
		"REVERB_HOST":          "127.0.0.1",
	})
	client, user := signedIn(t, reverb)
	other := client.Create(factories.User)
	blocked := client.Create(factories.User, func(user *models.User) { user.IsDisabled = true })

	subscribe := func(browser *laraveltest.Client, target models.User) *webtest.Response {
		return browser.Post("/broadcasting/auth", url.Values{
			"socket_id": {"1234.5678"}, "channel_name": {"private-" + notifications.Channel(target)},
		})
	}
	subscribe(client, *user).AssertOK().AssertSee("auth")
	subscribe(client, other).AssertStatus(403)
	subscribe(client.NewBrowser().ActingAs(&blocked), blocked).AssertStatus(403)
}
