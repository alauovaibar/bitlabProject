package dto

import (
	"time"

	"bitlabProject/internal/model"
)

// CreateCourseRequest represents the payload to create a course.
type CreateCourseRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=255" example:"Distributed Systems Architecture"`
	Description string `json:"description" binding:"required,min=10" example:"Foundations of consensus, replication, and fault tolerance in distributed backend services."`
}

// UpdateCourseRequest represents the payload to update an existing course.
type UpdateCourseRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=255" example:"Distributed Systems Architecture (2nd Edition)"`
	Description string `json:"description" binding:"required,min=10" example:"Updated curriculum covering Raft consensus, partitioning, and eventual consistency."`
}

// CourseResponse represents the public representation of a course.
type CourseResponse struct {
	ID          uint              `json:"id" example:"1"`
	Name        string            `json:"name" example:"Go Programming Language Fundamentals"`
	Description string            `json:"description" example:"A comprehensive introduction to Go."`
	Chapters    []ChapterResponse `json:"chapters,omitempty"`
	CreatedAt   time.Time         `json:"created_at" example:"2026-12-03T10:00:00Z"`
	UpdatedAt   time.Time         `json:"updated_at" example:"2026-12-03T10:00:00Z"`
}

// ToCourseResponse converts a model.Course to dto.CourseResponse.
func ToCourseResponse(c *model.Course) CourseResponse {
	resp := CourseResponse{
		ID:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
	if len(c.Chapters) > 0 {
		resp.Chapters = make([]ChapterResponse, 0, len(c.Chapters))
		for i := range c.Chapters {
			resp.Chapters = append(resp.Chapters, ToChapterResponse(&c.Chapters[i]))
		}
	}
	return resp
}
