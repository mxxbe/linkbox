package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIntervalsTraceDetailsAndStatusPages(ctx context.Context) error {
	err := schema.Alter(ctx, "links", func(table *schema.Blueprint) {
		table.Integer("interval_seconds").Default(60)
		table.Timestamp("next_check_at").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "link_checks", func(table *schema.Blueprint) {
		table.String("remote_ip").Nullable()
		table.String("tls_version").Nullable()
		table.String("tls_issuer").Nullable()
		table.String("content_type").Nullable()
		table.String("content_encoding").Nullable()
		table.String("cache_status").Nullable()
		table.String("final_url").Length(2000).Nullable()
		table.String("title").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "status_pages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.String("token").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "status_page_links", func(table *schema.Blueprint) {
		table.ForeignID("status_page_id").Constrained().CascadeOnDelete()
		table.ForeignID("link_id").Constrained().CascadeOnDelete()
		table.Unique("status_page_id", "link_id")
	})
}
