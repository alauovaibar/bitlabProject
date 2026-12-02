package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/middleware"
	"bitlabProject/internal/service"
)

type AuthHandler struct {
	authSvc service.AuthService
	log     *logrus.Logger
}

func NewAuthHandler(authSvc service.AuthService, log *logrus.Logger) *AuthHandler {
	if log == nil {
		log = logrus.New()
	}
	return &AuthHandler{
		authSvc: authSvc,
		log:     log,
	}
}

// Register godoc
// @Summary      Register a new user
// @Description  Creates a new user account with username, email, and password
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.RegisterRequest  true  "Registration payload"
// @Success      201      {object}  dto.UserResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      409      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	entry := h.log.WithFields(logrus.Fields{
		"handler":   "Register",
		"client_ip": c.ClientIP(),
	})

	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		entry.WithError(err).Warn("Invalid registration request payload")
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Status:  http.StatusBadRequest,
			Error:   "Bad Request",
			Message: err.Error(),
		})
		return
	}

	user, err := h.authSvc.Register(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserAlreadyExists) {
			entry.WithField("email", req.Email).Warn("Registration conflict: user already exists")
			c.JSON(http.StatusConflict, dto.ErrorResponse{
				Status:  http.StatusConflict,
				Error:   "Conflict",
				Message: err.Error(),
			})
			return
		}

		entry.WithError(err).Error("Failed to register user")
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Status:  http.StatusInternalServerError,
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	entry.WithField("user_id", user.ID).Info("User registration response sent")
	c.JSON(http.StatusCreated, user)
}

// Login godoc
// @Summary      Authenticate user
// @Description  Logs in a user by email and password and returns JWT access and refresh tokens
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LoginRequest  true  "Login credentials"
// @Success      200      {object}  dto.TokenResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	entry := h.log.WithFields(logrus.Fields{
		"handler":   "Login",
		"client_ip": c.ClientIP(),
	})

	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		entry.WithError(err).Warn("Invalid login request payload")
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Status:  http.StatusBadRequest,
			Error:   "Bad Request",
			Message: err.Error(),
		})
		return
	}

	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	tokens, err := h.authSvc.Login(c.Request.Context(), &req, clientIP, userAgent)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			entry.WithField("email", req.Email).Warn("Unauthorized login attempt")
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
				Status:  http.StatusUnauthorized,
				Error:   "Unauthorized",
				Message: err.Error(),
			})
			return
		}

		entry.WithError(err).Error("Internal error during login")
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Status:  http.StatusInternalServerError,
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	entry.WithField("email", req.Email).Info("User login response sent")
	c.JSON(http.StatusOK, tokens)
}

// Refresh godoc
// @Summary      Refresh access token
// @Description  Rotates the refresh token and issues a new pair of access and refresh tokens
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.RefreshRequest  true  "Refresh token payload"
// @Success      200      {object}  dto.TokenResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	entry := h.log.WithFields(logrus.Fields{
		"handler":   "Refresh",
		"client_ip": c.ClientIP(),
	})

	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		entry.WithError(err).Warn("Invalid refresh token request payload")
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Status:  http.StatusBadRequest,
			Error:   "Bad Request",
			Message: err.Error(),
		})
		return
	}

	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	tokens, err := h.authSvc.Refresh(c.Request.Context(), req.RefreshToken, clientIP, userAgent)
	if err != nil {
		if errors.Is(err, apperrors.ErrSessionNotFound) {
			entry.Warn("Refresh failed: invalid or expired refresh token")
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
				Status:  http.StatusUnauthorized,
				Error:   "Unauthorized",
				Message: "Invalid or expired refresh token",
			})
			return
		}

		entry.WithError(err).Error("Internal error during token refresh")
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Status:  http.StatusInternalServerError,
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	entry.Info("Token refresh response sent")
	c.JSON(http.StatusOK, tokens)
}

// Logout godoc
// @Summary      Logout user
// @Description  Invalidates the user's refresh session in Redis
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LogoutRequest  true  "Logout payload"
// @Success      200      {object}  dto.MessageResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	entry := h.log.WithFields(logrus.Fields{
		"handler":   "Logout",
		"client_ip": c.ClientIP(),
	})

	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		entry.WithError(err).Warn("Invalid logout request payload")
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Status:  http.StatusBadRequest,
			Error:   "Bad Request",
			Message: err.Error(),
		})
		return
	}

	if err := h.authSvc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		entry.WithError(err).Error("Failed to logout user")
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Status:  http.StatusInternalServerError,
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	entry.Info("User logout response sent")
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "logged out successfully"})
}

// GetMe godoc
// @Summary      Get current user profile
// @Description  Returns the profile of the currently authenticated user based on Bearer JWT token
// @Tags         Auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.UserResponse
// @Failure      401  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/auth/me [get]
func (h *AuthHandler) GetMe(c *gin.Context) {
	entry := h.log.WithFields(logrus.Fields{
		"handler":   "GetMe",
		"client_ip": c.ClientIP(),
	})

	userIDVal, exists := c.Get(middleware.CtxUserIDKey)
	if !exists {
		entry.Warn("User ID missing in Gin context")
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Status:  http.StatusUnauthorized,
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userID, ok := userIDVal.(int64)
	if !ok {
		entry.Error("Invalid user ID type in Gin context")
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Status:  http.StatusUnauthorized,
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	user, err := h.authSvc.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			entry.WithField("user_id", userID).Warn("Authenticated user profile not found")
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Status:  http.StatusNotFound,
				Error:   "Not Found",
				Message: "User profile not found",
			})
			return
		}

		entry.WithFields(logrus.Fields{
			"user_id": userID,
			"error":   err,
		}).Error("Failed to get current user profile")
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Status:  http.StatusInternalServerError,
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	entry.WithField("user_id", user.ID).Debug("Returned current user profile")
	c.JSON(http.StatusOK, user)
}

// GetUserByID godoc
// @Summary      Get user by ID
// @Description  Returns user details by ID or 404 if user does not exist
// @Tags         Users
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  dto.UserResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/users/{id} [get]
func (h *AuthHandler) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	entry := h.log.WithFields(logrus.Fields{
		"handler":   "GetUserByID",
		"id_param":  idStr,
		"client_ip": c.ClientIP(),
	})

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		entry.WithError(err).Warn("Invalid user ID format")
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Status:  http.StatusBadRequest,
			Error:   "Bad Request",
			Message: "Invalid user ID format",
		})
		return
	}

	user, err := h.authSvc.GetUserByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			entry.WithField("user_id", id).Warn("User not found (404)")
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Status:  http.StatusNotFound,
				Error:   "Not Found",
				Message: "User with given ID does not exist",
			})
			return
		}

		entry.WithFields(logrus.Fields{
			"user_id": id,
			"error":   err,
		}).Error("Failed to fetch user by ID")
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Status:  http.StatusInternalServerError,
			Error:   "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	entry.WithField("user_id", user.ID).Debug("Returned user by ID")
	c.JSON(http.StatusOK, user)
}

// TriggerPanic500 godoc
// @Summary      Trigger panic (500 demo)
// @Description  Demonstrates 500 Internal Server Error handling via Gin panic recovery middleware
// @Tags         Debug
// @Produce      json
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/debug/panic-500 [get]
func (h *AuthHandler) TriggerPanic500(c *gin.Context) {
	h.log.WithField("handler", "TriggerPanic500").Warn("Triggering intentional panic for 500 demo")
	panic("demonstration of 500 internal server error triggered by panic")
}

// TriggerError500 godoc
// @Summary      Trigger explicit 500 error (500 demo)
// @Description  Demonstrates explicit 500 Internal Server Error response
// @Tags         Debug
// @Produce      json
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/debug/error-500 [get]
func (h *AuthHandler) TriggerError500(c *gin.Context) {
	h.log.WithField("handler", "TriggerError500").Error("Explicit 500 internal server error triggered")
	c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Status:  http.StatusInternalServerError,
		Error:   "Internal Server Error",
		Message: "Explicit 500 internal server error demonstration",
	})
}

// Health godoc
// @Summary      Health check
// @Description  Returns service health status
// @Tags         System
// @Produce      json
// @Success      200  {object}  dto.HealthResponse
// @Router       /health [get]
func (h *AuthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{
		Status:  "ok",
		Service: "auth-service",
	})
}
