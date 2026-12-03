package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/middleware"
	"bitlabProject/internal/mocks"
)

func setupTestRouter() (*gin.Engine, *logrus.Logger) {
	gin.SetMode(gin.TestMode)
	log := logrus.New()
	log.SetLevel(logrus.FatalLevel)
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(middleware.RecoveryAndErrorHandler(log))
	r.NoRoute(middleware.NoRouteHandler(log))
	r.NoMethod(middleware.NoMethodHandler(log))
	return r, log
}

func TestCourseHandler_Create(t *testing.T) {
	t.Run("created 201", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockCourseService)
		h := NewCourseHandler(svc, log)
		r.POST("/api/v1/courses", h.Create)

		reqBody := dto.CreateCourseRequest{
			Name:        "Distributed Systems",
			Description: "Consensus algorithms and fault tolerance in distributed clusters.",
		}
		svc.On("Create", mock.Anything, &reqBody).Return(&dto.CourseResponse{
			ID:          1,
			Name:        reqBody.Name,
			Description: reqBody.Description,
		}, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/courses", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		var resp dto.CourseResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, uint(1), resp.ID)
		svc.AssertExpectations(t)
	})

	t.Run("validation error handled via middleware 400", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockCourseService)
		h := NewCourseHandler(svc, log)
		r.POST("/api/v1/courses", h.Create)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/courses", bytes.NewBufferString(`{"name":"Go"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var errResp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errResp))
		assert.Equal(t, http.StatusBadRequest, errResp.Status)
		assert.Equal(t, "Bad Request", errResp.Error)
		svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})
}

func TestCourseHandler_GetByID_ErrorsViaMiddleware(t *testing.T) {
	t.Run("invalid id 400", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockCourseService)
		h := NewCourseHandler(svc, log)
		r.GET("/api/v1/courses/:id", h.GetByID)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/courses/abc", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var errResp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errResp))
		assert.Equal(t, http.StatusBadRequest, errResp.Status)
	})

	t.Run("not found 404", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockCourseService)
		h := NewCourseHandler(svc, log)
		r.GET("/api/v1/courses/:id", h.GetByID)

		svc.On("GetByID", mock.Anything, uint(77)).Return(nil, apperrors.ErrCourseNotFound)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/courses/77", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var errResp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errResp))
		assert.Equal(t, http.StatusNotFound, errResp.Status)
		assert.Equal(t, "Not Found", errResp.Error)
		assert.Equal(t, "course not found", errResp.Message)
		svc.AssertExpectations(t)
	})

	t.Run("internal error 500", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockCourseService)
		h := NewCourseHandler(svc, log)
		r.GET("/api/v1/courses/:id", h.GetByID)

		svc.On("GetByID", mock.Anything, uint(1)).Return(nil, errors.New("unexpected database failure"))

		req := httptest.NewRequest(http.MethodGet, "/api/v1/courses/1", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var errResp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errResp))
		assert.Equal(t, http.StatusInternalServerError, errResp.Status)
		assert.Equal(t, "Internal Server Error", errResp.Error)
	})
}
