package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNonAdminsCanBrowseProducts(t *testing.T) {
	client, _ := signedIn(t)
	product := client.Create(factories.Product)

	client.Get("/products").AssertOK().AssertInertia("Products/Index")
	client.Get(fmt.Sprintf("/products/%d", product.ID)).AssertOK().AssertInertia("Products/Show")
}

func TestNonAdminsCannotManageProducts(t *testing.T) {
	client, _ := signedIn(t)
	product := client.Create(factories.Product)
	path := fmt.Sprintf("/products/%d", product.ID)

	client.Get("/products/create").AssertForbidden()
	client.Post("/products", validProduct()).AssertForbidden()
	client.Get(path + "/edit").AssertForbidden()
	client.Put(path, validProduct()).AssertForbidden()
	client.Delete(path).AssertForbidden()

	client.AssertDatabaseCount("products", 1)
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "name": product.Name})
}

func TestAdminsCanManageProducts(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product)
	path := fmt.Sprintf("/products/%d", product.ID)

	client.Get("/products/create").AssertOK()
	created := validProduct()
	created.Set("slug", "a-new-product")
	client.Post("/products", created).AssertRedirect("/products")
	client.Get(path + "/edit").AssertOK()
	client.Put(path, validProduct()).AssertRedirect(path)
	client.Delete(path).AssertRedirect("/products")
}

func TestProductAbilitiesAreSharedWithThePages(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	product := client.Create(factories.Product)
	path := fmt.Sprintf("/products/%d", product.ID)

	client.ActingAs(&member).Get("/products").
		AssertProp("can_create", false).
		AssertProp("products.data.0.can.update", false).
		AssertProp("products.data.0.can.delete", false)
	client.ActingAs(&member).Get(path).
		AssertProp("can.update", false).
		AssertProp("can.delete", false)

	client.ActingAs(&admin).Get("/products").
		AssertProp("can_create", true).
		AssertProp("products.data.0.can.update", true).
		AssertProp("products.data.0.can.delete", true)
	client.ActingAs(&admin).Get(path).
		AssertProp("can.update", true).
		AssertProp("can.delete", true)
}

func TestAnyUserCanStartAPostAndTheirAuthorIsThem(t *testing.T) {
	client, user := signedIn(t)

	client.Get("/posts/create").AssertOK().AssertInertia("Posts/Create").AssertPropMissing("users")

	client.Post("/posts", validPost()).AssertRedirect("/posts")

	client.AssertDatabaseHas("posts", db.Values{"slug": "keyboard-roundup", "user_id": user.ID})
}

func TestAPostAuthorIsAlwaysTheLoggedInUser(t *testing.T) {
	client, user := signedIn(t)
	other := client.Create(factories.User)
	form := validPost()
	form.Set("user_id", fmt.Sprint(other.ID))

	client.Post("/posts", form).AssertRedirect("/posts")

	client.AssertDatabaseHas("posts", db.Values{"slug": "keyboard-roundup", "user_id": user.ID})
}

func TestUpdatingAPostNeverChangesItsAuthor(t *testing.T) {
	client, user := signedIn(t)
	other := client.Create(factories.User)
	post := client.Create(factories.Post.For("author", user))
	form := validPost()
	form.Set("user_id", fmt.Sprint(other.ID))

	client.Put(postURL(post, ""), form).AssertRedirect(postURL(post, ""))

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Keyboard Roundup", "user_id": user.ID})
}

func TestAnAdminEditingAPostKeepsItsAuthor(t *testing.T) {
	client := signedInAdmin(t)
	post := client.Create(factories.Post)

	client.Put(postURL(post, ""), validPost()).AssertRedirect(postURL(post, ""))

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "user_id": post.UserID})
}

func TestOnlyTheAuthorOrAnAdminMayChangeAPost(t *testing.T) {
	cases := map[string]struct {
		role    func(author, other, admin *models.User) *models.User
		allowed bool
	}{
		"the author": {func(author, _, _ *models.User) *models.User { return author }, true},
		"another":    {func(_, other, _ *models.User) *models.User { return other }, false},
		"an admin":   {func(_, _, admin *models.User) *models.User { return admin }, true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			author := client.Create(factories.User)
			other := client.Create(factories.User)
			admin := client.Create(factories.User.State(factories.Admin))
			post := client.Create(factories.Post.For("author", author))
			acting := client.ActingAs(tc.role(&author, &other, &admin))

			edit := acting.Get(postURL(post, "/edit"))
			update := acting.Put(postURL(post, ""), validPost())
			destroy := acting.Delete(postURL(post, ""))

			if tc.allowed {
				edit.AssertOK()
				update.AssertRedirect(postURL(post, ""))
				destroy.AssertRedirect("/posts")
				client.AssertModelMissing(&post)

				return
			}

			edit.AssertForbidden()
			update.AssertForbidden()
			destroy.AssertForbidden()
			client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})
		})
	}
}

func TestAnyUserCanViewAnyPost(t *testing.T) {
	client, _ := signedIn(t)
	post := client.Create(factories.Post)

	client.Get("/posts").AssertOK().AssertInertia("Posts/Index")
	client.Get(postURL(post, "")).AssertOK().AssertInertia("Posts/Show")
}

func TestPostAbilitiesAreSharedWithThePages(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	other := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	post := client.Create(factories.Post.For("author", author))

	cases := map[string]struct {
		user *models.User
		can  bool
	}{
		"author": {&author, true},
		"other":  {&other, false},
		"admin":  {&admin, true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			acting := client.ActingAs(tc.user)

			acting.Get("/posts").
				AssertProp("can_create", true).
				AssertProp("posts.data.0.can.update", tc.can).
				AssertProp("posts.data.0.can.delete", tc.can)
			acting.Get(postURL(post, "")).
				AssertProp("can.update", tc.can).
				AssertProp("can.delete", tc.can)
		})
	}
}

func TestAnyUserCanManageTasks(t *testing.T) {
	client, _ := signedIn(t)
	post := client.Create(factories.Post)
	task := client.Create(factories.Task)

	client.Get("/tasks/create").AssertOK()
	client.Post("/tasks", validTask("post", post.ID)).AssertRedirect("/tasks")
	client.Get(taskURL(task, "/edit")).AssertOK()
	client.Put(taskURL(task, ""), validTask("post", post.ID)).AssertRedirect(taskURL(task, ""))
	client.Delete(taskURL(task, "")).AssertRedirect("/tasks")
}

func TestTheTasksIndexCanShowOnlyMyTasks(t *testing.T) {
	client, me := signedIn(t)
	someone := client.Create(factories.User)
	mine := client.CreateMany(2, factories.Task.For("assignee", me))
	client.Create(factories.Task.For("assignee", someone))
	client.Create(factories.Task)

	client.Get("/tasks").AssertProp("tasks.total", 4).AssertProp("filters.mine", false)

	client.Get("/tasks?mine=1").
		AssertInertia("Tasks/Index").
		AssertProp("tasks.total", 2).
		AssertProp("filters.mine", true).
		AssertProp("tasks.data.0.user_id", me.ID).
		AssertProp("tasks.data.1.id", mine[0].ID)
}

func TestMyTasksCombinesWithTheOtherFilters(t *testing.T) {
	client, me := signedIn(t)
	client.Create(factories.Task.For("assignee", me).State(factories.Done))
	client.Create(factories.Task.For("assignee", me))
	client.Create(factories.Task.State(factories.Done))

	client.Get("/tasks?mine=1&status=done").AssertProp("tasks.total", 1)
}
