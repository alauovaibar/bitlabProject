package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/model"
)

// CourseRepository defines persistence operations for Course entities.
type CourseRepository interface {
	Create(ctx context.Context, course *model.Course) error
	GetAll(ctx context.Context) ([]model.Course, error)
	GetByID(ctx context.Context, id uint) (*model.Course, error)
	Update(ctx context.Context, course *model.Course) error
	Delete(ctx context.Context, id uint) error
	ExistsByID(ctx context.Context, id uint) (bool, error)
}

type gormCourseRepository struct {
	db *gorm.DB
}

// NewCourseRepository creates a GORM-backed CourseRepository.
func NewCourseRepository(db *gorm.DB) CourseRepository {
	return &gormCourseRepository{db: db}
}

func (r *gormCourseRepository) Create(ctx context.Context, course *model.Course) error {
	if err := r.db.WithContext(ctx).Create(course).Error; err != nil {
		return fmt.Errorf("create course: %w", err)
	}
	return nil
}

func (r *gormCourseRepository) GetAll(ctx context.Context) ([]model.Course, error) {
	var courses []model.Course
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&courses).Error; err != nil {
		return nil, fmt.Errorf("list courses: %w", err)
	}
	return courses, nil
}

func (r *gormCourseRepository) GetByID(ctx context.Context, id uint) (*model.Course, error) {
	var course model.Course
	err := r.db.WithContext(ctx).
		Preload("Chapters", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Chapters.Lessons", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		First(&course, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrCourseNotFound
		}
		return nil, fmt.Errorf("get course by id: %w", err)
	}
	return &course, nil
}

func (r *gormCourseRepository) Update(ctx context.Context, course *model.Course) error {
	res := r.db.WithContext(ctx).Model(&model.Course{}).Where("id = ?", course.ID).Updates(map[string]any{
		"name":        course.Name,
		"description": course.Description,
	})
	if res.Error != nil {
		return fmt.Errorf("update course: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperrors.ErrCourseNotFound
	}
	return r.db.WithContext(ctx).First(course, course.ID).Error
}

func (r *gormCourseRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Course{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete course: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperrors.ErrCourseNotFound
	}
	return nil
}

func (r *gormCourseRepository) ExistsByID(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Course{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, fmt.Errorf("check course existence: %w", err)
	}
	return count > 0, nil
}
