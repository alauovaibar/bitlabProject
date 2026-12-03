package service

import (
	"context"

	"github.com/sirupsen/logrus"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/model"
	"bitlabProject/internal/repository"
)

// LessonService defines business operations for managing lessons.
type LessonService interface {
	Create(ctx context.Context, req *dto.CreateLessonRequest) (*dto.LessonResponse, error)
	GetAll(ctx context.Context) ([]dto.LessonResponse, error)
	GetByChapterID(ctx context.Context, chapterID uint) ([]dto.LessonResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.LessonResponse, error)
	Update(ctx context.Context, id uint, req *dto.UpdateLessonRequest) (*dto.LessonResponse, error)
	Delete(ctx context.Context, id uint) error
}

type lessonService struct {
	lessonRepo  repository.LessonRepository
	chapterRepo repository.ChapterRepository
	log         *logrus.Logger
}

// NewLessonService creates a new LessonService instance.
func NewLessonService(
	lessonRepo repository.LessonRepository,
	chapterRepo repository.ChapterRepository,
	log *logrus.Logger,
) LessonService {
	if log == nil {
		log = logrus.New()
	}
	return &lessonService{
		lessonRepo:  lessonRepo,
		chapterRepo: chapterRepo,
		log:         log,
	}
}

func (s *lessonService) Create(ctx context.Context, req *dto.CreateLessonRequest) (*dto.LessonResponse, error) {
	exists, err := s.chapterRepo.ExistsByID(ctx, req.ChapterID)
	if err != nil {
		s.log.WithError(err).Error("Failed to verify parent chapter existence")
		return nil, err
	}
	if !exists {
		s.log.WithField("chapter_id", req.ChapterID).Warn("Cannot create lesson: parent chapter not found")
		return nil, apperrors.ErrChapterNotFound
	}

	lesson := &model.Lesson{
		Name:        req.Name,
		Description: req.Description,
		Content:     req.Content,
		Order:       req.Order,
		ChapterID:   req.ChapterID,
	}

	if err := s.lessonRepo.Create(ctx, lesson); err != nil {
		s.log.WithError(err).Error("Failed to create lesson in repository")
		return nil, err
	}

	s.log.WithFields(logrus.Fields{
		"action":     "lesson_created",
		"lesson_id":  lesson.ID,
		"chapter_id": lesson.ChapterID,
	}).Info("Lesson created successfully")

	resp := dto.ToLessonResponse(lesson)
	return &resp, nil
}

func (s *lessonService) GetAll(ctx context.Context) ([]dto.LessonResponse, error) {
	lessons, err := s.lessonRepo.GetAll(ctx)
	if err != nil {
		s.log.WithError(err).Error("Failed to list lessons")
		return nil, err
	}

	result := make([]dto.LessonResponse, 0, len(lessons))
	for i := range lessons {
		result = append(result, dto.ToLessonResponse(&lessons[i]))
	}
	return result, nil
}

func (s *lessonService) GetByChapterID(ctx context.Context, chapterID uint) ([]dto.LessonResponse, error) {
	exists, err := s.chapterRepo.ExistsByID(ctx, chapterID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperrors.ErrChapterNotFound
	}

	lessons, err := s.lessonRepo.GetByChapterID(ctx, chapterID)
	if err != nil {
		s.log.WithError(err).Error("Failed to list lessons by chapter ID")
		return nil, err
	}

	result := make([]dto.LessonResponse, 0, len(lessons))
	for i := range lessons {
		result = append(result, dto.ToLessonResponse(&lessons[i]))
	}
	return result, nil
}

func (s *lessonService) GetByID(ctx context.Context, id uint) (*dto.LessonResponse, error) {
	lesson, err := s.lessonRepo.GetByID(ctx, id)
	if err != nil {
		s.log.WithFields(logrus.Fields{
			"lesson_id": id,
			"error":     err,
		}).Warn("Failed to fetch lesson by ID")
		return nil, err
	}

	resp := dto.ToLessonResponse(lesson)
	return &resp, nil
}

func (s *lessonService) Update(ctx context.Context, id uint, req *dto.UpdateLessonRequest) (*dto.LessonResponse, error) {
	exists, err := s.chapterRepo.ExistsByID(ctx, req.ChapterID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperrors.ErrChapterNotFound
	}

	lesson := &model.Lesson{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Content:     req.Content,
		Order:       req.Order,
		ChapterID:   req.ChapterID,
	}

	if err := s.lessonRepo.Update(ctx, lesson); err != nil {
		s.log.WithFields(logrus.Fields{
			"lesson_id": id,
			"error":     err,
		}).Warn("Failed to update lesson")
		return nil, err
	}

	s.log.WithField("lesson_id", id).Info("Lesson updated successfully")
	resp := dto.ToLessonResponse(lesson)
	return &resp, nil
}

func (s *lessonService) Delete(ctx context.Context, id uint) error {
	if err := s.lessonRepo.Delete(ctx, id); err != nil {
		s.log.WithFields(logrus.Fields{
			"lesson_id": id,
			"error":     err,
		}).Warn("Failed to delete lesson")
		return err
	}

	s.log.WithField("lesson_id", id).Info("Lesson deleted successfully")
	return nil
}
