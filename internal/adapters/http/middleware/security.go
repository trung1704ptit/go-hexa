package middleware

import "github.com/gin-gonic/gin"

// SecurityHeaders sets a small set of safe defaults for API responses.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	}
}
