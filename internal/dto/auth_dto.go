package dto

import "time"

// RegisterRequest represents the payload for user registration.
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50" example:"aibar"`
	Email    string `json:"email" binding:"required,email" example:"aibar@example.com"`
	Password string `json:"password" binding:"required,min=6,max=100" example:"strongpassword123"`
	Role     string `json:"role,omitempty" example:"user"`
}

// LoginRequest represents the payload for user authentication.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"aibar@example.com"`
	Password string `json:"password" binding:"required" example:"strongpassword123"`
}

// RefreshRequest represents the payload to renew access token.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"9f86d081884c7d659a2feaa0c55ad015"`
}

// LogoutRequest represents the payload to invalidate a refresh session.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"9f86d081884c7d659a2feaa0c55ad015"`
}

// TokenResponse represents the authentication tokens payload returned to client.
type TokenResponse struct {
	AccessToken  string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken string `json:"refresh_token" example:"9f86d081884c7d659a2feaa0c55ad015"`
	TokenType    string `json:"token_type" example:"Bearer"`
	ExpiresIn    int64  `json:"expires_in" example:"900"` // in seconds
}

// UserResponse represents the public user info returned to clients.
type UserResponse struct {
	ID        int64     `json:"id" example:"1"`
	Username  string    `json:"username" example:"aibar"`
	Email     string    `json:"email" example:"aibar@example.com"`
	Role      string    `json:"role" example:"user"`
	CreatedAt time.Time `json:"created_at" example:"2026-12-02T10:00:00Z"`
}

// ErrorResponse represents a structured error format.
type ErrorResponse struct {
	Status  int    `json:"status" example:"404"`
	Error   string `json:"error" example:"Not Found"`
	Message string `json:"message,omitempty" example:"User with given ID does not exist"`
}

// MessageResponse represents a simple status message payload.
type MessageResponse struct {
	Message string `json:"message" example:"logged out successfully"`
}

// HealthResponse represents the service health status payload.
type HealthResponse struct {
	Status  string `json:"status" example:"ok"`
	Service string `json:"service" example:"auth-service"`
}
