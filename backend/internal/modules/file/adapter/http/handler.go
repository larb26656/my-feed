package http

import "github.com/gin-gonic/gin"

// RegisterRoutes serves public uploads using Gin's static file handler.
func RegisterRoutes(r *gin.RouterGroup, dir string) {
	r.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.Header("X-Content-Type-Options", "nosniff")
	})
	r.Static("/", dir)
}
