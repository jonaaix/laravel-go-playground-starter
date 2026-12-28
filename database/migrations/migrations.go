package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_01_01_000000_create_framework_tables", Run: createFrameworkTables},
	{Name: "2026_01_01_000100_create_users_table", Run: createUsersTable},
	{Name: "2026_01_01_000200_create_panel_tables", Run: createPanelTables},
	{Name: "2026_01_01_000300_create_datatable_tables", Run: createDatatableTables},
}
