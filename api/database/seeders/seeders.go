package seeders

import (
	laravel "go.laravel.com"
)

// All seeds a demo dataset. Run it on an empty database:
// `laravel migrate:fresh --seed`. Seeders aren't idempotent, so a second
// `db:seed` fails on the unique user emails and rolls back.
var All = []laravel.Seeder{
	{Name: "users", Run: users, WithoutEvents: true},
	{Name: "products", Run: products, WithoutEvents: true},
	{Name: "posts", Run: posts, WithoutEvents: true},
	{Name: "tasks", Run: tasks, WithoutEvents: true},
}
