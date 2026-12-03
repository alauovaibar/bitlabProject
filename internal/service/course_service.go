package service

import (
	"context"

	"github.com/sirupsen/logrus"

	"bitlabProject/internal/dto"
	"bitlabProject/internal/model"
	"bitlabProject/internal/repository"
)

// CourseService defines business operations for managing courses.
type CourseService interface {
	Create(ctx context.Context, req *dto.CreateCourseRequest) (*dto.CourseResponse, error)
	GetAll(ctx context.Context) ([]dto.CourseResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.CourseResponse, error)
	Update(ctx context.Context, id uint, req *dto.UpdateCourseRequest) (*dto.CourseResponse, error)
	Delete(ctx context.Context, id uint) error
}

type courseService struct {
	courseRepo repository.CourseRepository
	log        *logrus.Logger
}

// NewCourseService creates a new CourseService instance.
func NewCourseService(courseRepo repository.CourseRepository, log *logrus.Logger) CourseService {
	if log == nil {
		log = logrus.New()
	}
	return &courseService{
		courseRepo: courseRepo,
		log:        log,
	}
}

func (s *courseService) Create(ctx context.Context, req *dto.CreateCourseRequest) (*dto.CourseResponse, error) {
	course := &model.Course{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.courseRepo.Create(ctx, course); err != nil {
		s.log.WithError(err).Error("Failed to create course in repository")
		return nil, err
	}

	s.log.WithFields(logrus.Fields{
		"action":    "course_created",
		"course_id": course.ID,
		"name":      course.Name,
	}).Info("Course created successfully")

	resp := dto.ToCourseResponse(course)
	return &resp, nil
}

func (s *courseService) GetAll(ctx context.Context) ([]dto.CourseResponse, error) {
	courses, err := s.courseRepo.GetAll(ctx)
	if err != nil {
		s.log.WithError(err).Error("Failed to list courses")
		return nil, err
	}

	result := make([]dto.CourseResponse, 0, len(courses))
	for i := range courses {
		result = append(result, dto.ToCourseResponse(&courses[i]))
	}

	s.log.WithField("count", len(result)).Debug("Listed courses")
	return result, nil
}

func (s *courseService) GetByID(ctx context.Context, id uint) (*dto.CourseResponse, error) {
	course, err := s.courseRepo.GetByID(ctx, id)
	if err != nil {
		s.log.WithFields(logrus.Fields{
			"course_id": id,
			"error":     err,
		}).Warn("Failed to fetch course by ID")
		return nil, err
	}

	resp := dto.ToCourseResponse(course)
	return &resp, nil
}

func (s *courseService) Update(ctx context.Context, id uint, req *dto.UpdateCourseRequest) (*dto.CourseResponse, error) {
	course := &model.Course{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.courseRepo.Update(ctx, course); err != nil {
		s.log.WithFields(logrus.Fields{
			"course_id": id,
			"error":     err,
		}).Warn("Failed to update course")
		return nil, err
	}

	s.log.WithField("course_id", id).Info("Course updated successfully")
	resp := dto.ToCourseResponse(course)
	return &resp, nil
}

func (s *courseService) Delete(ctx context.Context, id uint) error {
	if err := s.courseRepo.Delete(ctx, id); err != nil {
		s.log.WithFields(logrus.Fields{
			"course_id": id,
			"error":     err,
		}).Warn("Failed to delete course")
		return err
	}

	s.log.WithField("course_id", id).Info("Course deleted successfully")
	return nil
}
