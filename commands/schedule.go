package commands

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"app/jobs"
	"app/models"
	"app/support/monitoring"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("dispatch-link-checks", func(ctx context.Context) error {
		return DispatchDueChecks(ctx, time.Now())
	}).EveryMinute()
}

// DispatchDueChecks queues a probe for every link whose time has come and books its next one.
func DispatchDueChecks(ctx context.Context, now time.Time) error {
	links, err := model.Query[models.Link]().Get(ctx)
	if err != nil {
		return err
	}

	for _, link := range monitoring.Due(links, now) {
		if err := jobs.DispatchCheck(ctx, link, now); err != nil {
			return err
		}
	}

	return nil
}
