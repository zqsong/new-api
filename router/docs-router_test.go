package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func TestSetDocsRouterServesVitePressCleanUrls(t *testing.T) {
	gin.SetMode(gin.TestMode)

	docsFS := fstest.MapFS{
		"index.html": {
			Data: []byte("<!doctype html><title>Custom Docs</title>"),
		},
		"assets/app.js": {
			Data: []byte("console.log('docs')"),
		},
		"guides/codex.html": {
			Data: []byte("<!doctype html><title>Codex Guide</title>"),
		},
		"getting-started/index.html": {
			Data: []byte("<!doctype html><title>Getting Started</title>"),
		},
	}

	router := gin.New()
	SetDocsRouter(router, docsFS, "")

	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantContains string
	}{
		{
			name:         "root path without slash",
			path:         "/docs",
			wantStatus:   http.StatusOK,
			wantContains: "Custom Docs",
		},
		{
			name:         "root path with slash",
			path:         "/docs/",
			wantStatus:   http.StatusOK,
			wantContains: "Custom Docs",
		},
		{
			name:         "asset path",
			path:         "/docs/assets/app.js",
			wantStatus:   http.StatusOK,
			wantContains: "console.log('docs')",
		},
		{
			name:         "clean html path",
			path:         "/docs/guides/codex",
			wantStatus:   http.StatusOK,
			wantContains: "Codex Guide",
		},
		{
			name:         "nested docs prefix alias",
			path:         "/docs/docs/guides/codex",
			wantStatus:   http.StatusOK,
			wantContains: "Codex Guide",
		},
		{
			name:         "directory index path",
			path:         "/docs/getting-started/",
			wantStatus:   http.StatusOK,
			wantContains: "Getting Started",
		},
		{
			name:       "missing path",
			path:       "/docs/missing",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
			if tt.wantContains != "" && !strings.Contains(w.Body.String(), tt.wantContains) {
				t.Fatalf("expected body to contain %q, got %q", tt.wantContains, w.Body.String())
			}
		})
	}
}
