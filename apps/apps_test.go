package apps

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestProbeRunningAndDown(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(up.Close)

	running := Probe(App{ID: "up", Name: "up", URL: up.URL, Health: "/"})
	if running.State != "running" {
		t.Fatalf("state %q, want running (%s)", running.State, running.Detail)
	}

	down := Probe(App{ID: "down", Name: "down", URL: "http://127.0.0.1:1", Health: "/"})
	if down.State != "down" {
		t.Fatalf("state %q, want down", down.State)
	}
}

func TestListReadsAppsFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "apps.json")
	if err := os.WriteFile(file, []byte(`[{"id":"only","name":"Only","url":"http://127.0.0.1:9","health":"/up"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPS_FILE", file)
	list := List()
	if len(list) != 1 || list[0].ID != "only" {
		t.Fatalf("list = %#v", list)
	}
}
