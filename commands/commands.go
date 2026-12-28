package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/schedule"
)

var All = []laravel.Command{}

func Schedule(_ context.Context, _ *schedule.Schedule) {
	// Local database backup every 4 hours, kept for 14 days. Uncomment and name the parameter s to enable.
	// s.Command("easy-backups:db:create --local --compress --max-local-days=14").EveryFourHours().WithoutOverlapping()
}
