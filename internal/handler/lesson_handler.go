package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/service"
)

// LessonHandler handles HTTP requests for lessons.
type LessonHandler struct {
	lessonSvc service.LessonService
	log       *logrus.Logger
}

// NewLessonHandler creates a new LessonHandler.
func NewLessonHandler(lessonSvc service.LessonService, log *logrus.Logger) *LessonHandler {
	if log == nil {
		log = logrus.New()
	}
	return &LessonHandler{
		lessonSvc: lessonSvc,
		log:       log,
	}
}

// Create godoc
// @Summary      Create a new lesson
// @Description  Creates a new lesson inside an existing chapter
// @Tags         Lessons
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateLessonRequest  true  "Lesson payload"
// @Success      201      {object}  dto.LessonResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      404      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/lessons [post]
func (h *LessonHandler) Create(c *gin.Context) {
	var req dto.CreateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewBadRequestError(err.Error(), err))
		return
	}

	lesson, err := h.lessonSvc.Create(c.Request.Context(), &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	h.log.WithField("lesson_id", lesson.ID).Info("Lesson creation response sent")
	c.JSON(http.StatusCreated, lesson)
}

// GetAll godoc
// @Summary      List lessons
// @Description  Returns all lessons, optionally filtered by chapter_id query parameter
// @Tags         Lessons
// @Produce      json
// @Param        chapter_id  query     int  false  "Filter by Chapter ID"
// @Success      200         {array}   dto.LessonResponse
// @Failure      400         {object}  dto.ErrorResponse
// @Failure      404         {object}  dto.ErrorResponse
// @Failure      500         {object}  dto.ErrorResponse
// @Router       /api/v1/lessons [get]
func (h *LessonHandler) GetAll(c *gin.Context) {
	chapterID, ok := parseOptionalUintQuery(c, "chapter_id")
	if !ok {
		return
	}

	var (
		lessons []dto.LessonResponse
		err     error
	)
	if chapterID != nil {
		lessons, err = h.lessonSvc.GetByChapterID(c.Request.Context(), *chapterID)
	} else {
		lessons, err = h.lessonSvc.GetAll(c.Request.Context())
	}
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, lessons)
}

// GetByChapterID godoc
// @Summary      List lessons by chapter ID
// @Description  Returns ordered lessons belonging to the specified chapter
// @Tags         Lessons
// @Produce      json
// @Param        id   path      int  true  "Chapter ID"
// @Success      200  {array}   dto.LessonResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/chapters/{id}/lessons [get]
func (h *LessonHandler) GetByChapterID(c *gin.Context) {
	chapterID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	lessons, err := h.lessonSvc.GetByChapterID(c.Request.Context(), chapterID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, lessons)
}

// GetByID godoc
// @Summary      Get lesson by ID
// @Description  Returns a single lesson by ID
// @Tags         Lessons
// @Produce      json
// @Param        id   path      int  true  "Lesson ID"
// @Success      200  {object}  dto.LessonResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/lessons/{id} [get]
func (h *LessonHandler) GetByID(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	lesson, err := h.lessonSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, lesson)
}

// Update godoc
// @Summary      Update lesson
// @Description  Updates an existing lesson by ID
// @Tags         Lessons
// @Accept       json
// @Produce      json
// @Param        id       path      int                      true  "Lesson ID"
// @Param        request  body      dto.UpdateLessonRequest  true  "Updated lesson payload"
// @Success      200      {object}  dto.LessonResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      404      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/lessons/{id} [put]
func (h *LessonHandler) Update(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req dto.UpdateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewBadRequestError(err.Error(), err))
		return
	}

	lesson, err := h.lessonSvc.Update(c.Request.Context(), id, &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, lesson)
}

// Delete godoc
// @Summary      Delete lesson
// @Description  Deletes a lesson by ID
// @Tags         Lessons
// @Produce      json
// @Param        id   path      int  true  "Lesson ID"
// @Success      200  {object}  dto.MessageResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/lessons/{id} [delete]
func (h *LessonHandler) Delete(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := h.lessonSvc.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "lesson deleted successfully"})
}
