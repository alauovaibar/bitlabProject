package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"bitlabProject/internal/apperrors"
	"bitlabProject/internal/dto"
	"bitlabProject/internal/service"
)

// CourseHandler handles HTTP requests for courses.
type CourseHandler struct {
	courseSvc service.CourseService
	log       *logrus.Logger
}

// NewCourseHandler creates a new CourseHandler.
func NewCourseHandler(courseSvc service.CourseService, log *logrus.Logger) *CourseHandler {
	if log == nil {
		log = logrus.New()
	}
	return &CourseHandler{
		courseSvc: courseSvc,
		log:       log,
	}
}

// Create godoc
// @Summary      Create a new course
// @Description  Creates a new educational course
// @Tags         Courses
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateCourseRequest  true  "Course payload"
// @Success      201      {object}  dto.CourseResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/courses [post]
func (h *CourseHandler) Create(c *gin.Context) {
	var req dto.CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewBadRequestError(err.Error(), err))
		return
	}

	course, err := h.courseSvc.Create(c.Request.Context(), &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	h.log.WithField("course_id", course.ID).Info("Course creation response sent")
	c.JSON(http.StatusCreated, course)
}

// GetAll godoc
// @Summary      List all courses
// @Description  Returns all available courses
// @Tags         Courses
// @Produce      json
// @Success      200  {array}   dto.CourseResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/courses [get]
func (h *CourseHandler) GetAll(c *gin.Context) {
	courses, err := h.courseSvc.GetAll(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, courses)
}

// GetByID godoc
// @Summary      Get course by ID
// @Description  Returns a single course with its ordered chapters and lessons
// @Tags         Courses
// @Produce      json
// @Param        id   path      int  true  "Course ID"
// @Success      200  {object}  dto.CourseResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/courses/{id} [get]
func (h *CourseHandler) GetByID(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	course, err := h.courseSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, course)
}

// Update godoc
// @Summary      Update course
// @Description  Updates an existing course by ID
// @Tags         Courses
// @Accept       json
// @Produce      json
// @Param        id       path      int                      true  "Course ID"
// @Param        request  body      dto.UpdateCourseRequest  true  "Updated course payload"
// @Success      200      {object}  dto.CourseResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      404      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /api/v1/courses/{id} [put]
func (h *CourseHandler) Update(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req dto.UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewBadRequestError(err.Error(), err))
		return
	}

	course, err := h.courseSvc.Update(c.Request.Context(), id, &req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, course)
}

// Delete godoc
// @Summary      Delete course
// @Description  Deletes a course and cascades to its chapters and lessons
// @Tags         Courses
// @Produce      json
// @Param        id   path      int  true  "Course ID"
// @Success      200  {object}  dto.MessageResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/courses/{id} [delete]
func (h *CourseHandler) Delete(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := h.courseSvc.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "course deleted successfully"})
}
