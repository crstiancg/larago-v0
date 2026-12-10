package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/posts"
	"app/handlers/products"
	"app/handlers/session"
	"app/handlers/tasks"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", session.Create).Name("login")
		route.Post("/login", session.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", session.Destroy).Name("logout")

		route.Resource("products", routing.Resource{
			Index:   products.Index,
			Create:  products.Create,
			Store:   products.Store,
			Show:    products.Show,
			Edit:    products.Edit,
			Update:  products.Update,
			Destroy: products.Destroy,
		})

		route.Resource("posts", routing.Resource{
			Index:   posts.Index,
			Create:  posts.Create,
			Store:   posts.Store,
			Show:    posts.Show,
			Edit:    posts.Edit,
			Update:  posts.Update,
			Destroy: posts.Destroy,
		})

		route.Resource("tasks", routing.Resource{
			Index:   tasks.Index,
			Create:  tasks.Create,
			Store:   tasks.Store,
			Show:    tasks.Show,
			Edit:    tasks.Edit,
			Update:  tasks.Update,
			Destroy: tasks.Destroy,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
