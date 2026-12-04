package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/response"
	"app/middlewares"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// ping
	route.Get("/ping", func(r *web.Request) *web.Response {
		return response.OK(map[string]string{"pong": "ok"}, "Berhasil ping ke server")
	})

	// users
	route.Prefix("/v1").Group(func(v1 *routing.Router) {
		secured := v1.Middleware(middlewares.Token{})
		secured.Get("/users", users.Index)
		secured.Get("/users/{id}", users.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
