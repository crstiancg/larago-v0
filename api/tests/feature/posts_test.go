package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func validPost() url.Values {
	return url.Values{
		"title": {"Keyboard Roundup"},
		"slug":  {"keyboard-roundup"},
		"body":  {"Our favourite keyboards."},
	}
}

func withProducts(form url.Values, rows ...[3]string) url.Values {
	for i, row := range rows {
		form.Set(fmt.Sprintf("products[%d][product_id]", i), row[0])
		form.Set(fmt.Sprintf("products[%d][position]", i), row[1])
		form.Set(fmt.Sprintf("products[%d][note]", i), row[2])
	}

	return form
}

func featured(products ...models.Product) map[int64]db.Values {
	rows := make(map[int64]db.Values, len(products))
	for i, product := range products {
		rows[product.ID] = db.Values{"position": i + 1}
	}

	return rows
}

func nextPosition(i int) db.Values {
	return db.Values{"position": i + 1}
}

func postURL(post models.Post, suffix string) string {
	return fmt.Sprintf("/posts/%d%s", post.ID, suffix)
}

func TestThePostsIndexListsPostsWithAuthorAndProductCount(t *testing.T) {
	client := signedInAdmin(t)
	author := client.Create(factories.User, func(u *models.User) { u.Name = "Ada Lovelace" })
	products := client.CreateMany(2, factories.Product)
	client.Create(factories.Post.For("author", author).AttachWith("products", featured(products...)))

	client.Get("/posts").
		AssertOK().
		AssertInertia("Posts/Index").
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.author.name", "Ada Lovelace").
		AssertProp("posts.data.0.products_count", 2)
}

func TestThePostsIndexIsPaginated(t *testing.T) {
	client := signedInAdmin(t)
	client.CreateMany(12, factories.Post)

	client.Get("/posts").
		AssertInertia("Posts/Index").
		AssertProp("posts.per_page", 10).
		AssertProp("posts.total", 12).
		AssertProp("posts.last_page", 2)
}

func TestThePostsIndexFiltersByPublishedStatus(t *testing.T) {
	client := signedInAdmin(t)
	client.CreateMany(2, factories.Post.State(factories.Published))
	client.Create(factories.Post)
	client.Create(factories.Post.State(factories.Scheduled))

	client.Get("/posts?status=published").
		AssertInertia("Posts/Index").
		AssertProp("posts.total", 2).
		AssertProp("filters.status", "published")
}

func TestThePostsIndexFiltersByDraftStatus(t *testing.T) {
	client := signedInAdmin(t)
	client.Create(factories.Post.State(factories.Published))
	client.Create(factories.Post)
	client.Create(factories.Post.State(factories.Scheduled))

	client.Get("/posts?status=draft").
		AssertInertia("Posts/Index").
		AssertProp("posts.total", 2)
}

func TestThePostsIndexIgnoresAnUnknownStatus(t *testing.T) {
	client := signedInAdmin(t)
	client.CreateMany(2, factories.Post)

	client.Get("/posts?status=archived").
		AssertOK().
		AssertProp("posts.total", 2).
		AssertProp("filters.status", "")
}

func TestThePostsIndexSearchesByTitle(t *testing.T) {
	client := signedInAdmin(t)
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Keyboard Roundup" })
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Chair Review" })

	client.Get("/posts?search=keyboard").
		AssertInertia("Posts/Index").
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.title", "Keyboard Roundup")
}

func TestThePostsSearchTreatsWildcardsLiterally(t *testing.T) {
	client := signedInAdmin(t)
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Keyboard Roundup" })
	client.Create(factories.Post, func(p *models.Post) { p.Title = "100% Wool" })
	client.Create(factories.Post, func(p *models.Post) { p.Title = "snake_case tips" })

	client.Get("/posts?search=%25").
		AssertInertia("Posts/Index").
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.title", "100% Wool")

	client.Get("/posts?search=_").
		AssertInertia("Posts/Index").
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.title", "snake_case tips")
}

func TestTheCreatePostPageReceivesProducts(t *testing.T) {
	client, _ := signedIn(t)
	product := client.Create(factories.Product)

	client.Get("/posts/create").
		AssertOK().
		AssertInertia("Posts/Create").
		AssertProp("products.0.id", product.ID).
		AssertPropMissing("users")
}

func TestAPostCanBeCreatedWithFeaturedProducts(t *testing.T) {
	client, user := signedIn(t)
	products := client.CreateMany(2, factories.Product)
	form := withProducts(validPost(),
		[3]string{fmt.Sprint(products[0].ID), "2", "Best overall"},
		[3]string{fmt.Sprint(products[1].ID), "1", ""},
	)
	form.Set("published_at", "2026-01-15T10:30")

	client.Post("/posts", form).
		AssertRedirect("/posts").
		AssertFlash("toast", "Post created.")

	client.AssertDatabaseHas("posts", db.Values{"user_id": user.ID, "title": "Keyboard Roundup", "slug": "keyboard-roundup"})
	client.AssertDatabaseCount("post_product", 2)

	post, err := model.Query[models.Post]().WhereEq("slug", "keyboard-roundup").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if post.PublishedAt == nil || !post.PublishedAt.Equal(time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)) {
		t.Errorf("unexpected published_at: %v", post.PublishedAt)
	}

	client.AssertDatabaseHas("post_product", db.Values{"post_id": post.ID, "product_id": products[0].ID, "position": 2, "note": "Best overall"})
	client.AssertDatabaseHas("post_product", db.Values{"post_id": post.ID, "product_id": products[1].ID, "position": 1, "note": nil})
}

func TestAPostCanBeCreatedWithoutProductsOrPublishDate(t *testing.T) {
	client, _ := signedIn(t)

	client.Post("/posts", validPost()).AssertRedirect("/posts")

	client.AssertDatabaseHas("posts", db.Values{"slug": "keyboard-roundup", "published_at": nil})
	client.AssertDatabaseEmpty("post_product")
}

func TestAPostNeedsValidInput(t *testing.T) {
	cases := map[string]struct {
		field string
		value string
	}{
		"author is required":          {"user_id", ""},
		"author must exist":           {"user_id", "999999"},
		"title is required":           {"title", ""},
		"slug is required":            {"slug", ""},
		"body is required":            {"body", ""},
		"published_at must be a date": {"published_at", "tomorrow"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := signedIn(t)
			form := validPost()
			form.Set(tc.field, tc.value)

			client.From("/posts/create").
				Post("/posts", form).
				AssertRedirectBackWithErrors(tc.field)

			client.AssertDatabaseEmpty("posts")
		})
	}
}

func TestAPostsFeaturedProductsNeedValidInput(t *testing.T) {
	cases := map[string]struct {
		row   [3]string
		field string
	}{
		"product is required":    {[3]string{"", "1", ""}, "products.0.product_id"},
		"product must exist":     {[3]string{"999999", "1", ""}, "products.0.product_id"},
		"position is required":   {[3]string{"%d", "", ""}, "products.0.position"},
		"position must be 1+":    {[3]string{"%d", "0", ""}, "products.0.position"},
		"position must be whole": {[3]string{"%d", "1.5", ""}, "products.0.position"},
		"note is limited":        {[3]string{"%d", "1", strings.Repeat("n", 256)}, "products.0.note"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := signedIn(t)
			product := client.Create(factories.Product)
			row := tc.row
			if row[0] == "%d" {
				row[0] = fmt.Sprint(product.ID)
			}

			client.From("/posts/create").
				Post("/posts", withProducts(validPost(), row)).
				AssertRedirectBackWithErrors(tc.field)

			client.AssertDatabaseEmpty("posts")
			client.AssertDatabaseEmpty("post_product")
		})
	}
}

func TestAPostCannotFeatureTheSameProductTwice(t *testing.T) {
	client, _ := signedIn(t)
	product := client.Create(factories.Product)
	id := fmt.Sprint(product.ID)

	client.From("/posts/create").
		Post("/posts", withProducts(validPost(), [3]string{id, "1", ""}, [3]string{id, "2", ""})).
		AssertRedirectBackWithErrors("products")

	client.AssertDatabaseEmpty("posts")
}

func TestAPostSlugMustBeUnique(t *testing.T) {
	client, _ := signedIn(t)
	client.Create(factories.Post, func(p *models.Post) { p.Slug = "keyboard-roundup" })

	client.From("/posts/create").
		Post("/posts", validPost()).
		AssertRedirectBackWithErrors("slug")

	client.AssertDatabaseCount("posts", 1)
}

func TestAPostCanBeShownWithItsProductsInPositionOrder(t *testing.T) {
	client := signedInAdmin(t)
	author := client.Create(factories.User, func(u *models.User) { u.Name = "Ada Lovelace" })
	products := client.CreateMany(2, factories.Product)
	post := client.Create(factories.Post.For("author", author).AttachWith("products", map[int64]db.Values{
		products[0].ID: {"position": 2, "note": "Second"},
		products[1].ID: {"position": 1, "note": "First"},
	}))

	client.Get(postURL(post, "")).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.author.name", "Ada Lovelace").
		AssertProp("post.products.0.id", products[1].ID).
		AssertProp("post.products.0.join.position", 1).
		AssertProp("post.products.0.join.note", "First").
		AssertProp("post.products.1.id", products[0].ID)
}

func TestAMissingPostIsNotFound(t *testing.T) {
	client := signedInAdmin(t)

	client.Get("/posts/999999").AssertNotFound()
}

func TestTheEditPostPageRendersWithFormData(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product)
	post := client.Create(factories.Post.AttachWith("products", featured(product)))

	client.Get(postURL(post, "/edit")).
		AssertOK().
		AssertInertia("Posts/Edit").
		AssertProp("post.id", post.ID).
		AssertProp("post.products.0.id", product.ID).
		AssertProp("users.0.id", post.UserID)
}

func TestAPostCanBeUpdatedAndItsProductsSynced(t *testing.T) {
	client := signedInAdmin(t)
	user := client.Create(factories.User)
	kept, removed, added := client.Create(factories.Product), client.Create(factories.Product), client.Create(factories.Product)
	post := client.Create(factories.Post.For("author", user).AttachWith("products", map[int64]db.Values{
		kept.ID:    {"position": 1, "note": "Old note"},
		removed.ID: {"position": 2},
	}))

	form := withProducts(validPost(),
		[3]string{fmt.Sprint(kept.ID), "3", "New note"},
		[3]string{fmt.Sprint(added.ID), "1", ""},
	)

	client.Put(postURL(post, ""), form).
		AssertRedirect(postURL(post, "")).
		AssertFlash("toast", "Post updated.")

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Keyboard Roundup"})
	client.AssertDatabaseCount("post_product", 2)
	client.AssertDatabaseHas("post_product", db.Values{"post_id": post.ID, "product_id": kept.ID, "position": 3, "note": "New note"})
	client.AssertDatabaseHas("post_product", db.Values{"post_id": post.ID, "product_id": added.ID, "position": 1})
	client.AssertDatabaseMissing("post_product", db.Values{"post_id": post.ID, "product_id": removed.ID})
}

func TestAPostUpdateWithNoProductsDetachesThemAll(t *testing.T) {
	client := signedInAdmin(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("author", user).HasWith("products", 2, factories.Product, nextPosition))

	client.Put(postURL(post, ""), validPost()).AssertRedirect(postURL(post, ""))

	client.AssertDatabaseEmpty("post_product")
	client.AssertDatabaseCount("products", 2)
}

func TestAPostCanKeepItsOwnSlugOnUpdate(t *testing.T) {
	client := signedInAdmin(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("author", user), func(p *models.Post) { p.Slug = "keyboard-roundup" })

	client.From(postURL(post, "/edit")).
		Put(postURL(post, ""), validPost()).
		AssertValid().
		AssertRedirect(postURL(post, ""))
}

func TestAPostCannotTakeAnotherPostsSlug(t *testing.T) {
	client := signedInAdmin(t)
	user := client.Create(factories.User)
	client.Create(factories.Post, func(p *models.Post) { p.Slug = "keyboard-roundup" })
	post := client.Create(factories.Post.For("author", user))

	client.From(postURL(post, "/edit")).
		Put(postURL(post, ""), validPost()).
		AssertRedirectBackWithErrors("slug")
}

func TestAnInvalidPostUpdateLeavesTheProductsUntouched(t *testing.T) {
	client := signedInAdmin(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("author", user).HasWith("products", 2, factories.Product, nextPosition))
	form := validPost()
	form.Set("title", "")

	client.From(postURL(post, "/edit")).
		Put(postURL(post, ""), form).
		AssertRedirectBackWithErrors("title")

	client.AssertDatabaseCount("post_product", 2)
}

func TestAPostCanBeDeletedAndItsJoinRowsGoWithIt(t *testing.T) {
	client := signedInAdmin(t)
	post := client.Create(factories.Post.HasWith("products", 2, factories.Product, nextPosition))

	client.Delete(postURL(post, "")).
		AssertRedirect("/posts").
		AssertFlash("toast", "Post deleted.")

	client.AssertModelMissing(&post)
	client.AssertDatabaseEmpty("post_product")
	client.AssertDatabaseCount("products", 2)
}

func TestDeletingAUserDeletesTheirPosts(t *testing.T) {
	client := signedInAdmin(t)
	user := client.Create(factories.User)
	client.CreateMany(2, factories.Post.For("author", user))

	if err := model.Delete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseEmpty("posts")
}
