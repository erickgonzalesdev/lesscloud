package page

import (
	"net/http"

	"go.laravel.com/web"

	"app/apps"
	"app/host"
)

// Page is the data every view receives.
type Page struct {
	Title      string
	Path       string
	Theme      string
	Crumbs     []Crumb
	Host       host.Snapshot
	Apps       []apps.Status
	App        apps.Status
	Mounts     []host.Mount
	Interfaces []host.Interface
	Running    int
	Known      int
}

// Crumb is one step in a path. An empty URL is the current step.
type Crumb struct {
	Name string
	URL  string
}

// New fills the fields that come from the request.
func New(r *web.Request, title string, crumbs ...Crumb) Page {
	theme := r.CookieValue("theme")
	switch theme {
	case "light", "dark", "system":
	default:
		theme = "system"
	}
	path := r.URL.Path
	if r.URL.RawQuery != "" {
		path += "?" + r.URL.RawQuery
	}
	return Page{Title: title, Path: path, Theme: theme, Crumbs: crumbs}
}

// SafeNext keeps a theme redirect on this site.
func SafeNext(next string) string {
	if len(next) == 0 || next[0] != '/' || (len(next) > 1 && next[1] == '/') {
		return "/"
	}
	return next
}

// Missing renders the not-found page. The path ends at Not found.
func Missing(r *web.Request, crumbs ...Crumb) *web.Response {
	if len(crumbs) == 0 || crumbs[len(crumbs)-1].URL != "" {
		crumbs = append(append([]Crumb{}, crumbs...), Crumb{Name: "Not found"})
	}
	return web.View("notfound", New(r, "Not found", crumbs...)).WithStatus(http.StatusNotFound)
}
