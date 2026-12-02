package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthHandler exposes service health endpoints.
type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health reports whether the service is up.
//
//	@Summary		Health check
//	@Description	Check service health status
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	map[string]string
//	@Router			/health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
