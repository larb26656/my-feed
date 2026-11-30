package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/my-feed/backend/internal/modules/file/service"
)

// RegisterRoutes serves public objects without exposing directory listings.
func RegisterRoutes(r *gin.RouterGroup, storage *service.Storage) {
	serve := func(c *gin.Context) {
		key := strings.TrimPrefix(c.Request.URL.Path, r.BasePath()+"/")
		file, err := storage.Open(c.Request.Context(), key)
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		defer func() { _ = file.Close() }()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.Header("X-Content-Type-Options", "nosniff")
		http.ServeContent(c.Writer, c.Request, info.Name(), info.ModTime(), file)
	}
	r.GET("/*key", serve)
	r.HEAD("/*key", serve)
}
