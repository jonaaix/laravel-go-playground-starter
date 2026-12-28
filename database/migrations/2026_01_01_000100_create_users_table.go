package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.Text("two_factor").Nullable()
		table.Boolean("is_disabled").Default(false)
		table.Timestamp("last_login_at").Nullable()
		table.RememberToken()
		table.JSON("shell_preferences").Nullable()
		table.Timestamps()
	})
}
