package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/service"
)

// ChapterHandler handles HTTP requests for chapters.
type ChapterHandler struct {
	chapterSvc service.ChapterService
	log        *logrus.Logger
}

// NewChapterHandler creates a new ChapterHandler.
func NewChapterHandler(chapterSvc service.ChapterService, log *logrus.Logger) *ChapterHandler {
	if log == nil {
		log = logrus.New()
	}
	return &ChapterHandler{
		chapterSvc: chapterSvc,
		log:        log,
	}
}

// Create godoc
// @Summary      Create a new chapter
// @Description  Creates a new chapter belonging to an existing course
// @Tags         Chapters
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateChapterRequest  true  "Chapter payload"
// @Success      201      {object}  dto.ChapterResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      404      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/chapters [post]
func (h *ChapterHandler) Create(c *gin.Context) {
	var req dto.CreateChapterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewBadRequestError(err.Error(), err))
		return
	}

	chapter, err := h.chapterSvc.Create(c.Request.Context(), &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	h.log.WithField("chapter_id", chapter.ID).Info("Chapter creation response sent")
	c.JSON(http.StatusCreated, chapter)
}

// GetAll godoc
// @Summary      List chapters
// @Description  Returns all chapters, optionally filtered by course_id query parameter
// @Tags         Chapters
// @Produce      json
// @Param        course_id  query     int  false  "Filter by Course ID"
// @Success      200        {array}   dto.ChapterResponse
// @Failure      400        {object}  dto.ErrorResponse
// @Failure      404        {object}  dto.ErrorResponse
// @Failure      500        {object}  dto.ErrorResponse
// @Router       /api/v1/chapters [get]
func (h *ChapterHandler) GetAll(c *gin.Context) {
	courseID, ok := parseOptionalUintQuery(c, "course_id")
	if !ok {
		return
	}

	var (
		chapters []dto.ChapterResponse
		err      error
	)
	if courseID != nil {
		chapters, err = h.chapterSvc.GetByCourseID(c.Request.Context(), *courseID)
	} else {
		chapters, err = h.chapterSvc.GetAll(c.Request.Context())
	}
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, chapters)
}

// GetByCourseID godoc
// @Summary      List chapters by course ID
// @Description  Returns ordered chapters belonging to the specified course
// @Tags         Chapters
// @Produce      json
// @Param        id   path      int  true  "Course ID"
// @Success      200  {array}   dto.ChapterResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/courses/{id}/chapters [get]
func (h *ChapterHandler) GetByCourseID(c *gin.Context) {
	courseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	chapters, err := h.chapterSvc.GetByCourseID(c.Request.Context(), courseID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, chapters)
}

// GetByID godoc
// @Summary      Get chapter by ID
// @Description  Returns a single chapter with its ordered lessons
// @Tags         Chapters
// @Produce      json
// @Param        id   path      int  true  "Chapter ID"
// @Success      200  {object}  dto.ChapterResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/chapters/{id} [get]
func (h *ChapterHandler) GetByID(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	chapter, err := h.chapterSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, chapter)
}

// Update godoc
// @Summary      Update chapter
// @Description  Updates an existing chapter by ID
// @Tags         Chapters
// @Accept       json
// @Produce      json
// @Param        id       path      int                       true  "Chapter ID"
// @Param        request  body      dto.UpdateChapterRequest  true  "Updated chapter payload"
// @Success      200      {object}  dto.ChapterResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      404      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/chapters/{id} [put]
func (h *ChapterHandler) Update(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req dto.UpdateChapterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewBadRequestError(err.Error(), err))
		return
	}

	chapter, err := h.chapterSvc.Update(c.Request.Context(), id, &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, chapter)
}

// Delete godoc
// @Summary      Delete chapter
// @Description  Deletes a chapter and cascades to its lessons
// @Tags         Chapters
// @Produce      json
// @Param        id   path      int  true  "Chapter ID"
// @Success      200  {object}  dto.MessageResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/chapters/{id} [delete]
func (h *ChapterHandler) Delete(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := h.chapterSvc.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "chapter deleted successfully"})
}
