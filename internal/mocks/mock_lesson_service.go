package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"bitlabProject/internal/dto"
)

type MockLessonService struct {
	mock.Mock
}

func (m *MockLessonService) Create(ctx context.Context, req *dto.CreateLessonRequest) (*dto.LessonResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.LessonResponse), args.Error(1)
}

func (m *MockLessonService) GetAll(ctx context.Context) ([]dto.LessonResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]dto.LessonResponse), args.Error(1)
}

func (m *MockLessonService) GetByChapterID(ctx context.Context, chapterID uint) ([]dto.LessonResponse, error) {
	args := m.Called(ctx, chapterID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]dto.LessonResponse), args.Error(1)
}

func (m *MockLessonService) GetByID(ctx context.Context, id uint) (*dto.LessonResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.LessonResponse), args.Error(1)
}

func (m *MockLessonService) Update(ctx context.Context, id uint, req *dto.UpdateLessonRequest) (*dto.LessonResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.LessonResponse), args.Error(1)
}

func (m *MockLessonService) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
