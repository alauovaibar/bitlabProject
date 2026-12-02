package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"bitlabProject/internal/dto"
	"bitlabProject/internal/service"
)

const (
	CtxUserIDKey = "user_id"
	CtxRoleKey   = "user_role"
	CtxEmailKey  = "user_email"
)

// AuthMiddleware verifies the JWT Bearer token in Gin requests.
func AuthMiddleware(authSvc service.AuthService, log *logrus.Logger) gin.HandlerFunc {
	if log == nil {
		log = logrus.New()
	}

	return func(c *gin.Context) {
		entry := log.WithFields(logrus.Fields{
			"action":    "auth_middleware",
			"method":    c.Request.Method,
			"path":      c.Request.URL.Path,
			"client_ip": c.ClientIP(),
		})

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			entry.Warn("Authorization header missing")
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Status:  http.StatusUnauthorized,
				Error:   "Unauthorized",
				Message: "Authorization header is required",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			entry.Warn("Malformed Authorization header format")
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Status:  http.StatusUnauthorized,
				Error:   "Unauthorized",
				Message: "Authorization header format must be Bearer <token>",
			})
			return
		}

		claims, err := authSvc.ValidateAccessToken(parts[1])
		if err != nil {
			entry.WithError(err).Warn("JWT token validation failed")
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Status:  http.StatusUnauthorized,
				Error:   "Unauthorized",
				Message: "Invalid or expired token",
			})
			return
		}

		entry.WithFields(logrus.Fields{
			"user_id": claims.UserID,
			"role":    claims.Role,
		}).Debug("Authenticated request via JWT")

		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxRoleKey, claims.Role)
		c.Set(CtxEmailKey, claims.Email)
		c.Next()
	}
}
