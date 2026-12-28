package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPanelTables(ctx context.Context) error {
	tables := []struct {
		name   string
		define func(table *schema.Blueprint)
	}{
		{"app_settings", func(table *schema.Blueprint) {
			table.String("key")
			table.JSON("value").Nullable()
			table.Timestamps()
			table.Primary("key")
		}},
		{"module_visits", func(table *schema.Blueprint) {
			table.ID()
			table.ForeignID("user_id").Constrained().CascadeOnDelete()
			table.String("module_ref")
			table.Integer("visit_count").Default(0)
			table.Timestamp("last_visited_at")
			table.Timestamps()
			table.Unique("user_id", "module_ref")
		}},
		{"notifications", func(table *schema.Blueprint) {
			table.UUID("id")
			table.String("type")
			table.Morphs("notifiable")
			table.Text("data")
			table.Timestamp("read_at").Nullable()
			table.Timestamps()
			table.Primary("id")
		}},
	}

	for _, table := range tables {
		if err := schema.Create(ctx, table.name, table.define); err != nil {
			return err
		}
	}

	return nil
}
