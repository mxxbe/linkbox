package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitoringTables(ctx context.Context) error {
	err := schema.Create(ctx, "links", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("url").Length(2000)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "link_checks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("link_id").Constrained().CascadeOnDelete()
		table.Boolean("ok")
		table.Integer("status_code").Nullable()
		table.BigInteger("response_ms").Nullable()
		table.String("error").Nullable()
		table.Timestamps()
		table.Index("link_id", "created_at")
	})
}
