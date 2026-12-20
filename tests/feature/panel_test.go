package feature

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func TestOverviewDirectoryAndHost(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())

	res := client.Get("/")
	res.AssertOK().AssertHeader("Cache-Control", "no-store")
	res.AssertSee("Instance").AssertSee("Apps").AssertSee("Storage").AssertSee("Network")
	res.AssertSeeHTML(`href="/apps"`).AssertSeeHTML(`href="/storage"`).AssertSeeHTML(`href="/network"`)
	res.AssertSeeHTML(`aria-current="page"`)
	res.AssertDontSeeHTML(`data-theme=`)

	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	res.AssertSee(host)

	status := client.WithHeader("HX-Request", "true").Get("/status")
	status.AssertOK().AssertSee(host).AssertDontSeeHTML("<html")

	plain := client.WithoutRedirects().Get("/status")
	plain.AssertStatus(http.StatusSeeOther).AssertHeader("Location", "/")
}

func TestAppsListAndDetail(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/up" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(up.Close)

	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", http.StatusServiceUnavailable)
	}))
	t.Cleanup(down.Close)

	file := filepath.Join(t.TempDir(), "apps.json")
	body := `[
	  {"id":"probe","name":"probe","url":"` + up.URL + `","health":"/up"},
	  {"id":"silent","name":"silent","url":"` + down.URL + `","health":"/up"}
	]`
	if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPS_FILE", file)

	client := laraveltest.New(t, bootstrap.Options())

	list := client.Get("/apps")
	list.AssertOK().AssertSee("probe").AssertSee("silent").AssertSee("running").AssertSee("down")
	list.AssertSeeHTML(`<span aria-current="page">Apps</span>`)
	list.AssertSeeHTML(`href="/apps/probe"`)

	frag := client.WithHeader("HX-Request", "true").Get("/apps/status")
	frag.AssertOK().AssertSee("probe").AssertDontSeeHTML("<html")

	detail := client.Get("/apps/probe")
	detail.AssertOK().AssertSee("probe").AssertSee("running").AssertSee(up.URL)
	detail.AssertSeeHTML(`href="/apps"`)

	client.Get("/apps/missing").AssertNotFound().AssertSee("Not found")
	client.Get("/apps/Not_Valid").AssertNotFound()
}

func TestStorageAndNetwork(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())

	storage := client.Get("/storage")
	storage.AssertOK().AssertSee("Storage").AssertSee("/")
	storage.AssertSeeHTML(`aria-current="page"`)

	network := client.Get("/network")
	network.AssertOK().AssertSee("Network").AssertSee("lo")
}

func TestThemeStaticAndHealth(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())

	res := client.WithoutRedirects().Post("/theme", url.Values{"theme": {"dark"}, "next": {"/apps"}})
	res.AssertStatus(http.StatusSeeOther).AssertHeader("Location", "/apps").AssertCookie("theme", "dark")

	evil := client.WithoutRedirects().Post("/theme", url.Values{"theme": {"light"}, "next": {"https://example.com"}})
	evil.AssertHeader("Location", "/")

	client.Post("/theme", url.Values{"theme": {"dark"}, "next": {"/"}})
	client.Get("/").AssertSeeHTML(`data-theme="dark"`)

	css := client.Get("/static/css/tokens.css")
	css.AssertOK().AssertSee("--bg: #ffffff;").AssertSee("Georgia")
	client.Get("/static/css/base.css").AssertOK().AssertSee(`@import "tokens.css"`)
	client.Get("/static/css/panel.css").AssertOK().AssertSee("path")
	client.Get("/static/js/htmx.min.js").AssertOK()
	client.Get("/up").AssertOK()
	client.Get("/favicon.ico").AssertNoContent()
	missing := client.Get("/no-such-page")
	missing.AssertNotFound().AssertSeeHTML(`<span aria-current="page">Not found</span>`)
	missing.AssertDontSeeHTML(`aria-current="page">lesscloud`)
}

func TestRailwayGeneratedHostIsTrusted(t *testing.T) {
	t.Setenv("RAILWAY_PROJECT_ID", "proj")
	t.Setenv("PORT", "18080")
	client := productionClient(t)
	page := httptest.NewRequest(http.MethodGet, "/", nil)
	page.Host = "lesscloud-production.up.railway.app"
	client.Do(page).AssertOK().AssertSee("Instance")
	health := httptest.NewRequest(http.MethodGet, "/up", nil)
	health.Host = "healthcheck.railway.app"
	client.Do(health).AssertOK()
	other := httptest.NewRequest(http.MethodGet, "/", nil)
	other.Host = "evil.test"
	client.Do(other).AssertStatus(http.StatusBadRequest)
}

func TestRailwayHostIsRejectedOffRailway(t *testing.T) {
	client := productionClient(t)
	page := httptest.NewRequest(http.MethodGet, "/", nil)
	page.Host = "lesscloud-production.up.railway.app"
	client.Do(page).AssertStatus(http.StatusBadRequest)
}

func productionClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	opts := bootstrap.Options()
	cfg := laraveltest.Config()
	cfg.App.Env = config.Production
	opts.Config = cfg
	return laraveltest.New(t, opts)
}
