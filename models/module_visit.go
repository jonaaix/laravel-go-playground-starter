package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type ModuleVisit struct {
	ID            int64
	UserID        int64
	ModuleRef     string `db:"module_ref"`
	VisitCount    int
	LastVisitedAt time.Time
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}

func RecordModuleVisit(ctx context.Context, userID int64, moduleRef string) error {
	now := date.Now(ctx)
	_, err := db.Table("module_visits").UpsertSet(ctx,
		[]db.Values{{
			"user_id": userID, "module_ref": moduleRef, "visit_count": 1,
			"last_visited_at": now, "created_at": now, "updated_at": now,
		}},
		[]string{"user_id", "module_ref"},
		db.Values{"visit_count": db.Raw("visit_count + 1"), "last_visited_at": now, "updated_at": now},
	)

	return err
}
