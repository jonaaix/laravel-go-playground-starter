package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
)

func Channels(channel *routing.Channels) {
	channel.Private(notifications.ChannelPrefix+"{user}", func(r *web.Request, user *models.User) (bool, error) {
		return user.CanAccessAdminPanel() && r.PathValue("user") == user.AuthIdentifier(), nil
	})
}
