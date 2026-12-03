package jobs

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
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

	check := monitoring.Probe(ctx, link.URL)
	check.LinkID = link.ID

	return model.Create(ctx, &check)
}
