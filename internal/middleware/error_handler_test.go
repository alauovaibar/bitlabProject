package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
)

func newTestRouter(h gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := logrus.New()
	log.SetOutput(io.Discard)

	r := gin.New()
	r.Use(RecoveryAndErrorHandler(log))
	r.GET("/test", h)
	return r
}

func doRequest(t *testing.T, r *gin.Engine) (int, dto.ErrorResponse) {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	var body dto.ErrorResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return w.Code, body
}

func TestErrorHandler_MapsErrorsFromContext(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "bad request app error keeps message",
			err:         apperrors.NewBadRequestError("invalid id parameter", nil),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid id parameter",
		},
		{
			name:        "not found app error keeps message",
			err:         apperrors.NewNotFoundError("course not found", nil),
			wantStatus:  http.StatusNotFound,
			wantMessage: "course not found",
		},
		{
			name:        "sentinel course not found",
			err:         apperrors.ErrCourseNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "course not found",
		},
		{
			name:        "wrapped sentinel lesson not found",
			err:         fmt.Errorf("service: %w", apperrors.ErrLessonNotFound),
			wantStatus:  http.StatusNotFound,
			wantMessage: "service: lesson not found",
		},
		{
			name:        "sentinel invalid input",
			err:         apperrors.ErrInvalidInput,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid input",
		},
		{
			name:        "raw database error is hidden",
			err:         errors.New(`pq: relation "courses" does not exist`),
			wantStatus:  http.StatusInternalServerError,
			wantMessage: internalErrorMessage,
		},
		{
			name:        "internal app error details are hidden",
			err:         apperrors.NewInternalError("failed to query postgres at 10.0.0.5", errors.New("connection refused")),
			wantStatus:  http.StatusInternalServerError,
			wantMessage: internalErrorMessage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newTestRouter(func(c *gin.Context) {
				_ = c.Error(tt.err)
			})

			status, body := doRequest(t, r)

			assert.Equal(t, tt.wantStatus, status)
			assert.Equal(t, tt.wantStatus, body.Status)
			assert.Equal(t, http.StatusText(tt.wantStatus), body.Error)
			assert.Equal(t, tt.wantMessage, body.Message)
		})
	}
}

func TestErrorHandler_RecoversFromPanic(t *testing.T) {
	r := newTestRouter(func(c *gin.Context) {
		panic("secret internal state")
	})

	status, body := doRequest(t, r)

	assert.Equal(t, http.StatusInternalServerError, status)
	assert.Equal(t, internalErrorMessage, body.Message)
	assert.NotContains(t, body.Message, "secret")
}

func TestErrorHandler_DoesNotOverrideWrittenResponse(t *testing.T) {
	r := newTestRouter(func(c *gin.Context) {
		c.JSON(http.StatusOK, dto.ErrorResponse{Status: http.StatusOK, Message: "ok"})
		_ = c.Error(errors.New("late error"))
	})

	status, body := doRequest(t, r)

	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "ok", body.Message)
}
