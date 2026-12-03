package apperrors

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrCourseNotFound      = errors.New("course not found")
	ErrChapterNotFound     = errors.New("chapter not found")
	ErrLessonNotFound      = errors.New("lesson not found")
	ErrInvalidInput        = errors.New("invalid input")
	ErrInternalServerError = errors.New("internal server error")
)

// AppError represents a structured application error with an HTTP status code.
type AppError struct {
	Status  int    `json:"status"`
	Title   string `json:"error"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a custom AppError with the given HTTP status, title, message, and cause.
func NewAppError(status int, message string, err error) *AppError {
	title := http.StatusText(status)
	if title == "" {
		title = "Error"
	}
	return &AppError{
		Status:  status,
		Title:   title,
		Message: message,
		Err:     err,
	}
}

// NewBadRequestError creates a 400 Bad Request AppError.
func NewBadRequestError(message string, err error) *AppError {
	return NewAppError(http.StatusBadRequest, message, err)
}

// NewNotFoundError creates a 404 Not Found AppError.
func NewNotFoundError(message string, err error) *AppError {
	return NewAppError(http.StatusNotFound, message, err)
}

// NewInternalError creates a 500 Internal Server Error AppError.
func NewInternalError(message string, err error) *AppError {
	return NewAppError(http.StatusInternalServerError, message, err)
}
