package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/model"
)

// ChapterRepository defines persistence operations for Chapter entities.
type ChapterRepository interface {
	Create(ctx context.Context, chapter *model.Chapter) error
	GetAll(ctx context.Context) ([]model.Chapter, error)
	GetByCourseID(ctx context.Context, courseID uint) ([]model.Chapter, error)
	GetByID(ctx context.Context, id uint) (*model.Chapter, error)
	Update(ctx context.Context, chapter *model.Chapter) error
	Delete(ctx context.Context, id uint) error
	ExistsByID(ctx context.Context, id uint) (bool, error)
}

type gormChapterRepository struct {
	db *gorm.DB
}

// NewChapterRepository creates a GORM-backed ChapterRepository.
func NewChapterRepository(db *gorm.DB) ChapterRepository {
	return &gormChapterRepository{db: db}
}

func (r *gormChapterRepository) Create(ctx context.Context, chapter *model.Chapter) error {
	if err := r.db.WithContext(ctx).Create(chapter).Error; err != nil {
		return fmt.Errorf("create chapter: %w", err)
	}
	return nil
}

func (r *gormChapterRepository) GetAll(ctx context.Context) ([]model.Chapter, error) {
	var chapters []model.Chapter
	if err := r.db.WithContext(ctx).Order("course_id ASC, sort_order ASC, id ASC").Find(&chapters).Error; err != nil {
		return nil, fmt.Errorf("list chapters: %w", err)
	}
	return chapters, nil
}

func (r *gormChapterRepository) GetByCourseID(ctx context.Context, courseID uint) ([]model.Chapter, error) {
	var chapters []model.Chapter
	err := r.db.WithContext(ctx).
		Where("course_id = ?", courseID).
		Order("sort_order ASC, id ASC").
		Find(&chapters).Error
	if err != nil {
		return nil, fmt.Errorf("list chapters by course id: %w", err)
	}
	return chapters, nil
}

func (r *gormChapterRepository) GetByID(ctx context.Context, id uint) (*model.Chapter, error) {
	var chapter model.Chapter
	err := r.db.WithContext(ctx).
		Preload("Lessons", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		First(&chapter, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrChapterNotFound
		}
		return nil, fmt.Errorf("get chapter by id: %w", err)
	}
	return &chapter, nil
}

func (r *gormChapterRepository) Update(ctx context.Context, chapter *model.Chapter) error {
	res := r.db.WithContext(ctx).Model(&model.Chapter{}).Where("id = ?", chapter.ID).Updates(map[string]any{
		"name":        chapter.Name,
		"description": chapter.Description,
		"sort_order":  chapter.Order,
		"course_id":   chapter.CourseID,
	})
	if res.Error != nil {
		return fmt.Errorf("update chapter: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperrors.ErrChapterNotFound
	}
	return r.db.WithContext(ctx).First(chapter, chapter.ID).Error
}

func (r *gormChapterRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Chapter{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete chapter: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperrors.ErrChapterNotFound
	}
	return nil
}

func (r *gormChapterRepository) ExistsByID(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Chapter{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, fmt.Errorf("check chapter existence: %w", err)
	}
	return count > 0, nil
}
