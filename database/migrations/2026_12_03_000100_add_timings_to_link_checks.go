package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTimingsToLinkChecks(ctx context.Context) error {
	return schema.Alter(ctx, "link_checks", func(table *schema.Blueprint) {
		table.BigInteger("dns_ms").Nullable()
		table.BigInteger("connect_ms").Nullable()
		table.BigInteger("tls_ms").Nullable()
		table.BigInteger("ttfb_ms").Nullable()
		table.BigInteger("size_bytes").Nullable()
		table.Integer("redirects").Default(0)
		table.String("protocol").Nullable()
		table.String("server").Nullable()
		table.Timestamp("tls_expires_at").Nullable()
	})
}
