package handler

import (
	"net/http"

	"assessment/backend/internal/middleware"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// CourseHandler menangani endpoint courses.
type CourseHandler struct {
	service *service.CourseService
}

func NewCourseHandler(s *service.CourseService) *CourseHandler {
	return &CourseHandler{service: s}
}

// CreateCourseRequest payload pembuatan course.
type CreateCourseRequest struct {
	Title       string  `json:"title" binding:"required" example:"Matematika Dasar"`
	Description *string `json:"description" example:"Kumpulan ujian matematika"`
}

// UpdateCourseRequest payload pembaruan course; nil = biarkan.
type UpdateCourseRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=1"`
	Description *string `json:"description"`
}

// Create membuat course baru.
//
//	@Summary		Create course
//	@Tags			courses
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateCourseRequest	true	"Data course"
//	@Success		201		{object}	model.Course
//	@Failure		400		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/courses [post]
func (h *CourseHandler) Create(c *gin.Context) {
	var req CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID, _ := middleware.UserIDFromContext(c)

	course, err := h.service.Create(c.Request.Context(), req.Title, req.Description, userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, course)
}

// List mengembalikan semua course.
//
//	@Summary	List courses
//	@Tags		courses
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{array}	model.Course
//	@Failure	500	{object}	map[string]string
//	@Router		/courses [get]
func (h *CourseHandler) List(c *gin.Context) {
	courses, err := h.service.List(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, courses)
}

// Get mengembalikan satu course.
//
//	@Summary	Get course
//	@Tags		courses
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	model.Course
//	@Failure	404	{object}	map[string]string
//	@Router		/courses/{id} [get]
func (h *CourseHandler) Get(c *gin.Context) {
	course, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, course)
}

// Update memperbarui course.
//
//	@Summary	Update course
//	@Tags		courses
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		UpdateCourseRequest	true	"Field yang diubah"
//	@Success	200		{object}	model.Course
//	@Failure	404		{object}	map[string]string
//	@Router		/courses/{id} [patch]
func (h *CourseHandler) Update(c *gin.Context) {
	var req UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	course, err := h.service.Update(c.Request.Context(), c.Param("id"), req.Title, req.Description)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, course)
}

// Delete menghapus course.
//
//	@Summary	Delete course
//	@Tags		courses
//	@Security	BearerAuth
//	@Success	204
//	@Failure	404	{object}	map[string]string
//	@Failure	409	{object}	map[string]string
//	@Router		/courses/{id} [delete]
func (h *CourseHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
