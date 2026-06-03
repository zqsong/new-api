package router

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-gonic/gin"
)

func SetDocsRouter(router *gin.Engine, docsFS fs.FS, root string) {
	if docsFS == nil {
		return
	}
	if root != "" {
		subFS, err := fs.Sub(docsFS, root)
		if err != nil {
			panic(err)
		}
		docsFS = subFS
	}

	serve := func(c *gin.Context) {
		c.Set(middleware.RouteTagKey, "web")
		filePath, status := resolveDocsPath(docsFS, c.Param("filepath"))
		if filePath == "" {
			c.Status(status)
			return
		}
		data, err := fs.ReadFile(docsFS, filePath)
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Cache-Control", docsCacheControl(filePath, status))
		c.Data(status, contentType(filePath, data), data)
	}

	router.GET("/docs", func(c *gin.Context) {
		c.Set("filepath", "/")
		serve(c)
	})
	router.GET("/docs/*filepath", serve)
}

func resolveDocsPath(docsFS fs.FS, requestedPath string) (string, int) {
	cleanPath := strings.TrimPrefix(path.Clean("/"+requestedPath), "/")
	if cleanPath == "." {
		cleanPath = ""
	}
	if strings.HasPrefix(cleanPath, "docs/") {
		cleanPath = strings.TrimPrefix(cleanPath, "docs/")
	}

	candidates := docsCandidates(cleanPath)
	for _, candidate := range candidates {
		if isDocsFile(docsFS, candidate) {
			return candidate, http.StatusOK
		}
	}

	if isDocsFile(docsFS, "404.html") {
		return "404.html", http.StatusNotFound
	}
	return "", http.StatusNotFound
}

func docsCandidates(cleanPath string) []string {
	if cleanPath == "" {
		return []string{"index.html"}
	}

	candidates := []string{cleanPath}
	base := path.Base(cleanPath)
	hasExt := path.Ext(base) != ""
	trimmed := strings.TrimSuffix(cleanPath, "/")

	if !hasExt {
		candidates = append(candidates, trimmed+".html")
	}
	if !hasExt || strings.HasSuffix(cleanPath, "/") {
		candidates = append(candidates, path.Join(trimmed, "index.html"))
	}
	return candidates
}

func isDocsFile(docsFS fs.FS, filePath string) bool {
	info, err := fs.Stat(docsFS, filePath)
	return err == nil && !info.IsDir()
}

func contentType(filePath string, data []byte) string {
	if typ := mime.TypeByExtension(path.Ext(filePath)); typ != "" {
		return typ
	}
	return http.DetectContentType(data)
}

func docsCacheControl(filePath string, status int) string {
	if status != http.StatusOK || path.Ext(filePath) == ".html" {
		return "no-cache"
	}
	return "public, max-age=31536000, immutable"
}
