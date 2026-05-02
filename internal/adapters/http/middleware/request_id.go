package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// HeaderRequestID is the canonical header for correlating requests in logs and clients.
const HeaderRequestID = "X-Request-ID"

// RequestID ensures each request has a request ID: reuse client header or generate one.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(HeaderRequestID)
		if rid == "" {
			rid = uuid.New().String()
		}
		c.Writer.Header().Set(HeaderRequestID, rid)
		c.Set("request_id", rid)
		c.Next()
	}
}
