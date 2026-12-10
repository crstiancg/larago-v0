package seeders

import (
	"context"

	"app/database/factories"
	"app/models"
)

// users creates the demo accounts; every password is "password".
func users(ctx context.Context) error {
	for _, account := range []struct {
		name, email string
		admin       bool
	}{
		{"Demo Admin", "admin@example.com", true},
		{"Ada Lovelace", "ada@example.com", false},
		{"Grace Hopper", "grace@example.com", false},
		{"Linus Torvalds", "linus@example.com", false},
		{"Margaret Hamilton", "margaret@example.com", false},
	} {
		_, err := factories.User.Create(ctx, func(user *models.User) {
			user.Name = account.name
			user.Email = account.email
			user.IsAdmin = account.admin
		})
		if err != nil {
			return err
		}
	}

	return nil
}
