package service

import (
	"context"

	"github.com/sirupsen/logrus"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/model"
	"bitlabProject/internal/repository"
)

// ChapterService defines business operations for managing chapters.
type ChapterService interface {
	Create(ctx context.Context, req *dto.CreateChapterRequest) (*dto.ChapterResponse, error)
	GetAll(ctx context.Context) ([]dto.ChapterResponse, error)
	GetByCourseID(ctx context.Context, courseID uint) ([]dto.ChapterResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.ChapterResponse, error)
	Update(ctx context.Context, id uint, req *dto.UpdateChapterRequest) (*dto.ChapterResponse, error)
	Delete(ctx context.Context, id uint) error
}

type chapterService struct {
	chapterRepo repository.ChapterRepository
	courseRepo  repository.CourseRepository
	log         *logrus.Logger
}

// NewChapterService creates a new ChapterService instance.
func NewChapterService(
	chapterRepo repository.ChapterRepository,
	courseRepo repository.CourseRepository,
	log *logrus.Logger,
) ChapterService {
	if log == nil {
		log = logrus.New()
	}
	return &chapterService{
		chapterRepo: chapterRepo,
		courseRepo:  courseRepo,
		log:         log,
	}
}

func (s *chapterService) Create(ctx context.Context, req *dto.CreateChapterRequest) (*dto.ChapterResponse, error) {
	exists, err := s.courseRepo.ExistsByID(ctx, req.CourseID)
	if err != nil {
		s.log.WithError(err).Error("Failed to verify parent course existence")
		return nil, err
	}
	if !exists {
		s.log.WithField("course_id", req.CourseID).Warn("Cannot create chapter: parent course not found")
		return nil, apperrors.ErrCourseNotFound
	}

	chapter := &model.Chapter{
		Name:        req.Name,
		Description: req.Description,
		Order:       req.Order,
		CourseID:    req.CourseID,
	}

	if err := s.chapterRepo.Create(ctx, chapter); err != nil {
		s.log.WithError(err).Error("Failed to create chapter in repository")
		return nil, err
	}

	s.log.WithFields(logrus.Fields{
		"action":     "chapter_created",
		"chapter_id": chapter.ID,
		"course_id":  chapter.CourseID,
	}).Info("Chapter created successfully")

	resp := dto.ToChapterResponse(chapter)
	return &resp, nil
}

func (s *chapterService) GetAll(ctx context.Context) ([]dto.ChapterResponse, error) {
	chapters, err := s.chapterRepo.GetAll(ctx)
	if err != nil {
		s.log.WithError(err).Error("Failed to list chapters")
		return nil, err
	}

	result := make([]dto.ChapterResponse, 0, len(chapters))
	for i := range chapters {
		result = append(result, dto.ToChapterResponse(&chapters[i]))
	}
	return result, nil
}

func (s *chapterService) GetByCourseID(ctx context.Context, courseID uint) ([]dto.ChapterResponse, error) {
	exists, err := s.courseRepo.ExistsByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperrors.ErrCourseNotFound
	}

	chapters, err := s.chapterRepo.GetByCourseID(ctx, courseID)
	if err != nil {
		s.log.WithError(err).Error("Failed to list chapters by course ID")
		return nil, err
	}

	result := make([]dto.ChapterResponse, 0, len(chapters))
	for i := range chapters {
		result = append(result, dto.ToChapterResponse(&chapters[i]))
	}
	return result, nil
}

func (s *chapterService) GetByID(ctx context.Context, id uint) (*dto.ChapterResponse, error) {
	chapter, err := s.chapterRepo.GetByID(ctx, id)
	if err != nil {
		s.log.WithFields(logrus.Fields{
			"chapter_id": id,
			"error":      err,
		}).Warn("Failed to fetch chapter by ID")
		return nil, err
	}

	resp := dto.ToChapterResponse(chapter)
	return &resp, nil
}

func (s *chapterService) Update(ctx context.Context, id uint, req *dto.UpdateChapterRequest) (*dto.ChapterResponse, error) {
	exists, err := s.courseRepo.ExistsByID(ctx, req.CourseID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperrors.ErrCourseNotFound
	}

	chapter := &model.Chapter{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Order:       req.Order,
		CourseID:    req.CourseID,
	}

	if err := s.chapterRepo.Update(ctx, chapter); err != nil {
		s.log.WithFields(logrus.Fields{
			"chapter_id": id,
			"error":      err,
		}).Warn("Failed to update chapter")
		return nil, err
	}

	s.log.WithField("chapter_id", id).Info("Chapter updated successfully")
	resp := dto.ToChapterResponse(chapter)
	return &resp, nil
}

func (s *chapterService) Delete(ctx context.Context, id uint) error {
	if err := s.chapterRepo.Delete(ctx, id); err != nil {
		s.log.WithFields(logrus.Fields{
			"chapter_id": id,
			"error":      err,
		}).Warn("Failed to delete chapter")
		return err
	}

	s.log.WithField("chapter_id", id).Info("Chapter deleted successfully")
	return nil
}
