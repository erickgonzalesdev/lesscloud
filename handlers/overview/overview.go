package overview

import (
	"go.laravel.com/web"

	"app/apps"
	"app/host"
	"app/page"
)

func Show(r *web.Request) *web.Response {
	return web.View("overview", fill(r))
}

func Status(r *web.Request) *web.Response {
	if r.Header.Get("HX-Request") != "true" {
		return web.Redirect("/").WithStatus(303)
	}
	return web.View("status", fill(r))
}

func fill(r *web.Request) page.Page {
	p := page.New(r, "Instance")
	p.Host = host.Read()
	p.Apps = apps.ProbeAll()
	p.Known = len(p.Apps)
	for _, item := range p.Apps {
		if item.State == "running" {
			p.Running++
		}
	}
	p.Mounts = host.Mounts()
	p.Interfaces = host.Interfaces()
	return p
}
