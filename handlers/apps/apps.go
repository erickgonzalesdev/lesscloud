package apps

import (
	"regexp"

	"go.laravel.com/web"

	"app/apps"
	"app/page"
)

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func Index(r *web.Request) *web.Response {
	p := page.New(r, "Apps", page.Crumb{Name: "Apps"})
	p.Apps = apps.ProbeAll()
	return web.View("apps", p)
}

func Status(r *web.Request) *web.Response {
	if r.Header.Get("HX-Request") != "true" {
		return web.Redirect("/apps").WithStatus(303)
	}
	p := page.New(r, "Apps", page.Crumb{Name: "Apps"})
	p.Apps = apps.ProbeAll()
	return web.View("apps.list", p)
}

func Show(r *web.Request) *web.Response {
	id := r.PathValue("id")
	if !idPattern.MatchString(id) {
		return page.Missing(r, page.Crumb{Name: "Apps", URL: "/apps"})
	}
	item, ok := apps.Find(id)
	if !ok {
		return page.Missing(r, page.Crumb{Name: "Apps", URL: "/apps"})
	}
	p := page.New(r, item.Name, page.Crumb{Name: "Apps", URL: "/apps"}, page.Crumb{Name: item.Name})
	p.App = apps.Probe(item)
	return web.View("app", p)
}
