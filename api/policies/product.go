package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ManageProducts covers creating, updating, and deleting products, which only
// administrators may do. Any logged-in user may view them.
func ManageProducts() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin)
	}
}
