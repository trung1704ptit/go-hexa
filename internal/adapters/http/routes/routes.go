package routes

import (
	"go-hexa/internal/adapters/http/handler"

	"github.com/gin-gonic/gin"
)

// HTTPHandlers groups HTTP adapters for registration (extend via: make feature name=...).
type HTTPHandlers struct {
	User *handler.UserHandler
}

// Register mounts all HTTP routes on the engine.
func Register(engine *gin.Engine, h HTTPHandlers) {
	RegisterHealth(engine)
	v1 := engine.Group("/api/v1")
	RegisterUsers(v1, h.User)
}
