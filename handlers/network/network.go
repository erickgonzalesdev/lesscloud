package network

import (
	"go.laravel.com/web"

	"app/host"
	"app/page"
)

func Show(r *web.Request) *web.Response {
	p := page.New(r, "Network", page.Crumb{Name: "Network"})
	p.Interfaces = host.Interfaces()
	return web.View("network", p)
}
