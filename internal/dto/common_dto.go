package dto

// ErrorResponse represents a uniform structured HTTP error payload.
type ErrorResponse struct {
	Status  int    `json:"status" example:"404"`
	Error   string `json:"error" example:"Not Found"`
	Message string `json:"message,omitempty" example:"course not found"`
}

// MessageResponse represents a simple status message payload.
type MessageResponse struct {
	Message string `json:"message" example:"resource deleted successfully"`
}

// HealthResponse represents the service health status payload.
type HealthResponse struct {
	Status  string `json:"status" example:"ok"`
	Service string `json:"service" example:"main-service"`
}
