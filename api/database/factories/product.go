package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{
		Name:        fake.Words(3),
		Slug:        fake.Unique().Slug(),
		Description: new(fake.Sentence()),
		Price:       fake.Decimal(1, 999, 2),
		Stock:       int64(fake.Number(0, 100)),
		Status:      models.ProductDraft,
	}
})

func Active(_ *factory.Faker, product *models.Product) {
	product.Status = models.ProductActive
}

func Archived(_ *factory.Faker, product *models.Product) {
	product.Status = models.ProductArchived
}
