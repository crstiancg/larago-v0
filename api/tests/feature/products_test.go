package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func validProduct() url.Values {
	return url.Values{
		"name":        {"Mechanical Keyboard"},
		"slug":        {"mechanical-keyboard"},
		"description": {"Clicky."},
		"price":       {"89.90"},
		"stock":       {"12"},
		"status":      {"active"},
	}
}

func TestTheProductsIndexListsProducts(t *testing.T) {
	client := signedInAdmin(t)
	client.CreateMany(3, factories.Product)

	client.Get("/products").
		AssertOK().
		AssertInertia("Products/Index").
		AssertProp("products.total", 3)
}

func TestTheProductsIndexIsPaginated(t *testing.T) {
	client := signedInAdmin(t)
	client.CreateMany(12, factories.Product)

	client.Get("/products").
		AssertInertia("Products/Index").
		AssertProp("products.per_page", 10).
		AssertProp("products.total", 12).
		AssertProp("products.last_page", 2)
}

func TestTheProductsIndexFiltersByStatus(t *testing.T) {
	client := signedInAdmin(t)
	client.CreateMany(2, factories.Product.State(factories.Active))
	client.Create(factories.Product.State(factories.Archived))

	client.Get("/products?status=active").
		AssertInertia("Products/Index").
		AssertProp("products.total", 2).
		AssertProp("filters.status", "active")
}

func TestTheProductsIndexSearchesByName(t *testing.T) {
	client := signedInAdmin(t)
	client.Create(factories.Product, func(p *models.Product) { p.Name = "Mechanical Keyboard" })
	client.Create(factories.Product, func(p *models.Product) { p.Name = "Office Chair" })

	client.Get("/products?search=keyboard").
		AssertInertia("Products/Index").
		AssertProp("products.total", 1).
		AssertProp("products.data.0.name", "Mechanical Keyboard").
		AssertProp("filters.search", "keyboard")
}

func TestTheProductsSearchTreatsWildcardsLiterally(t *testing.T) {
	client := signedInAdmin(t)
	client.Create(factories.Product, func(p *models.Product) { p.Name = "Office Chair" })
	client.Create(factories.Product, func(p *models.Product) { p.Name = "100% Cotton" })
	client.Create(factories.Product, func(p *models.Product) { p.Name = "snake_case mug" })

	client.Get("/products?search=%25").
		AssertInertia("Products/Index").
		AssertProp("products.total", 1).
		AssertProp("products.data.0.name", "100% Cotton")

	client.Get("/products?search=_").
		AssertInertia("Products/Index").
		AssertProp("products.total", 1).
		AssertProp("products.data.0.name", "snake_case mug")
}

func TestTheCreateProductPageRenders(t *testing.T) {
	client := signedInAdmin(t)

	client.Get("/products/create").AssertOK().AssertInertia("Products/Create")
}

func TestAProductCanBeCreated(t *testing.T) {
	client := signedInAdmin(t)

	client.Post("/products", validProduct()).
		AssertRedirect("/products").
		AssertFlash("toast", "Product created.")

	client.AssertDatabaseHas("products", db.Values{
		"name":   "Mechanical Keyboard",
		"slug":   "mechanical-keyboard",
		"stock":  12,
		"status": "active",
	})
}

func TestAProductDefaultsToDraftWithNoStock(t *testing.T) {
	client := signedInAdmin(t)
	form := validProduct()
	form.Del("status")
	form.Del("stock")
	form.Del("description")

	client.Post("/products", form).AssertRedirect("/products")

	client.AssertDatabaseHas("products", db.Values{"slug": "mechanical-keyboard", "stock": 0, "status": "draft"})
}

func TestAProductStoredWithAnEmptyStatusIsADraft(t *testing.T) {
	client := signedInAdmin(t)
	form := validProduct()
	form.Set("status", "")

	client.Post("/products", form).AssertRedirect("/products")

	client.AssertDatabaseHas("products", db.Values{"slug": "mechanical-keyboard", "status": "draft"})
}

func TestAProductNeedsValidInput(t *testing.T) {
	cases := map[string]struct {
		field string
		value string
	}{
		"name is required":        {"name", ""},
		"slug is required":        {"slug", ""},
		"price is required":       {"price", ""},
		"price must be numeric":   {"price", "abc"},
		"price must be positive":  {"price", "0"},
		"price can't be negative": {"price", "-5"},
		"stock must be integer":   {"stock", "1.5"},
		"stock can't be negative": {"stock", "-1"},
		"status must be known":    {"status", "published"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			client := signedInAdmin(t)
			form := validProduct()
			form.Set(tc.field, tc.value)

			client.From("/products/create").
				Post("/products", form).
				AssertRedirectBackWithErrors(tc.field)

			client.AssertDatabaseEmpty("products")
		})
	}
}

func TestAProductSlugMustBeUnique(t *testing.T) {
	client := signedInAdmin(t)
	client.Create(factories.Product, func(p *models.Product) { p.Slug = "mechanical-keyboard" })

	client.From("/products/create").
		Post("/products", validProduct()).
		AssertRedirectBackWithErrors("slug")

	client.AssertDatabaseCount("products", 1)
}

func TestAProductCanBeShown(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product, func(p *models.Product) { p.Name = "Desk Lamp" })

	client.Get(fmt.Sprintf("/products/%d", product.ID)).
		AssertOK().
		AssertInertia("Products/Show").
		AssertProp("product.name", "Desk Lamp")
}

func TestAProductShowsThePostsThatFeatureIt(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product)
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Unrelated" })
	client.Create(factories.Post.AttachWith("products", featured(product)), func(p *models.Post) { p.Title = "Keyboard Roundup" })

	client.Get(fmt.Sprintf("/products/%d", product.ID)).
		AssertInertia("Products/Show").
		AssertProp("product.posts.0.title", "Keyboard Roundup")
}

func TestAMissingProductIsNotFound(t *testing.T) {
	client := signedInAdmin(t)

	client.Get("/products/999999").AssertNotFound()
}

func TestTheEditProductPageRenders(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product)

	client.Get(fmt.Sprintf("/products/%d/edit", product.ID)).
		AssertOK().
		AssertInertia("Products/Edit").
		AssertProp("product.id", product.ID)
}

func TestAProductCanBeUpdated(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product)

	client.Put(fmt.Sprintf("/products/%d", product.ID), validProduct()).
		AssertRedirect(fmt.Sprintf("/products/%d", product.ID))

	updated, err := model.Find[models.Product](client.Context(), product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Mechanical Keyboard" || updated.Price.String() != "89.90" || updated.Stock != 12 || updated.Status != models.ProductActive {
		t.Errorf("product was not updated: %+v", updated)
	}
}

func TestAProductCanKeepItsOwnSlugOnUpdate(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product, func(p *models.Product) { p.Slug = "mechanical-keyboard" })

	client.From(fmt.Sprintf("/products/%d/edit", product.ID)).
		Put(fmt.Sprintf("/products/%d", product.ID), validProduct()).
		AssertValid().
		AssertRedirect(fmt.Sprintf("/products/%d", product.ID))
}

func TestAProductCannotTakeAnotherProductsSlug(t *testing.T) {
	client := signedInAdmin(t)
	client.Create(factories.Product, func(p *models.Product) { p.Slug = "mechanical-keyboard" })
	product := client.Create(factories.Product)

	client.From(fmt.Sprintf("/products/%d/edit", product.ID)).
		Put(fmt.Sprintf("/products/%d", product.ID), validProduct()).
		AssertRedirectBackWithErrors("slug")
}

func TestAProductUpdateNeedsValidInput(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product)
	form := validProduct()
	form.Set("price", "0")

	client.From(fmt.Sprintf("/products/%d/edit", product.ID)).
		Put(fmt.Sprintf("/products/%d", product.ID), form).
		AssertRedirectBackWithErrors("price")
}

func TestAProductCanBeDeleted(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product)

	client.Delete(fmt.Sprintf("/products/%d", product.ID)).AssertRedirect("/products")

	client.AssertModelMissing(&product)
}
