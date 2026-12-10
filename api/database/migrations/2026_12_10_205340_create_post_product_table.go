package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostProductTable(ctx context.Context) error {
	return schema.Create(ctx, "post_product", func(table *schema.Blueprint) {
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("position").Unsigned()
		table.String("note").Nullable()

		table.Unique("post_id", "product_id")
	})
}
