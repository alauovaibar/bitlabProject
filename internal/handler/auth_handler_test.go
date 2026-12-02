package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/handler"
	"bitlabProject/internal/middleware"
	"bitlabProject/internal/mocks"
	"bitlabProject/internal/model"
	"bitlabProject/internal/service"
)

func newTestLogger() *logrus.Logger {
	log := logrus.New()
	log.SetLevel(logrus.DebugLevel)
	return log
}

func setupHandlerTestRouter(authSvc service.AuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := newTestLogger()
	authHandler := handler.NewAuthHandler(authSvc, log)

	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.Use(middleware.LoggerMiddleware(log), middleware.RecoveryAndErrorHandler(log))
	router.NoRoute(middleware.NoRouteHandler(log))
	router.NoMethod(middleware.NoMethodHandler(log))

	router.GET("/health", authHandler.Health)

	apiV1 := router.Group("/api/v1")
	{
		auth := apiV1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/logout", authHandler.Logout)
			auth.GET("/me", middleware.AuthMiddleware(authSvc, log), authHandler.GetMe)
		}
		users := apiV1.Group("/users")
		{
			users.GET("/:id", authHandler.GetUserByID)
		}
		debug := apiV1.Group("/debug")
		{
			debug.GET("/panic-500", authHandler.TriggerPanic500)
			debug.GET("/error-500", authHandler.TriggerError500)
		}
	}

	return router
}

func TestAuthHandler_Health(t *testing.T) {
	mockSvc := mocks.NewMockAuthService(t)
	router := setupHandlerTestRouter(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp dto.HealthResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "ok", resp.Status)
	assert.Equal(t, "auth-service", resp.Service)
}

func TestAuthHandler_Register(t *testing.T) {
	t.Run("201 created", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		reqBody := dto.RegisterRequest{
			Username: "aibar",
			Email:    "aibar@example.com",
			Password: "strongpassword123",
		}
		expectedResp := &dto.UserResponse{
			ID:        1,
			Username:  "aibar",
			Email:     "aibar@example.com",
			Role:      "user",
			CreatedAt: time.Now().UTC(),
		}

		mockSvc.EXPECT().Register(mock.Anything, &reqBody).Return(expectedResp, nil).Once()

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var resp dto.UserResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, expectedResp.ID, resp.ID)
		assert.Equal(t, expectedResp.Username, resp.Username)
		assert.Equal(t, expectedResp.Email, resp.Email)
	})

	t.Run("400 bad request on invalid payload", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(`{"username":"ab"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("409 conflict on duplicate user", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		reqBody := dto.RegisterRequest{
			Username: "aibar",
			Email:    "aibar@example.com",
			Password: "strongpassword123",
		}
		mockSvc.EXPECT().Register(mock.Anything, &reqBody).Return(nil, apperrors.ErrUserAlreadyExists).Once()

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("500 internal error", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		reqBody := dto.RegisterRequest{
			Username: "aibar",
			Email:    "aibar@example.com",
			Password: "strongpassword123",
		}
		mockSvc.EXPECT().Register(mock.Anything, &reqBody).Return(nil, errors.New("unexpected db failure")).Once()

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestAuthHandler_Login(t *testing.T) {
	t.Run("200 ok", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		reqBody := dto.LoginRequest{
			Email:    "aibar@example.com",
			Password: "strongpassword123",
		}
		expectedTokens := &dto.TokenResponse{
			AccessToken:  "access-jwt",
			RefreshToken: "refresh-tok",
			TokenType:    "Bearer",
			ExpiresIn:    900,
		}

		mockSvc.EXPECT().Login(mock.Anything, &reqBody, mock.AnythingOfType("string"), "test-agent").
			Return(expectedTokens, nil).Once()

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "test-agent")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp dto.TokenResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, expectedTokens.AccessToken, resp.AccessToken)
		assert.Equal(t, expectedTokens.RefreshToken, resp.RefreshToken)
	})

	t.Run("401 unauthorized on invalid credentials", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		reqBody := dto.LoginRequest{
			Email:    "aibar@example.com",
			Password: "wrongpassword",
		}
		mockSvc.EXPECT().Login(mock.Anything, &reqBody, mock.AnythingOfType("string"), mock.AnythingOfType("string")).
			Return(nil, apperrors.ErrInvalidCredentials).Once()

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("400 bad request", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"invalid"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestAuthHandler_Refresh(t *testing.T) {
	t.Run("200 ok", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		expectedTokens := &dto.TokenResponse{
			AccessToken:  "new-access-jwt",
			RefreshToken: "new-refresh-tok",
			TokenType:    "Bearer",
			ExpiresIn:    900,
		}
		mockSvc.EXPECT().Refresh(mock.Anything, "old-refresh-tok", mock.AnythingOfType("string"), mock.AnythingOfType("string")).
			Return(expectedTokens, nil).Once()

		body, err := json.Marshal(dto.RefreshRequest{RefreshToken: "old-refresh-tok"})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("401 unauthorized on expired session", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		mockSvc.EXPECT().Refresh(mock.Anything, "expired-tok", mock.AnythingOfType("string"), mock.AnythingOfType("string")).
			Return(nil, apperrors.ErrSessionNotFound).Once()

		body, err := json.Marshal(dto.RefreshRequest{RefreshToken: "expired-tok"})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestAuthHandler_Logout(t *testing.T) {
	t.Run("200 ok", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		mockSvc.EXPECT().Logout(mock.Anything, "refresh-tok").Return(nil).Once()

		body, err := json.Marshal(dto.LogoutRequest{RefreshToken: "refresh-tok"})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp dto.MessageResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "logged out successfully", resp.Message)
	})

	t.Run("500 internal server error", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		mockSvc.EXPECT().Logout(mock.Anything, "refresh-tok").Return(errors.New("redis failure")).Once()

		body, err := json.Marshal(dto.LogoutRequest{RefreshToken: "refresh-tok"})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestAuthHandler_GetMe(t *testing.T) {
	t.Run("200 ok with valid bearer token", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		claims := &service.JWTClaims{
			UserID: 7,
			Email:  "aibar@example.com",
			Role:   "user",
		}
		expectedUser := &dto.UserResponse{
			ID:       7,
			Username: "aibar",
			Email:    "aibar@example.com",
			Role:     "user",
		}

		mockSvc.EXPECT().ValidateAccessToken("valid-jwt").Return(claims, nil).Once()
		mockSvc.EXPECT().GetUserByID(mock.Anything, int64(7)).Return(expectedUser, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		req.Header.Set("Authorization", "Bearer valid-jwt")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp dto.UserResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, int64(7), resp.ID)
		assert.Equal(t, "aibar", resp.Username)
	})

	t.Run("401 missing authorization header", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("401 invalid authorization format", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		req.Header.Set("Authorization", "Token abc")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("401 invalid token", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		mockSvc.EXPECT().ValidateAccessToken("bad-jwt").Return(nil, apperrors.ErrInvalidToken).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		req.Header.Set("Authorization", "Bearer bad-jwt")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestAuthHandler_GetUserByID(t *testing.T) {
	t.Run("200 ok", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		mockSvc.EXPECT().GetUserByID(mock.Anything, int64(42)).Return(&dto.UserResponse{
			ID:       42,
			Username: "aibar",
			Email:    "aibar@example.com",
			Role:     "user",
		}, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/42", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("400 bad request on non-numeric ID", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("404 not found", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		mockSvc.EXPECT().GetUserByID(mock.Anything, int64(99999)).Return(nil, apperrors.ErrUserNotFound).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/99999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var resp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 404, resp.Status)
		assert.Equal(t, "Not Found", resp.Error)
	})

	t.Run("500 internal server error", func(t *testing.T) {
		mockSvc := mocks.NewMockAuthService(t)
		router := setupHandlerTestRouter(mockSvc)

		mockSvc.EXPECT().GetUserByID(mock.Anything, int64(1)).Return(nil, errors.New("db error")).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestLT04_ErrorHandling_404_405_500(t *testing.T) {
	mockSvc := mocks.NewMockAuthService(t)
	router := setupHandlerTestRouter(mockSvc)

	t.Run("404 on nonexistent route", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/nonexistent-route", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var resp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 404, resp.Status)
		assert.Equal(t, "Not Found", resp.Error)
	})

	t.Run("405 on unsupported method", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusMethodNotAllowed, w.Code)

		var resp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 405, resp.Status)
		assert.Equal(t, "Method Not Allowed", resp.Error)
	})

	t.Run("500 on panic recovery", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/debug/panic-500", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)

		var resp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 500, resp.Status)
		assert.Equal(t, "Internal Server Error", resp.Error)
	})

	t.Run("500 on explicit internal error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/debug/error-500", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)

		var resp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 500, resp.Status)
	})
}

func TestLT03_AuthFlow_EndToEndWithMockeryRepos(t *testing.T) {
	userRepo := mocks.NewMockUserRepository(t)
	sessionRepo := mocks.NewMockSessionRepository(t)
	log := newTestLogger()

	realSvc := service.NewAuthService(
		userRepo,
		sessionRepo,
		log,
		"test-secret-key-1234567890123456",
		15*time.Minute,
		24*time.Hour,
	)
	router := setupHandlerTestRouter(realSvc)

	var storedUser *model.User
	var storedSession *model.Session

	// 1. Register
	userRepo.EXPECT().GetByEmail(mock.Anything, "aibar@example.com").Return(nil, apperrors.ErrUserNotFound).Once()
	userRepo.EXPECT().GetByUsername(mock.Anything, "aibar").Return(nil, apperrors.ErrUserNotFound).Once()
	userRepo.EXPECT().Create(mock.Anything, mock.AnythingOfType("*model.User")).
		Run(func(_ context.Context, u *model.User) {
			u.ID = 1
			u.CreatedAt = time.Now().UTC()
			u.UpdatedAt = u.CreatedAt
			storedUser = u
		}).
		Return(nil).Once()

	regBody, err := json.Marshal(dto.RegisterRequest{
		Username: "aibar",
		Email:    "aibar@example.com",
		Password: "strongpassword123",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(regBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	// 2. Login
	userRepo.EXPECT().GetByEmail(mock.Anything, "aibar@example.com").Return(storedUser, nil).Once()
	sessionRepo.EXPECT().Create(mock.Anything, mock.AnythingOfType("*model.Session"), 24*time.Hour).
		Run(func(_ context.Context, s *model.Session, _ time.Duration) {
			storedSession = s
		}).
		Return(nil).Once()

	loginBody, err := json.Marshal(dto.LoginRequest{
		Email:    "aibar@example.com",
		Password: "strongpassword123",
	})
	require.NoError(t, err)

	reqLogin := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(loginBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	wLogin := httptest.NewRecorder()
	router.ServeHTTP(wLogin, reqLogin)
	require.Equal(t, http.StatusOK, wLogin.Code)

	var tokenResp dto.TokenResponse
	require.NoError(t, json.Unmarshal(wLogin.Body.Bytes(), &tokenResp))
	assert.NotEmpty(t, tokenResp.AccessToken)
	assert.NotEmpty(t, tokenResp.RefreshToken)

	// 3. GetMe
	userRepo.EXPECT().GetByID(mock.Anything, int64(1)).Return(storedUser, nil).Once()
	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	wMe := httptest.NewRecorder()
	router.ServeHTTP(wMe, reqMe)
	require.Equal(t, http.StatusOK, wMe.Code)

	// 4. Refresh
	sessionRepo.EXPECT().GetByToken(mock.Anything, tokenResp.RefreshToken).Return(storedSession, nil).Once()
	userRepo.EXPECT().GetByID(mock.Anything, int64(1)).Return(storedUser, nil).Once()
	sessionRepo.EXPECT().Delete(mock.Anything, tokenResp.RefreshToken).Return(nil).Once()
	sessionRepo.EXPECT().Create(mock.Anything, mock.AnythingOfType("*model.Session"), 24*time.Hour).Return(nil).Once()

	refBody, err := json.Marshal(dto.RefreshRequest{RefreshToken: tokenResp.RefreshToken})
	require.NoError(t, err)

	reqRef := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBuffer(refBody))
	reqRef.Header.Set("Content-Type", "application/json")
	wRef := httptest.NewRecorder()
	router.ServeHTTP(wRef, reqRef)
	require.Equal(t, http.StatusOK, wRef.Code)

	var newTokens dto.TokenResponse
	require.NoError(t, json.Unmarshal(wRef.Body.Bytes(), &newTokens))

	// 5. Logout
	sessionRepo.EXPECT().Delete(mock.Anything, newTokens.RefreshToken).Return(nil).Once()
	logoutBody, err := json.Marshal(dto.LogoutRequest{RefreshToken: newTokens.RefreshToken})
	require.NoError(t, err)

	reqLogout := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewBuffer(logoutBody))
	reqLogout.Header.Set("Content-Type", "application/json")
	wLogout := httptest.NewRecorder()
	router.ServeHTTP(wLogout, reqLogout)
	require.Equal(t, http.StatusOK, wLogout.Code)
}
