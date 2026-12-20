package storage

import (
	"go.laravel.com/web"

	"app/host"
	"app/page"
)

func Show(r *web.Request) *web.Response {
	p := page.New(r, "Storage", page.Crumb{Name: "Storage"})
	p.Mounts = host.Mounts()
	return web.View("storage", p)
}
