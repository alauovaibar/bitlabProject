package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/mocks"
	"bitlabProject/internal/model"
)

func newDiscardLogger() *logrus.Logger {
	log := logrus.New()
	log.SetLevel(logrus.FatalLevel)
	return log
}

func TestCourseService_Create(t *testing.T) {
	ctx := context.Background()
	req := &dto.CreateCourseRequest{
		Name:        "Systems Programming in Go",
		Description: "Low-level networking, memory layout, and concurrency in Go.",
	}

	t.Run("success", func(t *testing.T) {
		repo := new(mocks.MockCourseRepository)
		svc := NewCourseService(repo, newDiscardLogger())

		repo.On("Create", ctx, mock.MatchedBy(func(c *model.Course) bool {
			return c.Name == req.Name && c.Description == req.Description
		})).Run(func(args mock.Arguments) {
			c := args.Get(1).(*model.Course)
			c.ID = 10
			c.CreatedAt = time.Now()
		}).Return(nil)

		resp, err := svc.Create(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, uint(10), resp.ID)
		assert.Equal(t, req.Name, resp.Name)
		repo.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		repo := new(mocks.MockCourseRepository)
		svc := NewCourseService(repo, newDiscardLogger())

		dbErr := errors.New("connection lost")
		repo.On("Create", ctx, mock.AnythingOfType("*model.Course")).Return(dbErr)

		resp, err := svc.Create(ctx, req)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, dbErr)
		repo.AssertExpectations(t)
	})
}

func TestCourseService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("found with chapters", func(t *testing.T) {
		repo := new(mocks.MockCourseRepository)
		svc := NewCourseService(repo, newDiscardLogger())

		course := &model.Course{
			ID:          1,
			Name:        "Go Fundamentals",
			Description: "Core concepts of Go programming.",
			Chapters: []model.Chapter{
				{ID: 1, Name: "Syntax and Types", Order: 1, CourseID: 1},
			},
		}
		repo.On("GetByID", ctx, uint(1)).Return(course, nil)

		resp, err := svc.GetByID(ctx, 1)
		require.NoError(t, err)
		assert.Equal(t, uint(1), resp.ID)
		require.Len(t, resp.Chapters, 1)
		assert.Equal(t, "Syntax and Types", resp.Chapters[0].Name)
		repo.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		repo := new(mocks.MockCourseRepository)
		svc := NewCourseService(repo, newDiscardLogger())

		repo.On("GetByID", ctx, uint(999)).Return(nil, apperrors.ErrCourseNotFound)

		resp, err := svc.GetByID(ctx, 999)
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, apperrors.ErrCourseNotFound)
		repo.AssertExpectations(t)
	})
}

func TestCourseService_UpdateAndDelete(t *testing.T) {
	ctx := context.Background()

	t.Run("update success", func(t *testing.T) {
		repo := new(mocks.MockCourseRepository)
		svc := NewCourseService(repo, newDiscardLogger())

		req := &dto.UpdateCourseRequest{
			Name:        "Advanced Go Concurrency",
			Description: "Deep dive into channels, select, and synchronization primitives.",
		}
		repo.On("Update", ctx, mock.MatchedBy(func(c *model.Course) bool {
			return c.ID == 1 && c.Name == req.Name
		})).Return(nil)

		resp, err := svc.Update(ctx, 1, req)
		require.NoError(t, err)
		assert.Equal(t, req.Name, resp.Name)
		repo.AssertExpectations(t)
	})

	t.Run("delete not found", func(t *testing.T) {
		repo := new(mocks.MockCourseRepository)
		svc := NewCourseService(repo, newDiscardLogger())

		repo.On("Delete", ctx, uint(42)).Return(apperrors.ErrCourseNotFound)

		err := svc.Delete(ctx, 42)
		assert.ErrorIs(t, err, apperrors.ErrCourseNotFound)
		repo.AssertExpectations(t)
	})
}
