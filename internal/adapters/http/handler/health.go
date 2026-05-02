package handler

import (
	"net/http"

	"go-hexa/internal/adapters/http/dto"

	"github.com/gin-gonic/gin"
)

// Health returns liveness for load balancers and orchestrators.
//
// @Summary      Health check
// @Description  Returns 200 when the process is up (liveness).
// @Tags         system
// @Produce      json
// @Success      200  {object}  dto.HealthResponse
// @Router       /health [get]
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok"})
}
