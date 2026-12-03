package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/model"
)

// LessonRepository defines persistence operations for Lesson entities.
type LessonRepository interface {
	Create(ctx context.Context, lesson *model.Lesson) error
	GetAll(ctx context.Context) ([]model.Lesson, error)
	GetByChapterID(ctx context.Context, chapterID uint) ([]model.Lesson, error)
	GetByID(ctx context.Context, id uint) (*model.Lesson, error)
	Update(ctx context.Context, lesson *model.Lesson) error
	Delete(ctx context.Context, id uint) error
}

type gormLessonRepository struct {
	db *gorm.DB
}

// NewLessonRepository creates a GORM-backed LessonRepository.
func NewLessonRepository(db *gorm.DB) LessonRepository {
	return &gormLessonRepository{db: db}
}

func (r *gormLessonRepository) Create(ctx context.Context, lesson *model.Lesson) error {
	if err := r.db.WithContext(ctx).Create(lesson).Error; err != nil {
		return fmt.Errorf("create lesson: %w", err)
	}
	return nil
}

func (r *gormLessonRepository) GetAll(ctx context.Context) ([]model.Lesson, error) {
	var lessons []model.Lesson
	if err := r.db.WithContext(ctx).Order("chapter_id ASC, sort_order ASC, id ASC").Find(&lessons).Error; err != nil {
		return nil, fmt.Errorf("list lessons: %w", err)
	}
	return lessons, nil
}

func (r *gormLessonRepository) GetByChapterID(ctx context.Context, chapterID uint) ([]model.Lesson, error) {
	var lessons []model.Lesson
	err := r.db.WithContext(ctx).
		Where("chapter_id = ?", chapterID).
		Order("sort_order ASC, id ASC").
		Find(&lessons).Error
	if err != nil {
		return nil, fmt.Errorf("list lessons by chapter id: %w", err)
	}
	return lessons, nil
}

func (r *gormLessonRepository) GetByID(ctx context.Context, id uint) (*model.Lesson, error) {
	var lesson model.Lesson
	if err := r.db.WithContext(ctx).First(&lesson, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrLessonNotFound
		}
		return nil, fmt.Errorf("get lesson by id: %w", err)
	}
	return &lesson, nil
}

func (r *gormLessonRepository) Update(ctx context.Context, lesson *model.Lesson) error {
	res := r.db.WithContext(ctx).Model(&model.Lesson{}).Where("id = ?", lesson.ID).Updates(map[string]any{
		"name":        lesson.Name,
		"description": lesson.Description,
		"content":     lesson.Content,
		"sort_order":  lesson.Order,
		"chapter_id":  lesson.ChapterID,
	})
	if res.Error != nil {
		return fmt.Errorf("update lesson: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperrors.ErrLessonNotFound
	}
	return r.db.WithContext(ctx).First(lesson, lesson.ID).Error
}

func (r *gormLessonRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Lesson{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete lesson: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperrors.ErrLessonNotFound
	}
	return nil
}
