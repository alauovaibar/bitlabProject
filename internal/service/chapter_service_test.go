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

func TestChapterService_Create(t *testing.T) {
	ctx := context.Background()
	req := &dto.CreateChapterRequest{
		Name:        "Concurrency Primitives",
		Description: "Mutexes, atomic operations, and channels.",
		Order:       1,
		CourseID:    1,
	}

	t.Run("success", func(t *testing.T) {
		chapterRepo := new(mocks.MockChapterRepository)
		courseRepo := new(mocks.MockCourseRepository)
		svc := NewChapterService(chapterRepo, courseRepo, newDiscardLogger())

		courseRepo.On("ExistsByID", ctx, uint(1)).Return(true, nil)
		chapterRepo.On("Create", ctx, mock.AnythingOfType("*model.Chapter")).Run(func(args mock.Arguments) {
			ch := args.Get(1).(*model.Chapter)
			ch.ID = 5
		}).Return(nil)

		resp, err := svc.Create(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, uint(5), resp.ID)
		assert.Equal(t, req.CourseID, resp.CourseID)
		courseRepo.AssertExpectations(t)
		chapterRepo.AssertExpectations(t)
	})

	t.Run("parent course missing", func(t *testing.T) {
		chapterRepo := new(mocks.MockChapterRepository)
		courseRepo := new(mocks.MockCourseRepository)
		svc := NewChapterService(chapterRepo, courseRepo, newDiscardLogger())

		courseRepo.On("ExistsByID", ctx, uint(1)).Return(false, nil)

		resp, err := svc.Create(ctx, req)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, apperrors.ErrCourseNotFound)
		courseRepo.AssertExpectations(t)
		chapterRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})
}

func TestChapterService_GetByCourseID(t *testing.T) {
	ctx := context.Background()

	t.Run("course exists", func(t *testing.T) {
		chapterRepo := new(mocks.MockChapterRepository)
		courseRepo := new(mocks.MockCourseRepository)
		svc := NewChapterService(chapterRepo, courseRepo, newDiscardLogger())

		courseRepo.On("ExistsByID", ctx, uint(2)).Return(true, nil)
		chapterRepo.On("GetByCourseID", ctx, uint(2)).Return([]model.Chapter{
			{ID: 3, Name: "Indexing Strategies", Order: 1, CourseID: 2},
		}, nil)

		chapters, err := svc.GetByCourseID(ctx, 2)
		require.NoError(t, err)
		require.Len(t, chapters, 1)
		assert.Equal(t, "Indexing Strategies", chapters[0].Name)
	})

	t.Run("course not found", func(t *testing.T) {
		chapterRepo := new(mocks.MockChapterRepository)
		courseRepo := new(mocks.MockCourseRepository)
		svc := NewChapterService(chapterRepo, courseRepo, newDiscardLogger())

		courseRepo.On("ExistsByID", ctx, uint(99)).Return(false, nil)

		chapters, err := svc.GetByCourseID(ctx, 99)
		assert.Nil(t, chapters)
		assert.ErrorIs(t, err, apperrors.ErrCourseNotFound)
	})
}
