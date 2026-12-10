package products

import (
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/support"
)

type Filters struct {
	Search string               `json:"search"`
	Status models.ProductStatus `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.ProductDraft, models.ProductActive, models.ProductArchived)),
	)
}

type ProductForm struct {
	Name        string               `json:"name"`
	Slug        string               `json:"slug"`
	Description *string              `json:"description"`
	Price       numeric.Decimal      `json:"price"`
	Stock       int64                `json:"stock"`
	Status      models.ProductStatus `json:"status"`

	current *models.Product
}

func (f *ProductForm) Rules() validation.Rules {
	slug := model.Unique[models.Product]()
	if f.current != nil {
		slug = slug.Ignore(f.current)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255), slug),
		rule.Field(&f.Price, rule.Required, rule.DecimalBetween(0, 2), rule.Min(0.01)),
		rule.Field(&f.Stock, rule.Min(0)),
		rule.Field(&f.Status, rule.In(models.ProductDraft, models.ProductActive, models.ProductArchived)),
	)
}

func (f *ProductForm) status() models.ProductStatus {
	if f.Status == "" {
		return models.ProductDraft
	}

	return f.Status
}

func (f *ProductForm) product() models.Product {
	return models.Product{
		Name:        f.Name,
		Slug:        f.Slug,
		Description: f.Description,
		Price:       f.Price,
		Stock:       f.Stock,
		Status:      f.status(),
	}
}

func (f *ProductForm) values() db.Values {
	return db.Values{
		"name":        f.Name,
		"slug":        f.Slug,
		"description": f.Description,
		"price":       f.Price,
		"stock":       f.Stock,
		"status":      f.status(),
	}
}

type Row struct {
	models.Product
	Can support.Abilities `json:"can"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	products, err := model.Query[models.Product]().
		WithCount("open_tasks").
		When(filters.Status != "", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereEq("status", filters.Status)
		}).
		When(filters.Search != "", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereLike("name", support.Contains(filters.Search), false)
		}).
		Latest("id").
		Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	products = products.Appends(url.Values{"search": {filters.Search}, "status": {string(filters.Status)}})

	manage, err := auth.Can(r, policies.ManageProducts())
	if err != nil {
		return web.Fail(err)
	}

	rows := products.Map(func(product models.Product) Row {
		return Row{Product: product, Can: support.Abilities{Update: manage, Delete: manage}}
	})

	return inertia.Render("Products/Index", inertia.Props{"products": rows, "filters": filters, "can_create": manage})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Create")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}

	product := form.product()
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Product created.")

	return web.RedirectRoute("products.index")
}

func Show(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().
		WithQuery("posts", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.OrderBy("title")
		}).
		WithQuery("tasks", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.With("assignee").OrderBy("id")
		}).
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	manage, err := auth.Can(r, policies.ManageProducts())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Show", inertia.Props{
		"product": product,
		"can":     support.Abilities{Update: manage, Delete: manage},
	})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Edit", inertia.Props{"product": product})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form := ProductForm{current: &product}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &product, form.values()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Product updated.")

	return web.RedirectRoute("products.show", "product", &product)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Product deleted.")

	return web.RedirectRoute("products.index")
}
