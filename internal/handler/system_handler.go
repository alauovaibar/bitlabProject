package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
)

// SystemHandler provides health and error-handling demonstration endpoints.
type SystemHandler struct {
	log *logrus.Logger
}

// NewSystemHandler creates a new SystemHandler.
func NewSystemHandler(log *logrus.Logger) *SystemHandler {
	if log == nil {
		log = logrus.New()
	}
	return &SystemHandler{log: log}
}

// Health godoc
// @Summary      Health check
// @Description  Returns service health status
// @Tags         System
// @Produce      json
// @Success      200  {object}  dto.HealthResponse
// @Router       /health [get]
func (h *SystemHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{
		Status:  "ok",
		Service: "main-service",
	})
}

// TriggerPanic500 godoc
// @Summary      Trigger panic (500 demo)
// @Description  Demonstrates 500 Internal Server Error handling via Gin panic recovery middleware
// @Tags         Debug
// @Produce      json
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/debug/panic-500 [get]
func (h *SystemHandler) TriggerPanic500(c *gin.Context) {
	h.log.Warn("Triggering intentional panic for 500 demo")
	panic("demonstration of 500 internal server error triggered by panic")
}

// TriggerError500 godoc
// @Summary      Trigger context error (500 demo)
// @Description  Demonstrates 500 Internal Server Error handling via c.Error and centralized middleware
// @Tags         Debug
// @Produce      json
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/debug/error-500 [get]
func (h *SystemHandler) TriggerError500(c *gin.Context) {
	_ = c.Error(apperrors.NewInternalError("explicit 500 internal server error demonstration", apperrors.ErrInternalServerError))
}
