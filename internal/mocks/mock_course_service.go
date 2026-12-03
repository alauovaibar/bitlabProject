package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"bitlabProject/internal/dto"
)

type MockCourseService struct {
	mock.Mock
}

func (m *MockCourseService) Create(ctx context.Context, req *dto.CreateCourseRequest) (*dto.CourseResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.CourseResponse), args.Error(1)
}

func (m *MockCourseService) GetAll(ctx context.Context) ([]dto.CourseResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]dto.CourseResponse), args.Error(1)
}

func (m *MockCourseService) GetByID(ctx context.Context, id uint) (*dto.CourseResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.CourseResponse), args.Error(1)
}

func (m *MockCourseService) Update(ctx context.Context, id uint, req *dto.UpdateCourseRequest) (*dto.CourseResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.CourseResponse), args.Error(1)
}

func (m *MockCourseService) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
