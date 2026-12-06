package giky_public_catalog_traefik

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicCatalog(t *testing.T) {
	for _, tc := range []struct {
		name, method, target string
		status              int
	}{
		{"query and headers stripped", "GET", "/api/catalog?private=synthetic", http.StatusNoContent},
		{"head forwarded", "HEAD", "/api/catalog", http.StatusNoContent},
		{"request metadata and body removed", "GET", "http://fixture:synthetic@example.invalid/api/catalog", http.StatusNoContent},
		{"write rejected", "POST", "/api/catalog", http.StatusMethodNotAllowed},
		{"other route rejected", "GET", "/v1/tasks/fixture", http.StatusNotFound},
		{"encoded alternate rejected", "GET", "/api/%63atalog", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.URL.RawQuery != "" || req.Header.Get("Authorization") != "" ||
					req.Header.Get("Proxy-Authorization") != "" || req.Header.Get("Cookie") != "" ||
					req.Header.Get("X-Api-Key") != "" || req.URL.User != nil ||
					req.Body != http.NoBody || req.ContentLength != 0 {
					t.Fatal("private request fields escaped the public route")
				}
				w.WriteHeader(http.StatusNoContent)
			})
			subject, err := New(context.Background(), next, CreateConfig(), "catalog")
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader("synthetic body"))
			req.Header.Set("Authorization", "Bearer synthetic")
			req.Header.Set("Proxy-Authorization", "Basic synthetic")
			req.Header.Set("Cookie", "session=synthetic")
			req.Header.Set("X-Api-Key", "synthetic")
			res := httptest.NewRecorder()
			subject.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("got %d, want %d", res.Code, tc.status)
			}
			if req.Header.Get("Authorization") != "Bearer synthetic" {
				t.Fatal("the caller's original request was modified")
			}
		})
	}
}
