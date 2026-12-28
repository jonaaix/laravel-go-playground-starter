package listeners

import (
	"context"

	easybackups "github.com/jonaaix/laravel-go-easy-backups"

	"app/models"
	"app/notifications"
	"app/panel/logs"
)

func ReportFailedBackup(ctx context.Context, _ easybackups.BackupFailed) error {
	admins, err := models.PanelUsers().Get(ctx)
	if err != nil {
		return err
	}

	return notifications.Send(ctx, notifications.BackupFailed{URL: logs.Page.URL()}, admins...)
}
