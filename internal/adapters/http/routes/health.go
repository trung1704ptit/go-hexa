package routes

import (
	"go-hexa/internal/adapters/http/handler"

	"github.com/gin-gonic/gin"
)

// RegisterHealth registers liveness and similar top-level routes.
func RegisterHealth(engine *gin.Engine) {
	engine.GET("/health", handler.Health)
}
