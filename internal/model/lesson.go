package model

import "time"

// Lesson represents an individual learning unit inside a chapter.
type Lesson struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Description string    `gorm:"type:text;not null;default:''" json:"description"`
	Content     string    `gorm:"type:text;not null" json:"content"`
	Order       int       `gorm:"column:sort_order;not null;default:0" json:"order"`
	ChapterID   uint      `gorm:"not null;index" json:"chapter_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Lesson) TableName() string {
	return "lessons"
}
