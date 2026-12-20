package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apps"
	"app/handlers/network"
	"app/handlers/overview"
	"app/handlers/storage"
	"app/handlers/theme"
	"app/page"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", overview.Show)
	route.Get("/status", overview.Status)
	route.Get("/apps", apps.Index)
	route.Get("/apps/status", apps.Status)
	route.Get("/apps/{id}", apps.Show)
	route.Get("/storage", storage.Show)
	route.Get("/network", network.Show)
	route.Post("/theme", theme.Update)
	route.Get("/favicon.ico", func(*web.Request) *web.Response {
		return web.NoContent()
	})
	route.Fallback(func(r *web.Request) *web.Response {
		return page.Missing(r)
	})
}
