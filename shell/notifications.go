package shell

import (
	"cmp"
	"context"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
	"app/support/heroicons"
	"app/support/isotime"
)

const notificationLimit = 20

type notificationItem struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Body      *string `json:"body"`
	URL       *string `json:"url"`
	Icon      string  `json:"icon"`
	Read      bool    `json:"read"`
	CreatedAt *string `json:"createdAt"`
}

func listNotifications(r *web.Request) *web.Response {
	userID := r.User[models.User]().ID
	unread, err := notifications.Unread(r, userID)
	if err != nil {
		return web.Fail(err)
	}
	latest, err := notifications.Of(userID).Latest().Limit(notificationLimit).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]notificationItem, 0, len(latest))
	for _, notification := range latest {
		items = append(items, newItem(r, notification))
	}

	return web.JSON(map[string]any{"data": map[string]any{"unread": unread, "items": items}})
}

func newItem(ctx context.Context, notification notifications.Notification) notificationItem {
	content := notification.Data.V

	return notificationItem{
		ID:        notification.ID,
		Title:     content.Title,
		Body:      content.Body,
		URL:       localPath(ctx, content.URL),
		Icon:      cmp.Or(heroicons.Markup(content.Icon), heroicons.Markup("o-bell")),
		Read:      notification.ReadAt != nil,
		CreatedAt: isotime.Of(notification.CreatedAt),
	}
}

func localPath(ctx context.Context, address *string) *string {
	if address == nil || strings.Contains(*address, `\`) || strings.HasPrefix(*address, "//") {
		return nil
	}

	target, err := url.Parse(*address)
	if err != nil || !strings.HasPrefix(target.Path, "/") {
		return nil
	}
	if target.Host != "" {
		own, err := url.Parse(config.From(ctx).App.URL)
		if err != nil || target.Hostname() != own.Hostname() {
			return nil
		}
	}

	return new(target.RequestURI())
}

func readNotification(r *web.Request) *web.Response {
	own := notifications.Of(r.User[models.User]().ID).WhereEq("id", r.PathValue("notification"))
	if _, err := own.First(r); err != nil {
		return web.Fail(err)
	}
	if err := notifications.MarkRead(r, own); err != nil {
		return web.Fail(err)
	}

	return unreadCount(r)
}

func readAllNotifications(r *web.Request) *web.Response {
	if err := notifications.MarkRead(r, notifications.Of(r.User[models.User]().ID)); err != nil {
		return web.Fail(err)
	}

	return unreadCount(r)
}

func unreadCount(r *web.Request) *web.Response {
	unread, err := notifications.Unread(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]any{"unread": unread}})
}
