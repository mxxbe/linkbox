package jobs

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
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

	check := probe(ctx, link.URL)
	check.LinkID = link.ID

	return model.Create(ctx, &check)
}

func probe(ctx context.Context, url string) models.Check {
	started := time.Now()
	res, err := httpclient.Timeout(10*time.Second).Get(ctx, url)
	elapsed := time.Since(started).Milliseconds()

	if err != nil {
		message := err.Error()

		return models.Check{Error: &message}
	}

	status := res.Status

	return models.Check{
		OK:         res.Successful() || res.Redirect(),
		StatusCode: &status,
		ResponseMs: &elapsed,
	}
}
