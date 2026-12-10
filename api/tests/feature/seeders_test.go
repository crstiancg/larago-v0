package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheSeedersBuildAConsistentDemoDataset(t *testing.T) {
	client := tests.New(t).Seed()
	ctx := client.Context()

	client.AssertDatabaseCount("users", 5)
	client.AssertDatabaseCount("products", 20)
	client.AssertDatabaseCount("posts", 8)
	client.AssertDatabaseCount("tasks", 25)
	client.AssertDatabaseHas("users", db.Values{"name": "Demo Admin", "email": "admin@example.com"})

	products, err := model.Query[models.Product]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	posts, err := model.Query[models.Post]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := model.Query[models.Task]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}

	productIDs := map[int64]bool{}
	statuses := map[models.ProductStatus]int{}
	for _, product := range products {
		productIDs[product.ID] = true
		statuses[product.Status]++
	}
	if statuses[models.ProductActive] < 10 || statuses[models.ProductDraft] == 0 || statuses[models.ProductArchived] == 0 {
		t.Errorf("expected mixed product statuses, got %v", statuses)
	}

	postIDs := map[int64]bool{}
	for _, post := range posts {
		postIDs[post.ID] = true
	}

	for _, task := range tasks {
		switch task.TaskableType {
		case "post":
			if !postIDs[task.TaskableID] {
				t.Errorf("task %d points at missing post %d", task.ID, task.TaskableID)
			}
		case "product":
			if !productIDs[task.TaskableID] {
				t.Errorf("task %d points at missing product %d", task.ID, task.TaskableID)
			}
		default:
			t.Errorf("task %d has unknown type %q", task.ID, task.TaskableType)
		}

		if (task.Status == models.TaskDone) != (task.CompletedAt != nil) {
			t.Errorf("task %d: status %q with completed_at %v", task.ID, task.Status, task.CompletedAt)
		}
	}

	type join struct {
		PostID   int64 `db:"post_id"`
		Position int64 `db:"position"`
	}

	rows, err := db.Table("post_product").OrderBy("post_id").OrderBy("position").Get[join](ctx)
	if err != nil {
		t.Fatal(err)
	}

	positions := map[int64][]int64{}
	for _, row := range rows {
		positions[row.PostID] = append(positions[row.PostID], row.Position)
	}

	for id := range postIDs {
		got := positions[id]
		if len(got) < 2 || len(got) > 5 {
			t.Errorf("post %d features %d products, want 2-5", id, len(got))
		}
		for i, position := range got {
			if position != int64(i+1) {
				t.Errorf("post %d positions are %v, want 1..n", id, got)
				break
			}
		}
	}
}
