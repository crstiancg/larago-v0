package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Task = factory.New(func(fake *factory.Faker) models.Task {
	return models.Task{
		Title:    fake.Sentence(),
		Status:   models.TaskPending,
		Priority: models.TaskMedium,
	}
}).For("taskable", Post)

func InProgress(_ *factory.Faker, task *models.Task) {
	task.Status = models.TaskInProgress
}

func Done(fake *factory.Faker, task *models.Task) {
	task.Status = models.TaskDone
	task.CompletedAt = new(fake.Now())
}

func HighPriority(_ *factory.Faker, task *models.Task) {
	task.Priority = models.TaskHigh
}

func Overdue(fake *factory.Faker, task *models.Task) {
	task.DueDate = new(date.Of(fake.Now().Add(-7 * 24 * time.Hour)))
}
