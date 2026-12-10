package seeders

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func posts(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "users"); err != nil {
		return err
	}

	if err := laravel.CallSeeder(ctx, "products"); err != nil {
		return err
	}

	authors, err := model.Query[models.User]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	catalog, err := model.Query[models.Product]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	past, future := now.Add(-48*time.Hour), now.Add(5*24*time.Hour)

	for _, entry := range []struct {
		title       string
		author      int
		publishedAt *time.Time
		featured    []int
	}{
		{"The Best Mechanical Keyboards This Year", 0, &past, []int{0, 2, 7}},
		{"Building a Home Office on a Budget", 1, &past, []int{3, 7, 8, 11}},
		{"Desk Setup Essentials for Remote Work", 2, &past, []int{1, 3, 4, 6, 10}},
		{"Ergonomics: Protect Your Back and Wrists", 0, &past, []int{2, 11}},
		{"Gear We Are Testing Next Month", 3, nil, []int{14, 15, 16}},
		{"Audio Gear for Calls and Podcasts", 4, nil, []int{4, 12, 14}},
		{"Black Friday Tech Preview", 1, &future, []int{1, 4, 9, 10}},
		{"Smart Home Office Upgrades", 2, &future, []int{5, 9, 13}},
	} {
		featured := make(map[int64]db.Values, len(entry.featured))
		for position, index := range entry.featured {
			values := db.Values{"position": position + 1}
			if position == 0 {
				values["note"] = "Our top pick"
			}

			featured[catalog[index].ID] = values
		}

		_, err := factories.Post.For("author", authors[entry.author]).AttachWith("products", featured).Create(ctx, func(post *models.Post) {
			post.Title = entry.title
			post.Slug = strings.ToLower(strings.ReplaceAll(entry.title, " ", "-"))
			post.Body = "Hands-on notes, specs, and recommendations: " + entry.title + "."
			post.PublishedAt = entry.publishedAt
		})
		if err != nil {
			return err
		}
	}

	return nil
}
