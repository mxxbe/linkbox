package commands

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("dispatch-link-checks", dispatchLinkChecks).EveryMinute()
}

func dispatchLinkChecks(ctx context.Context) error {
	ids, err := db.Table("links").Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, id := range ids {
		if _, err := queue.Dispatch(ctx, jobs.CheckLink{LinkID: id}); err != nil {
			return err
		}
	}

	return nil
}
