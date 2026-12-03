package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/mocks"
	"bitlabProject/internal/model"
)

func TestLessonService_Create(t *testing.T) {
	ctx := context.Background()
	req := &dto.CreateLessonRequest{
		Name:        "Understanding Buffered Channels",
		Description: "Capacity, blocking behavior, and graceful closing.",
		Content:     "A buffered channel holds a fixed queue of elements before blocking the sender.",
		Order:       2,
		ChapterID:   3,
	}

	t.Run("success", func(t *testing.T) {
		lessonRepo := new(mocks.MockLessonRepository)
		chapterRepo := new(mocks.MockChapterRepository)
		svc := NewLessonService(lessonRepo, chapterRepo, newDiscardLogger())

		chapterRepo.On("ExistsByID", ctx, uint(3)).Return(true, nil)
		lessonRepo.On("Create", ctx, mock.AnythingOfType("*model.Lesson")).Run(func(args mock.Arguments) {
			l := args.Get(1).(*model.Lesson)
			l.ID = 14
		}).Return(nil)

		resp, err := svc.Create(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, uint(14), resp.ID)
		assert.Equal(t, req.Name, resp.Name)
		chapterRepo.AssertExpectations(t)
		lessonRepo.AssertExpectations(t)
	})

	t.Run("parent chapter not found", func(t *testing.T) {
		lessonRepo := new(mocks.MockLessonRepository)
		chapterRepo := new(mocks.MockChapterRepository)
		svc := NewLessonService(lessonRepo, chapterRepo, newDiscardLogger())

		chapterRepo.On("ExistsByID", ctx, uint(3)).Return(false, nil)

		resp, err := svc.Create(ctx, req)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, apperrors.ErrChapterNotFound)
		lessonRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})
}

func TestLessonService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		lessonRepo := new(mocks.MockLessonRepository)
		chapterRepo := new(mocks.MockChapterRepository)
		svc := NewLessonService(lessonRepo, chapterRepo, newDiscardLogger())

		lessonRepo.On("GetByID", ctx, uint(1)).Return(&model.Lesson{
			ID:        1,
			Name:      "Go Modules and Package Organization",
			Content:   "Packages group related Go source files.",
			Order:     1,
			ChapterID: 1,
		}, nil)

		resp, err := svc.GetByID(ctx, 1)
		require.NoError(t, err)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "Go Modules and Package Organization", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		lessonRepo := new(mocks.MockLessonRepository)
		chapterRepo := new(mocks.MockChapterRepository)
		svc := NewLessonService(lessonRepo, chapterRepo, newDiscardLogger())

		lessonRepo.On("GetByID", ctx, uint(404)).Return(nil, apperrors.ErrLessonNotFound)

		resp, err := svc.GetByID(ctx, 404)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, apperrors.ErrLessonNotFound)
	})
}
