package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/mocks"
)

func TestChapterHandler_Endpoints(t *testing.T) {
	t.Run("create chapter 201", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockChapterService)
		h := NewChapterHandler(svc, log)
		r.POST("/api/v1/chapters", h.Create)

		reqBody := dto.CreateChapterRequest{
			Name:        "Query Optimization",
			Description: "Understanding planner cost estimates and index scans.",
			Order:       1,
			CourseID:    2,
		}
		svc.On("Create", mock.Anything, &reqBody).Return(&dto.ChapterResponse{
			ID:       11,
			Name:     reqBody.Name,
			Order:    1,
			CourseID: 2,
		}, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/chapters", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		svc.AssertExpectations(t)
	})

	t.Run("get chapters by course 404 when course missing", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockChapterService)
		h := NewChapterHandler(svc, log)
		r.GET("/api/v1/courses/:id/chapters", h.GetByCourseID)

		svc.On("GetByCourseID", mock.Anything, uint(99)).Return(nil, apperrors.ErrCourseNotFound)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/courses/99/chapters", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var errResp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errResp))
		assert.Equal(t, "course not found", errResp.Message)
	})

	t.Run("delete chapter 200", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockChapterService)
		h := NewChapterHandler(svc, log)
		r.DELETE("/api/v1/chapters/:id", h.Delete)

		svc.On("Delete", mock.Anything, uint(4)).Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/chapters/4", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		svc.AssertExpectations(t)
	})
}
