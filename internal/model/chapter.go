package model

import "time"

// Chapter represents a section within a course.
type Chapter struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Description string    `gorm:"type:text;not null;default:''" json:"description"`
	Order       int       `gorm:"column:sort_order;not null;default:0" json:"order"`
	CourseID    uint      `gorm:"not null;index" json:"course_id"`
	Lessons     []Lesson  `gorm:"foreignKey:ChapterID;constraint:OnDelete:CASCADE;" json:"lessons,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Chapter) TableName() string {
	return "chapters"
}
