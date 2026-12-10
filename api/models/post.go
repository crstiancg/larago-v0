package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type Post struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Body        string     `json:"body"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Author        *User         `json:"author,omitzero" model:"belongs_to,foreign_key=user_id"`
	Products      []PostProduct `json:"products,omitzero" model:"belongs_to_many"`
	ProductsCount *int          `json:"products_count,omitzero" model:"count"`

	Tasks          []Task `json:"tasks,omitzero" model:"morph_many,name=taskable"`
	OpenTasks      []Task `json:"open_tasks,omitzero" model:"morph_many,name=taskable,scope=Open"`
	OpenTasksCount *int   `json:"open_tasks_count,omitzero" model:"count"`
}

// Deleting removes the post's tasks, which no foreign key can cascade to.
func (p *Post) Deleting(ctx context.Context) error {
	_, err := model.Related[Task](p, "tasks").Delete(ctx)

	return err
}

// Featured is a row of post_product: how a post features a product.
type Featured struct {
	Position int64   `json:"position"`
	Note     *string `json:"note"`
}

// PostProduct is a product featured by a post, with its row of post_product.
type PostProduct struct {
	Product
	Join Featured `json:"join" model:"join"`
}
