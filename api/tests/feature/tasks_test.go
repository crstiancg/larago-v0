package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func validTask(taskableType string, taskableID int64) url.Values {
	return url.Values{
		"title":         {"Review copy"},
		"taskable_type": {taskableType},
		"taskable_id":   {fmt.Sprint(taskableID)},
	}
}

func taskURL(task models.Task, suffix string) string {
	return fmt.Sprintf("/tasks/%d%s", task.ID, suffix)
}

func soleTask(t *testing.T, client *laraveltest.Client) models.Task {
	t.Helper()

	task, err := model.Query[models.Task]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return task
}

func TestTheTasksIndexListsTasksWithAssigneeAndTaskable(t *testing.T) {
	client, _ := signedIn(t)
	assignee := client.Create(factories.User, func(u *models.User) { u.Name = "Ada Lovelace" })
	product := client.Create(factories.Product, func(p *models.Product) { p.Name = "Mechanical Keyboard" })
	post := client.Create(factories.Post, func(p *models.Post) { p.Title = "Keyboard Roundup" })
	client.Create(factories.Task.For("taskable", product).For("assignee", assignee))
	client.Create(factories.Task.For("taskable", post))

	client.Get("/tasks").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertProp("tasks.total", 2).
		AssertProp("tasks.data.1.assignee.name", "Ada Lovelace").
		AssertProp("tasks.data.1.taskable_type", "product").
		AssertProp("tasks.data.1.taskable.name", "Mechanical Keyboard").
		AssertProp("tasks.data.0.taskable_type", "post").
		AssertProp("tasks.data.0.taskable.title", "Keyboard Roundup")
}

func TestTheTasksIndexIsPaginated(t *testing.T) {
	client, _ := signedIn(t)
	client.CreateMany(12, factories.Task)

	client.Get("/tasks").
		AssertInertia("Tasks/Index").
		AssertProp("tasks.per_page", 10).
		AssertProp("tasks.total", 12).
		AssertProp("tasks.last_page", 2)
}

func TestTheTasksIndexFiltersByStatusPriorityAndType(t *testing.T) {
	client, _ := signedIn(t)
	product := client.Create(factories.Product)
	client.Create(factories.Task.State(factories.Done))
	client.Create(factories.Task.State(factories.HighPriority))
	client.Create(factories.Task.For("taskable", product).State(factories.InProgress))

	client.Get("/tasks?status=done").AssertProp("tasks.total", 1).AssertProp("filters.status", "done")
	client.Get("/tasks?priority=high").AssertProp("tasks.total", 1).AssertProp("filters.priority", "high")
	client.Get("/tasks?type=product").AssertProp("tasks.total", 1).AssertProp("filters.type", "product")
	client.Get("/tasks?type=post").AssertProp("tasks.total", 2)
	client.Get("/tasks?status=in_progress&type=product").AssertProp("tasks.total", 1)
	client.Get("/tasks?status=done&type=product").AssertProp("tasks.total", 0)
}

func TestTheTasksIndexIgnoresUnknownFilterValues(t *testing.T) {
	client, _ := signedIn(t)
	client.CreateMany(2, factories.Task)

	client.Get("/tasks?status=bogus&priority=bogus&type=bogus").
		AssertOK().
		AssertProp("tasks.total", 2).
		AssertProp("filters.status", "").
		AssertProp("filters.priority", "").
		AssertProp("filters.type", "")
}

func TestTheTasksIndexSearchesByTitleTreatingWildcardsLiterally(t *testing.T) {
	client, _ := signedIn(t)
	client.Create(factories.Task, func(task *models.Task) { task.Title = "Review copy" })
	client.Create(factories.Task, func(task *models.Task) { task.Title = "100% done" })
	client.Create(factories.Task, func(task *models.Task) { task.Title = "snake_case" })

	client.Get("/tasks?search=REVIEW").AssertProp("tasks.total", 1).AssertProp("tasks.data.0.title", "Review copy")
	client.Get("/tasks?search=%25").AssertProp("tasks.total", 1).AssertProp("tasks.data.0.title", "100% done")
	client.Get("/tasks?search=_").AssertProp("tasks.total", 1).AssertProp("tasks.data.0.title", "snake_case")
}

func TestTheCreateTaskPageReceivesOptionsAndPrefill(t *testing.T) {
	client, _ := signedIn(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "0 First Alphabetically" })
	post := client.Create(factories.Post.For("author", user))
	product := client.Create(factories.Product)

	client.Get(fmt.Sprintf("/tasks/create?taskable_type=product&taskable_id=%d", product.ID)).
		AssertOK().
		AssertInertia("Tasks/Create").
		AssertProp("users.0.id", user.ID).
		AssertProp("posts.0.id", post.ID).
		AssertProp("posts.0.title", post.Title).
		AssertProp("products.0.id", product.ID).
		AssertProp("products.0.name", product.Name).
		AssertProp("prefill.taskable_type", "product").
		AssertProp("prefill.taskable_id", product.ID)
}

func TestATaskCanBeCreatedOnAPostAndAProduct(t *testing.T) {
	client, _ := signedIn(t)
	post := client.Create(factories.Post)
	product := client.Create(factories.Product)
	assignee := client.Create(factories.User)

	form := validTask("post", post.ID)
	form.Set("user_id", fmt.Sprint(assignee.ID))
	form.Set("description", "Check the intro")
	form.Set("priority", "high")
	form.Set("due_date", "2026-02-01")

	client.Post("/tasks", form).
		AssertRedirect("/tasks").
		AssertFlash("toast", "Task created.")
	client.Post("/tasks", validTask("product", product.ID)).AssertRedirect("/tasks")

	client.AssertDatabaseHas("tasks", db.Values{
		"taskable_type": "post", "taskable_id": post.ID, "user_id": assignee.ID,
		"title": "Review copy", "description": "Check the intro", "priority": "high", "status": "pending",
	})
	client.AssertDatabaseHas("tasks", db.Values{
		"taskable_type": "product", "taskable_id": product.ID, "user_id": nil,
		"priority": "medium", "status": "pending", "due_date": nil, "completed_at": nil,
	})
}

func TestATaskCreatedAsDoneGetsACompletionTime(t *testing.T) {
	client, _ := signedIn(t)
	post := client.Create(factories.Post)
	form := validTask("post", post.ID)
	form.Set("status", "done")

	client.Post("/tasks", form).AssertRedirect("/tasks")

	if soleTask(t, client).CompletedAt == nil {
		t.Error("expected completed_at to be set")
	}
}

func TestATaskNeedsValidInput(t *testing.T) {
	cases := map[string]struct {
		field string
		value string
	}{
		"title is required":            {"title", ""},
		"title is limited":             {"title", strings.Repeat("t", 256)},
		"status must be known":         {"status", "blocked"},
		"priority must be known":       {"priority", "urgent"},
		"due date must be a date":      {"due_date", "tomorrow"},
		"assignee must exist":          {"user_id", "999999"},
		"type is required":             {"taskable_type", ""},
		"type must be post or product": {"taskable_type", "user"},
		"id is required":               {"taskable_id", ""},
		"post must exist":              {"taskable_id", "999999"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := signedIn(t)
			post := client.Create(factories.Post)
			form := validTask("post", post.ID)
			form.Set(tc.field, tc.value)

			client.From("/tasks/create").
				Post("/tasks", form).
				AssertRedirectBackWithErrors(tc.field)

			client.AssertDatabaseEmpty("tasks")
		})
	}
}

func TestATaskMustPointAtAnExistingRowOfItsOwnType(t *testing.T) {
	client, _ := signedIn(t)
	post := client.Create(factories.Post)

	client.From("/tasks/create").
		Post("/tasks", validTask("product", 999999)).
		AssertRedirectBackWithErrors("taskable_id")

	client.From("/tasks/create").
		Post("/tasks", validTask("product", post.ID)).
		AssertRedirectBackWithErrors("taskable_id")

	client.AssertDatabaseEmpty("tasks")
}

func TestATaskCanBeShownWithItsTaskableAndAssignee(t *testing.T) {
	client, _ := signedIn(t)
	assignee := client.Create(factories.User, func(u *models.User) { u.Name = "Ada Lovelace" })
	product := client.Create(factories.Product, func(p *models.Product) { p.Name = "Mechanical Keyboard" })
	task := client.Create(factories.Task.For("taskable", product).For("assignee", assignee))

	client.Get(taskURL(task, "")).
		AssertOK().
		AssertInertia("Tasks/Show").
		AssertProp("task.title", task.Title).
		AssertProp("task.assignee.name", "Ada Lovelace").
		AssertProp("task.taskable_type", "product").
		AssertProp("task.taskable.name", "Mechanical Keyboard")
}

func TestAMissingTaskIsNotFound(t *testing.T) {
	client, _ := signedIn(t)

	client.Get("/tasks/999999").AssertNotFound()
}

func TestTheEditTaskPageRendersWithFormData(t *testing.T) {
	client, _ := signedIn(t)
	task := client.Create(factories.Task)

	client.Get(taskURL(task, "/edit")).
		AssertOK().
		AssertInertia("Tasks/Edit").
		AssertProp("task.id", task.ID).
		AssertProp("posts.0.id", task.TaskableID)
}

func TestATaskCanBeUpdatedAndMovedToAnotherTaskable(t *testing.T) {
	client, _ := signedIn(t)
	assignee := client.Create(factories.User)
	product := client.Create(factories.Product)
	task := client.Create(factories.Task)

	form := validTask("product", product.ID)
	form.Set("user_id", fmt.Sprint(assignee.ID))
	form.Set("priority", "low")

	client.Put(taskURL(task, ""), form).
		AssertRedirect(taskURL(task, "")).
		AssertFlash("toast", "Task updated.")

	client.AssertDatabaseHas("tasks", db.Values{
		"id": task.ID, "title": "Review copy", "taskable_type": "product",
		"taskable_id": product.ID, "user_id": assignee.ID, "priority": "low",
	})
}

func TestAnInvalidTaskUpdateChangesNothing(t *testing.T) {
	client, _ := signedIn(t)
	task := client.Create(factories.Task)
	form := validTask("post", task.TaskableID)
	form.Set("title", "")

	client.From(taskURL(task, "/edit")).
		Put(taskURL(task, ""), form).
		AssertRedirectBackWithErrors("title")

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "title": task.Title})
}

func TestMarkingATaskDoneSetsCompletedAtAndLeavingDoneClearsIt(t *testing.T) {
	client, _ := signedIn(t)
	task := client.Create(factories.Task)
	form := validTask(task.TaskableType, task.TaskableID)

	form.Set("status", "done")
	client.Put(taskURL(task, ""), form).AssertRedirect(taskURL(task, ""))

	done := soleTask(t, client)
	if done.Status != models.TaskDone || done.CompletedAt == nil {
		t.Fatalf("expected a done task with completed_at, got %q %v", done.Status, done.CompletedAt)
	}

	form.Set("status", "done")
	form.Set("title", "Renamed while done")
	client.Put(taskURL(task, ""), form).AssertRedirect(taskURL(task, ""))

	if again := soleTask(t, client); again.CompletedAt == nil || !again.CompletedAt.Equal(*done.CompletedAt) {
		t.Errorf("completed_at changed while staying done: %v -> %v", done.CompletedAt, again.CompletedAt)
	}

	form.Set("status", "in_progress")
	client.Put(taskURL(task, ""), form).AssertRedirect(taskURL(task, ""))

	if reopened := soleTask(t, client); reopened.Status != models.TaskInProgress || reopened.CompletedAt != nil {
		t.Errorf("expected completed_at to be cleared, got %q %v", reopened.Status, reopened.CompletedAt)
	}
}

func TestATaskCanBeDeleted(t *testing.T) {
	client, _ := signedIn(t)
	task := client.Create(factories.Task)

	client.Delete(taskURL(task, "")).
		AssertRedirect("/tasks").
		AssertFlash("toast", "Task deleted.")

	client.AssertModelMissing(&task)
	client.AssertDatabaseCount("posts", 1)
}

func TestDeletingAPostDeletesOnlyItsTasks(t *testing.T) {
	client := signedInAdmin(t)
	post := client.Create(factories.Post)
	product := client.Create(factories.Product, func(p *models.Product) { p.ID = post.ID })
	client.CreateMany(2, factories.Task.For("taskable", post))
	client.Create(factories.Task.For("taskable", product))
	other := client.Create(factories.Task)

	client.Delete(postURL(post, "")).AssertRedirect("/posts")

	client.AssertDatabaseCount("tasks", 2)
	client.AssertDatabaseHas("tasks", db.Values{"id": other.ID})
	client.AssertDatabaseHas("tasks", db.Values{"taskable_type": "product", "taskable_id": product.ID})
}

func TestDeletingAProductDeletesOnlyItsTasks(t *testing.T) {
	client := signedInAdmin(t)
	product := client.Create(factories.Product)
	client.CreateMany(2, factories.Task.For("taskable", product))
	other := client.Create(factories.Task)

	client.Delete(fmt.Sprintf("/products/%d", product.ID)).AssertRedirect("/products")

	client.AssertDatabaseCount("tasks", 1)
	client.AssertDatabaseHas("tasks", db.Values{"id": other.ID})
}

func TestDeletingAnAssigneeUnassignsTheirTasks(t *testing.T) {
	client, _ := signedIn(t)
	user := client.Create(factories.User)
	client.CreateMany(2, factories.Task.For("assignee", user))

	if err := model.Delete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("tasks", 2)
	client.AssertDatabaseMissing("tasks", db.Values{"user_id": user.ID})
}

func TestTheProductAndPostPagesListTheirTasks(t *testing.T) {
	client, _ := signedIn(t)
	product := client.Create(factories.Product)
	post := client.Create(factories.Post)
	client.CreateMany(2, factories.Task.For("taskable", product))
	client.Create(factories.Task.For("taskable", post))
	client.Create(factories.Task)

	client.Get(fmt.Sprintf("/products/%d", product.ID)).
		AssertInertia("Products/Show").
		AssertProp("product.tasks.0.taskable_id", product.ID).
		AssertProp("product.tasks.1.taskable_type", "product")

	client.Get(postURL(post, "")).
		AssertInertia("Posts/Show").
		AssertProp("post.tasks.0.taskable_id", post.ID).
		AssertProp("post.tasks.0.taskable_type", "post")
}

func TestTheProductAndPostIndexesCountOnlyOpenTasks(t *testing.T) {
	client, _ := signedIn(t)
	product := client.Create(factories.Product)
	post := client.Create(factories.Post)
	client.CreateMany(2, factories.Task.For("taskable", product))
	client.Create(factories.Task.For("taskable", product).State(factories.Done))
	client.Create(factories.Task.For("taskable", post).State(factories.Done))

	client.Get("/products").
		AssertInertia("Products/Index").
		AssertProp("products.data.0.open_tasks_count", 2)

	client.Get("/posts").
		AssertInertia("Posts/Index").
		AssertProp("posts.data.0.open_tasks_count", 0)
}

func TestDeletingAUserDeletesTheirPostsAndThoseTasksToo(t *testing.T) {
	client, _ := signedIn(t)
	author := client.Create(factories.User)
	post := client.Create(factories.Post.For("author", author))
	product := client.Create(factories.Product)
	otherPost := client.Create(factories.Post)
	client.Create(factories.Task.For("taskable", post))
	survivor := client.Create(factories.Task.For("taskable", product))
	assigned := client.Create(factories.Task.For("taskable", otherPost).For("assignee", author))

	if err := model.Delete(client.Context(), &author); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&post)
	client.AssertDatabaseMissing("tasks", db.Values{"taskable_type": "post", "taskable_id": post.ID})
	client.AssertDatabaseCount("tasks", 2)
	client.AssertDatabaseHas("tasks", db.Values{"id": survivor.ID})
	client.AssertDatabaseHas("tasks", db.Values{"id": assigned.ID, "user_id": nil})
}
