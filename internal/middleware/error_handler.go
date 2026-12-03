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

// internalErrorMessage is the only message returned to clients for 5xx responses.
const internalErrorMessage = "An internal server error occurred. Please try again later."

// RecoveryAndErrorHandler handles panics (500) and errors attached to gin.Context via c.Error(err).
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
					Error:   http.StatusText(http.StatusInternalServerError),
					Message: internalErrorMessage,
				})
			}
		}()

		c.Next()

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
				if appErr.Status >= http.StatusInternalServerError {
					// Never expose internal details (DB errors, etc.) to the client: log them, return a generic message.
					entry.WithField("status", appErr.Status).Error("Handled application error")
					c.JSON(appErr.Status, dto.ErrorResponse{
						Status:  appErr.Status,
						Error:   appErr.Title,
						Message: internalErrorMessage,
					})
					return
				}
				entry.WithField("status", appErr.Status).Warn("Handled client application error")
				c.JSON(appErr.Status, dto.ErrorResponse{
					Status:  appErr.Status,
					Error:   appErr.Title,
					Message: appErr.Message,
				})
				return
			}

			switch {
			case errors.Is(err, apperrors.ErrCourseNotFound),
				errors.Is(err, apperrors.ErrChapterNotFound),
				errors.Is(err, apperrors.ErrLessonNotFound):
				entry.WithField("status", http.StatusNotFound).Warn("Resource not found")
				c.JSON(http.StatusNotFound, dto.ErrorResponse{
					Status:  http.StatusNotFound,
					Error:   http.StatusText(http.StatusNotFound),
					Message: err.Error(),
				})
			case errors.Is(err, apperrors.ErrInvalidInput):
				entry.WithField("status", http.StatusBadRequest).Warn("Invalid input")
				c.JSON(http.StatusBadRequest, dto.ErrorResponse{
					Status:  http.StatusBadRequest,
					Error:   http.StatusText(http.StatusBadRequest),
					Message: err.Error(),
				})
			default:
				entry.WithField("status", http.StatusInternalServerError).Error("Unhandled internal server error")
				c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
					Status:  http.StatusInternalServerError,
					Error:   http.StatusText(http.StatusInternalServerError),
					Message: internalErrorMessage,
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
			Error:   http.StatusText(http.StatusNotFound),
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
			Error:   http.StatusText(http.StatusMethodNotAllowed),
			Message: fmt.Sprintf("Method '%s' is not allowed for route '%s'", c.Request.Method, c.Request.URL.Path),
		})
	}
}
