package routes

import (
	"go-hexa/internal/adapters/http/handler"

	"github.com/gin-gonic/gin"
)

// RegisterUsers registers user routes under /api/v1 (caller passes the /api/v1 group).
func RegisterUsers(v1 *gin.RouterGroup, h *handler.UserHandler) {
	g := v1.Group("/users")
	{
		g.POST("", h.Create)
		g.GET("", h.List)
		g.GET("/:id", h.GetByID)
	}
}
