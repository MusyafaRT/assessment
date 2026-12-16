package handler

import (
	"context"
	"net/http"

	"assessment/backend/internal/middleware"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// CourseHandler menangani endpoint courses.
type CourseHandler struct {
	service  *service.CourseService
	findRole func(ctx context.Context, userID string) (string, error)
}

func NewCourseHandler(s *service.CourseService, findRole ...func(ctx context.Context, userID string) (string, error)) *CourseHandler {
	h := &CourseHandler{service: s}
	if len(findRole) > 0 {
		h.findRole = findRole[0]
	}
	return h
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

func (h *CourseHandler) isPrivileged(c *gin.Context) bool {
	if h.findRole == nil {
		return true
	}
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		return false
	}
	role, err := h.findRole(c.Request.Context(), userID)
	return err == nil && (role == "instructor" || role == "admin")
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
//	@Param		user_id	query	string	false	"Filter by user ID"
//	@Success	200	{array}	model.Course
//	@Failure	500	{object}	map[string]string
//	@Router		/courses [get]
func (h *CourseHandler) List(c *gin.Context) {
	var userID *string
	if v := c.Query("user_id"); v != "" {
		userID = &v
	}
	if !h.isPrivileged(c) {
		if uid, ok := middleware.UserIDFromContext(c); ok {
			userID = &uid
		}
	}
	courses, err := h.service.List(c.Request.Context(), userID)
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
	courseID := c.Param("id")
	if !h.isPrivileged(c) {
		uid, ok := middleware.UserIDFromContext(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		if _, err := h.service.GetUser(c.Request.Context(), courseID, uid); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
	}
	course, err := h.service.Get(c.Request.Context(), courseID)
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

// AddCourseUserRequest payload penambahan akses user ke course.
type AddCourseUserRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// AddUser menambahkan user ke course.
//
//	@Summary	Add user to course
//	@Tags		courses
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		id		path		string					true	"Course ID"
//	@Param		request	body		AddCourseUserRequest	true	"User ID"
//	@Success	201		{object}	model.CourseUser
//	@Failure	400		{object}	map[string]string
//	@Failure	409		{object}	map[string]string
//	@Router		/courses/{id}/users [post]
func (h *CourseHandler) AddUser(c *gin.Context) {
	var req AddCourseUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cu, err := h.service.AddUser(c.Request.Context(), c.Param("id"), req.UserID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, cu)
}

// ListUsers mengembalikan daftar user yang memiliki akses ke course.
//
//	@Summary	List course users
//	@Tags		courses
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id	path		string	true	"Course ID"
//	@Success	200	{array}		model.CourseUser
//	@Router		/courses/{id}/users [get]
func (h *CourseHandler) ListUsers(c *gin.Context) {
	users, err := h.service.ListUsers(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

// GetUser mengembalikan detail akses user pada course.
//
//	@Summary	Get course user
//	@Tags		courses
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id		path		string	true	"Course ID"
//	@Param		userId	path		string	true	"User ID"
//	@Success	200		{object}	model.CourseUser
//	@Failure	404		{object}	map[string]string
//	@Router		/courses/{id}/users/{userId} [get]
func (h *CourseHandler) GetUser(c *gin.Context) {
	cu, err := h.service.GetUser(c.Request.Context(), c.Param("id"), c.Param("userId"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, cu)
}

// RemoveUser menghapus akses user dari course.
//
//	@Summary	Remove user from course
//	@Tags		courses
//	@Security	BearerAuth
//	@Param		id		path	string	true	"Course ID"
//	@Param		userId	path	string	true	"User ID"
//	@Success	204
//	@Failure	404	{object}	map[string]string
//	@Router		/courses/{id}/users/{userId} [delete]
func (h *CourseHandler) RemoveUser(c *gin.Context) {
	if err := h.service.RemoveUser(c.Request.Context(), c.Param("id"), c.Param("userId")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
