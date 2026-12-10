package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Decimal("price", 10, 2)
		table.Integer("stock").Default(0)
		table.String("status").Default("draft")
		table.Timestamps()

		table.Index("status")
	})
}
