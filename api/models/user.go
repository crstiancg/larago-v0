package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsAdmin         bool       `json:"is_admin"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Posts []Post `json:"posts,omitzero" model:"has_many"`
	Tasks []Task `json:"tasks,omitzero" model:"has_many"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// Deleting destroys the user's posts one by one: the foreign key would cascade
// them in SQL and skip the Post hook that removes their tasks.
func (u *User) Deleting(ctx context.Context) error {
	posts, err := model.Related[Post](u, "posts").Get(ctx)
	if err != nil {
		return err
	}

	ids := make([]int64, len(posts))
	for i, post := range posts {
		ids[i] = post.ID
	}

	_, err = model.Destroy[Post](ctx, ids...)

	return err
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
