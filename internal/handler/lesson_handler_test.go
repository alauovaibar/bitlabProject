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

func TestLessonHandler_Endpoints(t *testing.T) {
	t.Run("create lesson 201", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockLessonService)
		h := NewLessonHandler(svc, log)
		r.POST("/api/v1/lessons", h.Create)

		reqBody := dto.CreateLessonRequest{
			Name:        "Goroutines and WaitGroups",
			Description: "Coordinating concurrent execution in Go.",
			Content:     "Use sync.WaitGroup to wait for a collection of goroutines to finish.",
			Order:       1,
			ChapterID:   2,
		}
		svc.On("Create", mock.Anything, &reqBody).Return(&dto.LessonResponse{
			ID:        20,
			Name:      reqBody.Name,
			Content:   reqBody.Content,
			Order:     1,
			ChapterID: 2,
		}, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/lessons", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		svc.AssertExpectations(t)
	})

	t.Run("get lesson by id 404 via middleware", func(t *testing.T) {
		r, log := setupTestRouter()
		svc := new(mocks.MockLessonService)
		h := NewLessonHandler(svc, log)
		r.GET("/api/v1/lessons/:id", h.GetByID)

		svc.On("GetByID", mock.Anything, uint(500)).Return(nil, apperrors.ErrLessonNotFound)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/lessons/500", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		var errResp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errResp))
		assert.Equal(t, http.StatusNotFound, errResp.Status)
		assert.Equal(t, "lesson not found", errResp.Message)
	})

	t.Run("debug panic returns 500 via middleware", func(t *testing.T) {
		r, log := setupTestRouter()
		sysHandler := NewSystemHandler(log)
		r.GET("/api/v1/debug/panic-500", sysHandler.TriggerPanic500)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/debug/panic-500", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var errResp dto.ErrorResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errResp))
		assert.Equal(t, http.StatusInternalServerError, errResp.Status)
	})
}
