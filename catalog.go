package giky_public_catalog_traefik

import (
	"context"
	"errors"
	"net/http"
)

type Config struct {
	CatalogPath string `json:"catalogPath,omitempty"`
}

func CreateConfig() *Config {
	return &Config{CatalogPath: "/api/catalog"}
}

type Catalog struct {
	next http.Handler
	path string
}

func New(_ context.Context, next http.Handler, cfg *Config, _ string) (http.Handler, error) {
	if cfg == nil || cfg.CatalogPath != "/api/catalog" {
		return nil, errors.New("catalogPath must be /api/catalog")
	}
	return &Catalog{next: next, path: cfg.CatalogPath}, nil
}

func (m *Catalog) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.URL.EscapedPath() != m.path {
		http.NotFound(w, req)
		return
	}
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "public catalog accepts GET and HEAD", http.StatusMethodNotAllowed)
		return
	}

	publicRequest := req.Clone(req.Context())
	publicRequest.URL.RawQuery = ""
	publicRequest.URL.ForceQuery = false
	publicRequest.URL.User = nil
	publicRequest.Body = http.NoBody
	publicRequest.ContentLength = 0
	publicRequest.TransferEncoding = nil
	publicRequest.Trailer = nil
	publicRequest.RequestURI = publicRequest.URL.EscapedPath()
	for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie", "X-Api-Key", "Content-Length", "Transfer-Encoding", "Trailer"} {
		publicRequest.Header.Del(name)
	}
	m.next.ServeHTTP(w, publicRequest)
}
