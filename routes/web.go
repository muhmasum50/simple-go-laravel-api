package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	// "app/handlers/welcome"
	"app/response"
)

func Web(route *routing.Router, cfg *config.Config) {
	// route.Get("/", welcome.Show)

	route.Get("/", func(r *web.Request) *web.Response {
		return response.OK([]string{}, "Welcome to go with laravel framework")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
