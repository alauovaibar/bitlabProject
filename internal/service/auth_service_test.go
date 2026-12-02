package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/mocks"
	"bitlabProject/internal/model"
	"bitlabProject/internal/service"
)

func newTestLogger() *logrus.Logger {
	log := logrus.New()
	log.SetLevel(logrus.DebugLevel)
	return log
}

func TestAuthService_Register(t *testing.T) {
	ctx := context.Background()
	jwtSecret := "test-secret-key-1234567890123456"

	t.Run("success", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		req := &dto.RegisterRequest{
			Username: "aibar",
			Email:    "aibar@example.com",
			Password: "strongpassword123",
		}

		userRepo.EXPECT().GetByEmail(ctx, req.Email).Return(nil, apperrors.ErrUserNotFound).Once()
		userRepo.EXPECT().GetByUsername(ctx, req.Username).Return(nil, apperrors.ErrUserNotFound).Once()
		userRepo.EXPECT().Create(ctx, mock.AnythingOfType("*model.User")).
			Run(func(_ context.Context, u *model.User) {
				u.ID = 1
				u.CreatedAt = time.Now().UTC()
				u.UpdatedAt = u.CreatedAt
			}).
			Return(nil).Once()

		resp, err := svc.Register(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, int64(1), resp.ID)
		assert.Equal(t, "aibar", resp.Username)
		assert.Equal(t, "aibar@example.com", resp.Email)
		assert.Equal(t, "user", resp.Role)
	})

	t.Run("duplicate email", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		req := &dto.RegisterRequest{
			Username: "aibar",
			Email:    "aibar@example.com",
			Password: "strongpassword123",
		}

		userRepo.EXPECT().GetByEmail(ctx, req.Email).Return(&model.User{ID: 1, Email: req.Email}, nil).Once()

		resp, err := svc.Register(ctx, req)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, apperrors.ErrUserAlreadyExists)
	})

	t.Run("duplicate username", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		req := &dto.RegisterRequest{
			Username: "aibar",
			Email:    "aibar@example.com",
			Password: "strongpassword123",
		}

		userRepo.EXPECT().GetByEmail(ctx, req.Email).Return(nil, apperrors.ErrUserNotFound).Once()
		userRepo.EXPECT().GetByUsername(ctx, req.Username).Return(&model.User{ID: 2, Username: req.Username}, nil).Once()

		resp, err := svc.Register(ctx, req)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, apperrors.ErrUserAlreadyExists)
	})

	t.Run("repository create error", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		req := &dto.RegisterRequest{
			Username: "aibar",
			Email:    "aibar@example.com",
			Password: "strongpassword123",
		}
		dbErr := errors.New("db connection failed")

		userRepo.EXPECT().GetByEmail(ctx, req.Email).Return(nil, apperrors.ErrUserNotFound).Once()
		userRepo.EXPECT().GetByUsername(ctx, req.Username).Return(nil, apperrors.ErrUserNotFound).Once()
		userRepo.EXPECT().Create(ctx, mock.AnythingOfType("*model.User")).Return(dbErr).Once()

		resp, err := svc.Register(ctx, req)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, dbErr)
	})
}

func TestAuthService_Login(t *testing.T) {
	ctx := context.Background()
	jwtSecret := "test-secret-key-1234567890123456"
	password := "strongpassword123"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)

	testUser := &model.User{
		ID:           10,
		Username:     "aibar",
		Email:        "aibar@example.com",
		PasswordHash: string(hash),
		Role:         "user",
	}

	t.Run("success", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		req := &dto.LoginRequest{
			Email:    "aibar@example.com",
			Password: password,
		}

		userRepo.EXPECT().GetByEmail(ctx, req.Email).Return(testUser, nil).Once()
		sessionRepo.EXPECT().Create(ctx, mock.AnythingOfType("*model.Session"), 24*time.Hour).Return(nil).Once()

		tokens, err := svc.Login(ctx, req, "127.0.0.1", "go-test")
		require.NoError(t, err)
		require.NotNil(t, tokens)
		assert.NotEmpty(t, tokens.AccessToken)
		assert.NotEmpty(t, tokens.RefreshToken)
		assert.Equal(t, "Bearer", tokens.TokenType)
		assert.Equal(t, int64(900), tokens.ExpiresIn)

		claims, err := svc.ValidateAccessToken(tokens.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, testUser.ID, claims.UserID)
		assert.Equal(t, testUser.Email, claims.Email)
		assert.Equal(t, testUser.Role, claims.Role)
	})

	t.Run("user not found returns invalid credentials", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		req := &dto.LoginRequest{
			Email:    "unknown@example.com",
			Password: password,
		}

		userRepo.EXPECT().GetByEmail(ctx, req.Email).Return(nil, apperrors.ErrUserNotFound).Once()

		tokens, err := svc.Login(ctx, req, "127.0.0.1", "go-test")
		assert.Nil(t, tokens)
		assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
	})

	t.Run("wrong password returns invalid credentials", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		req := &dto.LoginRequest{
			Email:    "aibar@example.com",
			Password: "wrongpassword",
		}

		userRepo.EXPECT().GetByEmail(ctx, req.Email).Return(testUser, nil).Once()

		tokens, err := svc.Login(ctx, req, "127.0.0.1", "go-test")
		assert.Nil(t, tokens)
		assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
	})

	t.Run("session create failure", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		req := &dto.LoginRequest{
			Email:    "aibar@example.com",
			Password: password,
		}

		userRepo.EXPECT().GetByEmail(ctx, req.Email).Return(testUser, nil).Once()
		sessionRepo.EXPECT().Create(ctx, mock.AnythingOfType("*model.Session"), 24*time.Hour).Return(errors.New("redis down")).Once()

		tokens, err := svc.Login(ctx, req, "127.0.0.1", "go-test")
		assert.Nil(t, tokens)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to save session")
	})
}

func TestAuthService_Refresh(t *testing.T) {
	ctx := context.Background()
	jwtSecret := "test-secret-key-1234567890123456"

	t.Run("success token rotation", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		oldToken := "old-refresh-token"
		session := &model.Session{
			UserID:       10,
			RefreshToken: oldToken,
			ExpiresAt:    time.Now().UTC().Add(1 * time.Hour),
		}
		user := &model.User{
			ID:       10,
			Username: "aibar",
			Email:    "aibar@example.com",
			Role:     "user",
		}

		sessionRepo.EXPECT().GetByToken(ctx, oldToken).Return(session, nil).Once()
		userRepo.EXPECT().GetByID(ctx, int64(10)).Return(user, nil).Once()
		sessionRepo.EXPECT().Delete(ctx, oldToken).Return(nil).Once()
		sessionRepo.EXPECT().Create(ctx, mock.AnythingOfType("*model.Session"), 24*time.Hour).Return(nil).Once()

		tokens, err := svc.Refresh(ctx, oldToken, "127.0.0.1", "go-test")
		require.NoError(t, err)
		require.NotNil(t, tokens)
		assert.NotEmpty(t, tokens.AccessToken)
		assert.NotEmpty(t, tokens.RefreshToken)
		assert.NotEqual(t, oldToken, tokens.RefreshToken)
	})

	t.Run("session not found", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		sessionRepo.EXPECT().GetByToken(ctx, "missing-token").Return(nil, apperrors.ErrSessionNotFound).Once()

		tokens, err := svc.Refresh(ctx, "missing-token", "127.0.0.1", "go-test")
		assert.Nil(t, tokens)
		assert.ErrorIs(t, err, apperrors.ErrSessionNotFound)
	})

	t.Run("session expired", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		expiredToken := "expired-refresh-token"
		session := &model.Session{
			UserID:       10,
			RefreshToken: expiredToken,
			ExpiresAt:    time.Now().UTC().Add(-1 * time.Minute),
		}

		sessionRepo.EXPECT().GetByToken(ctx, expiredToken).Return(session, nil).Once()
		sessionRepo.EXPECT().Delete(ctx, expiredToken).Return(nil).Once()

		tokens, err := svc.Refresh(ctx, expiredToken, "127.0.0.1", "go-test")
		assert.Nil(t, tokens)
		assert.ErrorIs(t, err, apperrors.ErrSessionNotFound)
	})
}

func TestAuthService_Logout(t *testing.T) {
	ctx := context.Background()
	jwtSecret := "test-secret-key-1234567890123456"

	t.Run("success", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		sessionRepo.EXPECT().Delete(ctx, "refresh-token").Return(nil).Once()

		err := svc.Logout(ctx, "refresh-token")
		assert.NoError(t, err)
	})

	t.Run("delete error", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		redisErr := errors.New("redis delete error")
		sessionRepo.EXPECT().Delete(ctx, "refresh-token").Return(redisErr).Once()

		err := svc.Logout(ctx, "refresh-token")
		assert.ErrorIs(t, err, redisErr)
	})
}

func TestAuthService_GetUserByID(t *testing.T) {
	ctx := context.Background()
	jwtSecret := "test-secret-key-1234567890123456"

	t.Run("success", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		now := time.Now().UTC()
		userRepo.EXPECT().GetByID(ctx, int64(5)).Return(&model.User{
			ID:        5,
			Username:  "aibar",
			Email:     "aibar@example.com",
			Role:      "admin",
			CreatedAt: now,
		}, nil).Once()

		resp, err := svc.GetUserByID(ctx, 5)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, int64(5), resp.ID)
		assert.Equal(t, "aibar", resp.Username)
		assert.Equal(t, "admin", resp.Role)
	})

	t.Run("not found", func(t *testing.T) {
		userRepo := mocks.NewMockUserRepository(t)
		sessionRepo := mocks.NewMockSessionRepository(t)
		svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

		userRepo.EXPECT().GetByID(ctx, int64(999)).Return(nil, apperrors.ErrUserNotFound).Once()

		resp, err := svc.GetUserByID(ctx, 999)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
	})
}

func TestAuthService_ValidateAccessToken(t *testing.T) {
	jwtSecret := "test-secret-key-1234567890123456"
	userRepo := mocks.NewMockUserRepository(t)
	sessionRepo := mocks.NewMockSessionRepository(t)
	svc := service.NewAuthService(userRepo, sessionRepo, newTestLogger(), jwtSecret, 15*time.Minute, 24*time.Hour)

	t.Run("invalid malformed token", func(t *testing.T) {
		claims, err := svc.ValidateAccessToken("not-a-jwt-token")
		assert.Nil(t, claims)
		assert.ErrorIs(t, err, apperrors.ErrInvalidToken)
	})

	t.Run("token signed with wrong secret", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, service.JWTClaims{
			UserID: 1,
			Email:  "aibar@example.com",
			Role:   "user",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		})
		signed, err := token.SignedString([]byte("wrong-secret"))
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(signed)
		assert.Nil(t, claims)
		assert.ErrorIs(t, err, apperrors.ErrInvalidToken)
	})

	t.Run("expired token", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, service.JWTClaims{
			UserID: 1,
			Email:  "aibar@example.com",
			Role:   "user",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			},
		})
		signed, err := token.SignedString([]byte(jwtSecret))
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(signed)
		assert.Nil(t, claims)
		assert.ErrorIs(t, err, apperrors.ErrInvalidToken)
	})
}
