package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// Every route must be documented, and every documented route must exist.
func TestOpenAPIMatchesRoutes(t *testing.T) {
	// Building the router touches neither the database nor Redis.
	routes, ok := New(nil, nil, "", nil).(chi.Routes)
	if !ok {
		t.Fatal("New no longer returns a chi router")
	}
	served := map[string]bool{}
	err := chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if len(route) > 1 {
			route = strings.TrimSuffix(route, "/")
		}
		served[strings.ToLower(method)+" "+route] = true
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	documented := map[string]bool{}
	path, inPaths := "", false
	for _, line := range strings.Split(strings.ReplaceAll(string(openAPISpec), "\r", ""), "\n") {
		switch {
		case line == "paths:":
			inPaths = true
		case !inPaths:
		case strings.HasPrefix(line, "  /"):
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		default:
			for _, m := range []string{"get", "put", "post", "delete"} {
				if line == "    "+m+":" {
					documented[m+" "+path] = true
				}
			}
		}
	}

	for r := range served {
		if !documented[r] {
			t.Errorf("route not in openapi.yaml: %s", r)
		}
	}
	for r := range documented {
		if !served[r] {
			t.Errorf("openapi.yaml documents a route that does not exist: %s", r)
		}
	}
}
