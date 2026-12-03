package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"bitlabProject/internal/dto"
)

type MockChapterService struct {
	mock.Mock
}

func (m *MockChapterService) Create(ctx context.Context, req *dto.CreateChapterRequest) (*dto.ChapterResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ChapterResponse), args.Error(1)
}

func (m *MockChapterService) GetAll(ctx context.Context) ([]dto.ChapterResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]dto.ChapterResponse), args.Error(1)
}

func (m *MockChapterService) GetByCourseID(ctx context.Context, courseID uint) ([]dto.ChapterResponse, error) {
	args := m.Called(ctx, courseID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]dto.ChapterResponse), args.Error(1)
}

func (m *MockChapterService) GetByID(ctx context.Context, id uint) (*dto.ChapterResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ChapterResponse), args.Error(1)
}

func (m *MockChapterService) Update(ctx context.Context, id uint, req *dto.UpdateChapterRequest) (*dto.ChapterResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ChapterResponse), args.Error(1)
}

func (m *MockChapterService) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
