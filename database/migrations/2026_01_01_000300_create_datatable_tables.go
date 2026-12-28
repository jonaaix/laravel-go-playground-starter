package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDatatableTables(ctx context.Context) error {
	err := schema.Create(ctx, "datatable_view_profiles", func(table *schema.Blueprint) {
		table.ID()
		table.String("public_ref").Length(10).Unique()
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.String("section").Length(60)
		table.String("name").Length(60)
		table.JSON("payload")
		table.Boolean("is_default").Default(false)
		table.Timestamps()
		table.Index("section", "user_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "datatable_preferences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("section").Length(60)
		table.String("key").Length(60)
		table.JSON("value").Nullable()
		table.Timestamps()
		table.Unique("user_id", "section", "key")
	})
}
