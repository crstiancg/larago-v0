package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func orAdmin(ability auth.Ability[models.User]) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsAdmin {
			return nil
		}

		return ability(ctx, user)
	}
}

func CreatePost() auth.Ability[models.User] {
	return func(context.Context, *models.User) error {
		return nil
	}
}

func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	})
}

func DeletePost(post *models.Post) auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	})
}
