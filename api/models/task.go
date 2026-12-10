package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type TaskStatus string

const (
	TaskPending    TaskStatus = "pending"
	TaskInProgress TaskStatus = "in_progress"
	TaskDone       TaskStatus = "done"
)

type TaskPriority string

const (
	TaskLow    TaskPriority = "low"
	TaskMedium TaskPriority = "medium"
	TaskHigh   TaskPriority = "high"
)

// Taskable is a model that tasks belong to: a *Post or a *Product.
type Taskable interface{ taskable() }

type Task struct {
	ID           int64        `json:"id"`
	UserID       *int64       `json:"user_id"`
	TaskableType string       `json:"taskable_type"`
	TaskableID   int64        `json:"taskable_id"`
	Title        string       `json:"title"`
	Description  *string      `json:"description"`
	Status       TaskStatus   `json:"status" db:",default"`
	Priority     TaskPriority `json:"priority" db:",default"`
	DueDate      *date.Date   `json:"due_date"`
	CompletedAt  *time.Time   `json:"completed_at"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`

	Assignee *User    `json:"assignee,omitzero" model:"belongs_to,foreign_key=user_id"`
	Taskable Taskable `json:"taskable,omitzero" model:"morph_to"`
}

func (*Post) taskable()    {}
func (*Product) taskable() {}

// Open keeps the tasks that aren't done.
func (Task) Open(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNe("status", TaskDone)
}

func (t *Task) Creating(ctx context.Context) error {
	if t.Status == TaskDone && t.CompletedAt == nil {
		t.CompletedAt = new(date.Now(ctx))
	}

	return nil
}

func (t *Task) Updating(ctx context.Context, values db.Values) error {
	status, ok := values["status"].(TaskStatus)
	if !ok {
		return nil
	}

	switch {
	case status != TaskDone:
		values["completed_at"] = (*time.Time)(nil)
	case t.CompletedAt == nil:
		values["completed_at"] = date.Now(ctx)
	}

	return nil
}
