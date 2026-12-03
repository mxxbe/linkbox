package jobs

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
	"app/support/monitoring"
)

type CheckLink struct {
	LinkID int64
}

func (j CheckLink) Handle(ctx context.Context) error {
	link, err := model.Find[models.Link](ctx, j.LinkID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	check := monitoring.Probe(ctx, link.URL, services.From(ctx).Probe)
	check.LinkID = link.ID

	return model.Create(ctx, &check)
}

// DispatchCheck books the link's next probe first, so a slow queue never leads to a double dispatch.
func DispatchCheck(ctx context.Context, link models.Link, now time.Time) error {
	next := monitoring.NextCheck(now, link.IntervalSeconds)

	if _, err := db.Table("links").WhereEq("id", link.ID).Update(ctx, db.Values{"next_check_at": next}); err != nil {
		return err
	}

	_, err := queue.Dispatch(ctx, CheckLink{LinkID: link.ID})

	return err
}
