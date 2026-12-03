package dto

import (
	"time"

	"bitlabProject/internal/model"
)

// CreateLessonRequest represents the payload to create a lesson inside a chapter.
type CreateLessonRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=255" example:"Leader Election in Raft"`
	Description string `json:"description" example:"How randomized election timeouts prevent split votes."`
	Content     string `json:"content" binding:"required,min=10" example:"Raft decomposes consensus into leader election, log replication, and safety invariants."`
	Order       int    `json:"order" binding:"gte=0" example:"1"`
	ChapterID   uint   `json:"chapter_id" binding:"required,gt=0" example:"1"`
}

// UpdateLessonRequest represents the payload to update an existing lesson.
type UpdateLessonRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=255" example:"Leader Election and Term Numbers"`
	Description string `json:"description" example:"Understanding logical clocks and term transitions in Raft."`
	Content     string `json:"content" binding:"required,min=10" example:"Each term acts as a logical clock enabling servers to detect obsolete leaders."`
	Order       int    `json:"order" binding:"gte=0" example:"1"`
	ChapterID   uint   `json:"chapter_id" binding:"required,gt=0" example:"1"`
}

// LessonResponse represents the public representation of a lesson.
type LessonResponse struct {
	ID          uint      `json:"id" example:"1"`
	Name        string    `json:"name" example:"Go Modules and Package Organization"`
	Description string    `json:"description" example:"How Go organizes workspaces and modules."`
	Content     string    `json:"content" example:"Go organizes code into packages where each directory corresponds to a single package."`
	Order       int       `json:"order" example:"1"`
	ChapterID   uint      `json:"chapter_id" example:"1"`
	CreatedAt   time.Time `json:"created_at" example:"2026-12-03T10:00:00Z"`
	UpdatedAt   time.Time `json:"updated_at" example:"2026-12-03T10:00:00Z"`
}

// ToLessonResponse converts a model.Lesson to dto.LessonResponse.
func ToLessonResponse(l *model.Lesson) LessonResponse {
	return LessonResponse{
		ID:          l.ID,
		Name:        l.Name,
		Description: l.Description,
		Content:     l.Content,
		Order:       l.Order,
		ChapterID:   l.ChapterID,
		CreatedAt:   l.CreatedAt,
		UpdatedAt:   l.UpdatedAt,
	}
}
