package middleware

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
)

// RecoveryAndErrorHandler handles panics (500) and unhandled errors in Gin.
func RecoveryAndErrorHandler(log *logrus.Logger) gin.HandlerFunc {
	if log == nil {
		log = logrus.New()
	}

	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.WithFields(logrus.Fields{
					"action":    "panic_recovery",
					"method":    c.Request.Method,
					"path":      c.Request.URL.Path,
					"client_ip": c.ClientIP(),
					"panic":     fmt.Sprintf("%v", r),
				}).Error("Recovered from panic in HTTP handler")

				c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
					Status:  http.StatusInternalServerError,
					Error:   "Internal Server Error",
					Message: "An unexpected error occurred. Please try again later.",
				})
			}
		}()

		c.Next()

		// If there are errors attached to context and no response has been written yet
		if len(c.Errors) > 0 && !c.Writer.Written() {
			err := c.Errors.Last().Err
			entry := log.WithFields(logrus.Fields{
				"action":    "context_error_handler",
				"method":    c.Request.Method,
				"path":      c.Request.URL.Path,
				"client_ip": c.ClientIP(),
				"error":     err.Error(),
			})

			var appErr *apperrors.AppError
			if errors.As(err, &appErr) {
				if appErr.Status >= 500 {
					entry.WithField("status", appErr.Status).Error("Handled application error")
				} else {
					entry.WithField("status", appErr.Status).Warn("Handled client application error")
				}
				c.JSON(appErr.Status, dto.ErrorResponse{
					Status:  appErr.Status,
					Error:   appErr.Error(),
					Message: appErr.Message,
				})
				return
			}

			switch {
			case errors.Is(err, apperrors.ErrUserNotFound):
				entry.WithField("status", http.StatusNotFound).Warn("Resource not found")
				c.JSON(http.StatusNotFound, dto.ErrorResponse{
					Status:  http.StatusNotFound,
					Error:   "Not Found",
					Message: err.Error(),
				})
			case errors.Is(err, apperrors.ErrUserAlreadyExists):
				entry.WithField("status", http.StatusConflict).Warn("Resource conflict")
				c.JSON(http.StatusConflict, dto.ErrorResponse{
					Status:  http.StatusConflict,
					Error:   "Conflict",
					Message: err.Error(),
				})
			case errors.Is(err, apperrors.ErrInvalidCredentials), errors.Is(err, apperrors.ErrSessionNotFound), errors.Is(err, apperrors.ErrInvalidToken):
				entry.WithField("status", http.StatusUnauthorized).Warn("Unauthorized access attempt")
				c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
					Status:  http.StatusUnauthorized,
					Error:   "Unauthorized",
					Message: err.Error(),
				})
			default:
				entry.WithField("status", http.StatusInternalServerError).Error("Unhandled internal server error")
				c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
					Status:  http.StatusInternalServerError,
					Error:   "Internal Server Error",
					Message: "An internal server error occurred.",
				})
			}
		}
	}
}

// NoRouteHandler provides custom 404 response in Gin for unknown routes.
func NoRouteHandler(log *logrus.Logger) gin.HandlerFunc {
	if log == nil {
		log = logrus.New()
	}

	return func(c *gin.Context) {
		log.WithFields(logrus.Fields{
			"action":    "route_not_found",
			"method":    c.Request.Method,
			"path":      c.Request.URL.Path,
			"client_ip": c.ClientIP(),
		}).Warn("Route not found")

		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Status:  http.StatusNotFound,
			Error:   "Not Found",
			Message: fmt.Sprintf("Route '%s %s' not found", c.Request.Method, c.Request.URL.Path),
		})
	}
}

// NoMethodHandler provides custom 405 response in Gin for unsupported methods.
func NoMethodHandler(log *logrus.Logger) gin.HandlerFunc {
	if log == nil {
		log = logrus.New()
	}

	return func(c *gin.Context) {
		log.WithFields(logrus.Fields{
			"action":    "method_not_allowed",
			"method":    c.Request.Method,
			"path":      c.Request.URL.Path,
			"client_ip": c.ClientIP(),
		}).Warn("HTTP method not allowed")

		c.JSON(http.StatusMethodNotAllowed, dto.ErrorResponse{
			Status:  http.StatusMethodNotAllowed,
			Error:   "Method Not Allowed",
			Message: fmt.Sprintf("Method '%s' is not allowed for route '%s'", c.Request.Method, c.Request.URL.Path),
		})
	}
}
