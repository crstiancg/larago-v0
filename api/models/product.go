package models

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type ProductStatus string

const (
	ProductDraft    ProductStatus = "draft"
	ProductActive   ProductStatus = "active"
	ProductArchived ProductStatus = "archived"
)

type Product struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Slug        string          `json:"slug"`
	Description *string         `json:"description"`
	Price       numeric.Decimal `json:"price"`
	Stock       int64           `json:"stock" db:",default"`
	Status      ProductStatus   `json:"status" db:",default"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Posts []Post `json:"posts,omitzero" model:"belongs_to_many"`

	Tasks          []Task `json:"tasks,omitzero" model:"morph_many,name=taskable"`
	OpenTasks      []Task `json:"open_tasks,omitzero" model:"morph_many,name=taskable,scope=Open"`
	OpenTasksCount *int   `json:"open_tasks_count,omitzero" model:"count"`
}

// Deleting removes the product's tasks, which no foreign key can cascade to.
func (p *Product) Deleting(ctx context.Context) error {
	_, err := model.Related[Task](p, "tasks").Delete(ctx)

	return err
}
