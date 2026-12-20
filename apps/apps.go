package apps

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// App is one service the panel knows how to observe.
type App struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Health string `json:"health"`
}

// Status is an app plus the last health probe.
type Status struct {
	App
	State  string
	Detail string
	Check  string
}

var defaults = []App{
	{ID: "lessweb", Name: "lessweb", URL: "http://127.0.0.1:8000", Health: "/up"},
	{ID: "lessorg", Name: "lessorg", URL: "http://127.0.0.1:8001", Health: "/up"},
	{ID: "website-builder", Name: "Northline", URL: "http://127.0.0.1:8002", Health: "/up"},
	{ID: "micro-cloud", Name: "micro-cloud", URL: "http://127.0.0.1:8090", Health: "/"},
}

var client = &http.Client{
	Timeout: 800 * time.Millisecond,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) == 0 {
			return nil
		}
		if req.URL.Host != via[0].URL.Host {
			return http.ErrUseLastResponse
		}
		if len(via) >= 3 {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

// List returns the configured apps. APPS_FILE overrides the default registry.
func List() []App {
	path := os.Getenv("APPS_FILE")
	if path == "" {
		path = "storage/apps.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return append([]App(nil), defaults...)
	}
	var list []App
	if err := json.Unmarshal(raw, &list); err != nil || len(list) == 0 {
		return append([]App(nil), defaults...)
	}
	out := make([]App, 0, len(list))
	for _, item := range list {
		if item.ID == "" || item.URL == "" {
			continue
		}
		if item.Name == "" {
			item.Name = item.ID
		}
		if item.Health == "" {
			item.Health = "/"
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		return append([]App(nil), defaults...)
	}
	return out
}

// Find returns one configured app.
func Find(id string) (App, bool) {
	for _, item := range List() {
		if item.ID == id {
			return item, true
		}
	}
	return App{}, false
}

// ProbeAll checks every configured app.
func ProbeAll() []Status {
	list := List()
	out := make([]Status, len(list))
	for i, item := range list {
		out[i] = Probe(item)
	}
	return out
}

// Probe asks the app's health path whether it answers.
func Probe(item App) Status {
	status := Status{App: item, State: "down", Check: healthURL(item)}
	req, err := http.NewRequest(http.MethodGet, status.Check, nil)
	if err != nil {
		status.Detail = "bad address"
		return status
	}
	res, err := client.Do(req)
	if err != nil {
		status.Detail = "no answer"
		return status
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode >= 200 && res.StatusCode < 400 {
		status.State = "running"
		status.Detail = res.Status
		return status
	}
	status.Detail = res.Status
	return status
}

func healthURL(item App) string {
	base, err := url.Parse(item.URL)
	if err != nil {
		return item.URL
	}
	path := item.Health
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	base.Path = path
	base.RawQuery = ""
	base.Fragment = ""
	return base.String()
}
