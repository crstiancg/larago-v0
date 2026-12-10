package posts

import (
	"context"
	"net/url"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/support"
)

const (
	published = "published"
	draft     = "draft"

	datetimeLocal = "2006-01-02T15:04"
)

type Filters struct {
	Search string `json:"search"`
	Status string `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(published, draft)),
	)
}

type Option struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Row struct {
	models.Post
	Can support.Abilities `json:"can"`
}

type FeaturedProduct struct {
	ProductID int64   `json:"product_id"`
	Position  int64   `json:"position"`
	Note      *string `json:"note"`
}

func (f *FeaturedProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, model.Exists[models.Product]()),
		rule.Field(&f.Position, rule.Required, rule.Min(1)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

type PostForm struct {
	Title       string            `json:"title"`
	Slug        string            `json:"slug"`
	Body        string            `json:"body"`
	PublishedAt string            `json:"published_at"`
	Products    []FeaturedProduct `json:"products"`

	current *models.Post
}

func (f *PostForm) Rules() validation.Rules {
	slug := model.Unique[models.Post]()
	if f.current != nil {
		slug = slug.Ignore(f.current)
	}

	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255), slug),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.PublishedAt, rule.DateFormat(datetimeLocal)),
		rule.Field(&f.Products, rule.Max(50), rule.Func(distinctProducts)),
	)
}

func distinctProducts(_ context.Context, field validation.Field) error {
	rows, _ := field.Value.([]FeaturedProduct)

	seen := make(map[int64]bool, len(rows))
	for _, row := range rows {
		if seen[row.ProductID] {
			return field.Fail("A product can be featured only once.")
		}
		seen[row.ProductID] = true
	}

	return nil
}

func (f *PostForm) publishedAt() *time.Time {
	if f.PublishedAt == "" {
		return nil
	}

	at, err := time.ParseInLocation(datetimeLocal, f.PublishedAt, time.UTC)
	if err != nil {
		return nil
	}

	return &at
}

func (f *PostForm) post(author *models.User) models.Post {
	return models.Post{
		UserID:      author.ID,
		Title:       f.Title,
		Slug:        f.Slug,
		Body:        f.Body,
		PublishedAt: f.publishedAt(),
	}
}

func (f *PostForm) values() db.Values {
	return db.Values{
		"title":        f.Title,
		"slug":         f.Slug,
		"body":         f.Body,
		"published_at": f.publishedAt(),
	}
}

func (f *PostForm) syncProducts(ctx context.Context, post *models.Post) error {
	rows := make(map[int64]db.Values, len(f.Products))
	for _, product := range f.Products {
		note := product.Note
		if note != nil && *note == "" {
			note = nil
		}

		rows[product.ProductID] = db.Values{"position": product.Position, "note": note}
	}

	_, err := model.SyncWith(ctx, post, "products", rows)

	return err
}

func byPosition(q *model.Builder[models.PostProduct]) *model.Builder[models.PostProduct] {
	return q.OrderBy("post_product.position")
}

func formOptions(r *web.Request) (inertia.Props, error) {
	products, err := db.Table("products").Select("id", "name").OrderBy("name").Get[Option](r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"products": products}, nil
}

func abilities(r *web.Request, post *models.Post) (support.Abilities, error) {
	update, err := auth.Can(r, policies.UpdatePost(post))
	if err != nil {
		return support.Abilities{}, err
	}

	destroy, err := auth.Can(r, policies.DeletePost(post))
	if err != nil {
		return support.Abilities{}, err
	}

	return support.Abilities{Update: update, Delete: destroy}, nil
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)

	posts, err := model.Query[models.Post]().
		With("author").
		WithCount("products").
		WithCount("open_tasks").
		When(filters.Status == published, func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereNotNull("published_at").WhereLe("published_at", now)
		}).
		When(filters.Status == draft, func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
				return q.WhereNull("published_at").OrWhereGt("published_at", now)
			})
		}).
		When(filters.Search != "", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereLike("title", support.Contains(filters.Search), false)
		}).
		Latest("id").
		Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	posts = posts.Appends(url.Values{"search": {filters.Search}, "status": {filters.Status}})

	var failure error
	rows := posts.Map(func(post models.Post) Row {
		can, err := abilities(r, &post)
		if err != nil {
			failure = err
		}

		return Row{Post: post, Can: can}
	})
	if failure != nil {
		return web.Fail(failure)
	}

	canCreate, err := auth.Can(r, policies.CreatePost())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{"posts": rows, "filters": filters, "can_create": canCreate})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreatePost()); err != nil {
		return web.Fail(err)
	}

	props, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Create", props)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreatePost()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	author := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		post := form.post(author)
		if err := model.Create(ctx, &post); err != nil {
			return err
		}

		return form.syncProducts(ctx, &post)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post created.")

	return web.RedirectRoute("posts.index")
}

func Show(r *web.Request) *web.Response {
	post, err := model.Query[models.Post]().
		With("author").
		WithQuery("products", byPosition).
		WithQuery("tasks", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.With("assignee").OrderBy("id")
		}).
		FromRoute(r, "post")
	if err != nil {
		return web.Fail(err)
	}

	can, err := abilities(r, &post)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post, "can": can})
}

func Edit(r *web.Request) *web.Response {
	post, err := model.Query[models.Post]().
		WithQuery("products", byPosition).
		FromRoute(r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	props, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	props["post"] = post

	return inertia.Render("Posts/Edit", props)
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	form := PostForm{current: &post}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &post, form.values()); err != nil {
			return err
		}

		return form.syncProducts(ctx, &post)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post updated.")

	return web.RedirectRoute("posts.show", "post", &post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeletePost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post deleted.")

	return web.RedirectRoute("posts.index")
}
