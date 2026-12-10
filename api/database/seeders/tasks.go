package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func tasks(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "posts"); err != nil {
		return err
	}

	assignees, err := model.Query[models.User]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	catalog, err := model.Query[models.Product]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	articles, err := model.Query[models.Post]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	today := date.Now(ctx)

	for _, entry := range []struct {
		taskable string
		index    int
		title    string
		status   models.TaskStatus
		priority models.TaskPriority
		assignee int // -1 leaves the task unassigned
		dueIn    int // days from today, negative is overdue, 0 is no due date
	}{
		{"product", 5, "Restock webcams", models.TaskPending, models.TaskHigh, 1, -3},
		{"product", 10, "Restock portable SSDs", models.TaskInProgress, models.TaskHigh, 2, -1},
		{"product", 0, "Update product photos", models.TaskPending, models.TaskMedium, 3, 7},
		{"product", 1, "Review monitor pricing", models.TaskDone, models.TaskMedium, 0, 0},
		{"product", 2, "Write product description", models.TaskDone, models.TaskLow, 4, 0},
		{"product", 3, "Check standing desk assembly guide", models.TaskInProgress, models.TaskMedium, 1, 10},
		{"product", 14, "Finalize microphone specs", models.TaskPending, models.TaskMedium, 2, 14},
		{"product", 15, "Photograph monitor arm", models.TaskPending, models.TaskLow, -1, 0},
		{"product", 17, "Confirm graphics tablet supplier", models.TaskPending, models.TaskHigh, 0, -5},
		{"product", 18, "Remove projector from the catalog", models.TaskDone, models.TaskLow, 3, 0},
		{"product", 19, "Archive earbuds listing", models.TaskDone, models.TaskLow, -1, 0},
		{"product", 6, "Compare dock port layouts", models.TaskPending, models.TaskMedium, -1, 21},
		{"product", 11, "Test chair lumbar support", models.TaskInProgress, models.TaskLow, 4, 5},
		{"product", 12, "Update speaker battery claims", models.TaskPending, models.TaskMedium, -1, 0},
		{"post", 0, "Proofread", models.TaskInProgress, models.TaskHigh, 1, 2},
		{"post", 0, "Add SEO metadata", models.TaskPending, models.TaskMedium, 2, 4},
		{"post", 1, "Proofread", models.TaskDone, models.TaskMedium, 3, 0},
		{"post", 1, "Fact-check prices", models.TaskDone, models.TaskHigh, 0, 0},
		{"post", 2, "Add comparison table", models.TaskPending, models.TaskMedium, 4, -2},
		{"post", 2, "Pick hero image", models.TaskPending, models.TaskLow, -1, 0},
		{"post", 3, "Add SEO metadata", models.TaskPending, models.TaskLow, -1, 12},
		{"post", 4, "Finish first draft", models.TaskInProgress, models.TaskHigh, 3, -4},
		{"post", 5, "Record audio samples", models.TaskPending, models.TaskMedium, 4, 9},
		{"post", 6, "Schedule social posts", models.TaskPending, models.TaskHigh, 1, 3},
		{"post", 7, "Proofread", models.TaskPending, models.TaskMedium, -1, 6},
	} {
		factory := factories.Task
		if entry.taskable == "post" {
			factory = factory.For("taskable", articles[entry.index])
		} else {
			factory = factory.For("taskable", catalog[entry.index])
		}

		if entry.assignee >= 0 {
			factory = factory.For("assignee", assignees[entry.assignee])
		}

		_, err := factory.Create(ctx, func(task *models.Task) {
			task.Title = entry.title
			task.Status = entry.status
			task.Priority = entry.priority

			if entry.dueIn != 0 {
				task.DueDate = new(date.Of(today.Add(time.Duration(entry.dueIn) * 24 * time.Hour)))
			}
		})
		if err != nil {
			return err
		}
	}

	return nil
}
