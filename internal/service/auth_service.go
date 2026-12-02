package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/model"
	"bitlabProject/internal/repository"
)

type AuthService interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (*dto.UserResponse, error)
	Login(ctx context.Context, req *dto.LoginRequest, clientIP, userAgent string) (*dto.TokenResponse, error)
	Refresh(ctx context.Context, refreshToken, clientIP, userAgent string) (*dto.TokenResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	GetUserByID(ctx context.Context, userID int64) (*dto.UserResponse, error)
	ValidateAccessToken(tokenStr string) (*JWTClaims, error)
}

type JWTClaims struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type authService struct {
	userRepo        repository.UserRepository
	sessionRepo     repository.SessionRepository
	log             *logrus.Logger
	jwtSecret       []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	log *logrus.Logger,
	jwtSecret string,
	accessTokenTTL time.Duration,
	refreshTokenTTL time.Duration,
) AuthService {
	if log == nil {
		log = logrus.New()
	}

	return &authService{
		userRepo:        userRepo,
		sessionRepo:     sessionRepo,
		log:             log,
		jwtSecret:       []byte(jwtSecret),
		accessTokenTTL:  accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
	}
}

func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.UserResponse, error) {
	entry := s.log.WithFields(logrus.Fields{
		"action":   "register",
		"username": req.Username,
		"email":    req.Email,
	})
	entry.Debug("Processing user registration")

	// Check if user already exists with email
	existing, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil && existing != nil {
		entry.Warn("Registration rejected: email already exists")
		return nil, apperrors.ErrUserAlreadyExists
	}
	if err != nil && !errors.Is(err, apperrors.ErrUserNotFound) {
		entry.WithError(err).Error("Failed to check existing email during registration")
		return nil, err
	}

	// Check if username is taken
	existingUsername, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err == nil && existingUsername != nil {
		entry.Warn("Registration rejected: username already exists")
		return nil, apperrors.ErrUserAlreadyExists
	}
	if err != nil && !errors.Is(err, apperrors.ErrUserNotFound) {
		entry.WithError(err).Error("Failed to check existing username during registration")
		return nil, err
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		entry.WithError(err).Error("Failed to hash password")
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	role := req.Role
	if role == "" {
		role = "user"
	}

	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Role:         role,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		entry.WithError(err).Error("Failed to persist new user in repository")
		return nil, err
	}

	entry.WithFields(logrus.Fields{
		"user_id": user.ID,
		"role":    user.Role,
	}).Info("User registered successfully")

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *authService) Login(ctx context.Context, req *dto.LoginRequest, clientIP, userAgent string) (*dto.TokenResponse, error) {
	entry := s.log.WithFields(logrus.Fields{
		"action":     "login",
		"email":      req.Email,
		"client_ip":  clientIP,
		"user_agent": userAgent,
	})
	entry.Debug("Processing login attempt")

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			entry.Warn("Login failed: user not found")
			return nil, apperrors.ErrInvalidCredentials
		}
		entry.WithError(err).Error("Failed to fetch user by email during login")
		return nil, err
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		entry.WithField("user_id", user.ID).Warn("Login failed: invalid password")
		return nil, apperrors.ErrInvalidCredentials
	}

	// Generate access token
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		entry.WithFields(logrus.Fields{
			"user_id": user.ID,
			"error":   err,
		}).Error("Failed to generate access token")
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := s.generateRefreshToken()
	if err != nil {
		entry.WithFields(logrus.Fields{
			"user_id": user.ID,
			"error":   err,
		}).Error("Failed to generate refresh token")
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Save session in redis
	session := &model.Session{
		UserID:       user.ID,
		RefreshToken: refreshToken,
		UserAgent:    userAgent,
		ClientIP:     clientIP,
		ExpiresAt:    time.Now().UTC().Add(s.refreshTokenTTL),
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.sessionRepo.Create(ctx, session, s.refreshTokenTTL); err != nil {
		entry.WithFields(logrus.Fields{
			"user_id": user.ID,
			"error":   err,
		}).Error("Failed to create session in Redis")
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	entry.WithFields(logrus.Fields{
		"user_id": user.ID,
		"role":    user.Role,
	}).Info("User logged in successfully")

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.accessTokenTTL.Seconds()),
	}, nil
}

func (s *authService) Refresh(ctx context.Context, refreshToken, clientIP, userAgent string) (*dto.TokenResponse, error) {
	entry := s.log.WithFields(logrus.Fields{
		"action":     "refresh",
		"client_ip":  clientIP,
		"user_agent": userAgent,
	})
	entry.Debug("Processing token refresh")

	session, err := s.sessionRepo.GetByToken(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, apperrors.ErrSessionNotFound) {
			entry.Warn("Refresh rejected: session not found")
		} else {
			entry.WithError(err).Error("Failed to fetch session from Redis")
		}
		return nil, err
	}

	if time.Now().UTC().After(session.ExpiresAt) {
		entry.WithField("user_id", session.UserID).Warn("Refresh rejected: session expired")
		_ = s.sessionRepo.Delete(ctx, refreshToken)
		return nil, apperrors.ErrSessionNotFound
	}

	user, err := s.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		entry.WithFields(logrus.Fields{
			"user_id": session.UserID,
			"error":   err,
		}).Error("Failed to fetch user during token refresh")
		return nil, err
	}

	// Invalidate old token
	_ = s.sessionRepo.Delete(ctx, refreshToken)

	// Issue new tokens (rotation)
	newAccessToken, err := s.generateAccessToken(user)
	if err != nil {
		entry.WithFields(logrus.Fields{
			"user_id": user.ID,
			"error":   err,
		}).Error("Failed to generate new access token during refresh")
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	newRefreshToken, err := s.generateRefreshToken()
	if err != nil {
		entry.WithFields(logrus.Fields{
			"user_id": user.ID,
			"error":   err,
		}).Error("Failed to generate new refresh token during refresh")
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	newSession := &model.Session{
		UserID:       user.ID,
		RefreshToken: newRefreshToken,
		UserAgent:    userAgent,
		ClientIP:     clientIP,
		ExpiresAt:    time.Now().UTC().Add(s.refreshTokenTTL),
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.sessionRepo.Create(ctx, newSession, s.refreshTokenTTL); err != nil {
		entry.WithFields(logrus.Fields{
			"user_id": user.ID,
			"error":   err,
		}).Error("Failed to store rotated session in Redis")
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	entry.WithField("user_id", user.ID).Info("Tokens refreshed and rotated successfully")

	return &dto.TokenResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.accessTokenTTL.Seconds()),
	}, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	entry := s.log.WithField("action", "logout")
	entry.Debug("Processing user logout")

	if err := s.sessionRepo.Delete(ctx, refreshToken); err != nil {
		entry.WithError(err).Error("Failed to delete session during logout")
		return err
	}

	entry.Info("User logged out and session invalidated")
	return nil
}

func (s *authService) GetUserByID(ctx context.Context, userID int64) (*dto.UserResponse, error) {
	entry := s.log.WithFields(logrus.Fields{
		"action":  "get_user_by_id",
		"user_id": userID,
	})
	entry.Debug("Fetching user profile by ID")

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			entry.Warn("User not found")
		} else {
			entry.WithError(err).Error("Failed to fetch user from repository")
		}
		return nil, err
	}

	entry.Debug("User profile fetched successfully")

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *authService) ValidateAccessToken(tokenStr string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		s.log.WithFields(logrus.Fields{
			"action": "validate_access_token",
			"error":  err,
		}).Warn("Invalid or expired access token")
		return nil, apperrors.ErrInvalidToken
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		s.log.WithField("action", "validate_access_token").Warn("Failed to cast JWT claims")
		return nil, apperrors.ErrInvalidToken
	}

	s.log.WithFields(logrus.Fields{
		"action":  "validate_access_token",
		"user_id": claims.UserID,
		"role":    claims.Role,
	}).Debug("Access token validated")

	return claims, nil
}

func (s *authService) generateAccessToken(user *model.User) (string, error) {
	now := time.Now().UTC()
	claims := JWTClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", user.ID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *authService) generateRefreshToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
