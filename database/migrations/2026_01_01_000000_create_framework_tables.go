package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/queue"
	"go.laravel.com/session"
)

func createFrameworkTables(ctx context.Context) error {
	for _, create := range []func(context.Context) error{session.CreateTable, cache.CreateTables, queue.CreateTables} {
		if err := create(ctx); err != nil {
			return err
		}
	}

	return nil
}
