package dto

import (
	"time"

	"bitlabProject/internal/model"
)

// CreateChapterRequest represents the payload to create a chapter inside a course.
type CreateChapterRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=255" example:"Consensus Protocols"`
	Description string `json:"description" example:"Leader election and log replication with Raft."`
	Order       int    `json:"order" binding:"gte=0" example:"1"`
	CourseID    uint   `json:"course_id" binding:"required,gt=0" example:"1"`
}

// UpdateChapterRequest represents the payload to update an existing chapter.
type UpdateChapterRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=255" example:"Consensus and Replication"`
	Description string `json:"description" example:"Updated overview of Raft and Paxos algorithms."`
	Order       int    `json:"order" binding:"gte=0" example:"2"`
	CourseID    uint   `json:"course_id" binding:"required,gt=0" example:"1"`
}

// ChapterResponse represents the public representation of a chapter.
type ChapterResponse struct {
	ID          uint             `json:"id" example:"1"`
	Name        string           `json:"name" example:"Types, Packages, and Error Handling"`
	Description string           `json:"description" example:"Core language syntax and explicit error propagation."`
	Order       int              `json:"order" example:"1"`
	CourseID    uint             `json:"course_id" example:"1"`
	Lessons     []LessonResponse `json:"lessons,omitempty"`
	CreatedAt   time.Time        `json:"created_at" example:"2026-12-03T10:00:00Z"`
	UpdatedAt   time.Time        `json:"updated_at" example:"2026-12-03T10:00:00Z"`
}

// ToChapterResponse converts a model.Chapter to dto.ChapterResponse.
func ToChapterResponse(ch *model.Chapter) ChapterResponse {
	resp := ChapterResponse{
		ID:          ch.ID,
		Name:        ch.Name,
		Description: ch.Description,
		Order:       ch.Order,
		CourseID:    ch.CourseID,
		CreatedAt:   ch.CreatedAt,
		UpdatedAt:   ch.UpdatedAt,
	}
	if len(ch.Lessons) > 0 {
		resp.Lessons = make([]LessonResponse, 0, len(ch.Lessons))
		for i := range ch.Lessons {
			resp.Lessons = append(resp.Lessons, ToLessonResponse(&ch.Lessons[i]))
		}
	}
	return resp
}
