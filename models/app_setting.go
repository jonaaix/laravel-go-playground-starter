package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

const RegistrationEnabled = "registration_enabled"

type appSetting struct {
	Value *db.JSON[any]
}

func RegistrationOpen(ctx context.Context) (bool, error) {
	return settingEnabled(ctx, RegistrationEnabled, true)
}

func settingEnabled(ctx context.Context, key string, fallback bool) (bool, error) {
	row, err := db.Table("app_settings").Select("value").WhereEq("key", key).First[appSetting](ctx)
	setting, err := auth.Found(&row, err)
	if err != nil || setting == nil || setting.Value == nil {
		return fallback, err
	}
	enabled, _ := setting.Value.V.(bool)

	return enabled, nil
}

func SaveSetting(ctx context.Context, key string, value any) error {
	now := date.Now(ctx)
	_, err := db.Table("app_settings").Upsert(ctx,
		[]db.Values{{"key": key, "value": db.NewJSON(value), "created_at": now, "updated_at": now}},
		[]string{"key"},
		[]string{"value", "updated_at"},
	)

	return err
}
