package handler

import (
	"context"
	"net/http"

	"assessment/backend/internal/middleware"
	"assessment/backend/internal/repository"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AssessmentHandler menangani endpoint assessments (CRUD + publish + versi).
type AssessmentHandler struct {
	service  *service.AssessmentService
	findRole func(ctx context.Context, userID string) (string, error)
}

func NewAssessmentHandler(
	s *service.AssessmentService,
	findRole ...func(ctx context.Context, userID string) (string, error),
) *AssessmentHandler {
	var lookup func(ctx context.Context, userID string) (string, error)
	if len(findRole) > 0 {
		lookup = findRole[0]
	}
	return &AssessmentHandler{service: s, findRole: lookup}
}

func (h *AssessmentHandler) isPrivileged(c *gin.Context) bool {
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

// CreateAssessmentRequest payload pembuatan assessment (versi 1, draft).
type CreateAssessmentRequest struct {
	CourseID         *string  `json:"course_id" example:"uuid"`
	Title            string   `json:"title" binding:"required" example:"Ujian Tengah Semester"`
	Description      *string  `json:"description"`
	Instructions     *string  `json:"instructions"`
	TimeLimitMinutes *int     `json:"time_limit_minutes" example:"60"`
	PassingScore     *float64 `json:"passing_score" example:"70"`
	MaxAttempts      *int     `json:"max_attempts" example:"2"`
}

// UpdateAssessmentRequest payload pembaruan draft; nil = biarkan.
type UpdateAssessmentRequest struct {
	CourseID         *string  `json:"course_id"`
	Title            *string  `json:"title" binding:"omitempty,min=1"`
	Description      *string  `json:"description"`
	Instructions     *string  `json:"instructions"`
	TimeLimitMinutes *int     `json:"time_limit_minutes"`
	PassingScore     *float64 `json:"passing_score"`
	MaxAttempts      *int     `json:"max_attempts"`
}

// Create membuat assessment draft versi 1.
//
//	@Summary		Create assessment
//	@Tags			assessments
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateAssessmentRequest	true	"Data assessment"
//	@Success		201		{object}	model.Assessment
//	@Failure		400		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/assessments [post]
func (h *AssessmentHandler) Create(c *gin.Context) {
	var req CreateAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID, _ := middleware.UserIDFromContext(c)

	a, err := h.service.Create(c.Request.Context(), repository.AssessmentInput{
		CourseID: req.CourseID, Title: req.Title,
		Description: req.Description, Instructions: req.Instructions,
		TimeLimitMinutes: req.TimeLimitMinutes, PassingScore: req.PassingScore,
		MaxAttempts: req.MaxAttempts,
	}, userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, a)
}

// List mengembalikan assessment, bisa difilter status/course_id/lineage_id.
//
//	@Summary	List assessments
//	@Tags		assessments
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{array}	model.Assessment
//	@Router		/assessments [get]
func (h *AssessmentHandler) List(c *gin.Context) {
	f := repository.AssessmentFilter{}
	if v := c.Query("status"); v != "" {
		f.Status = &v
	}
	if !h.isPrivileged(c) {
		published := "published"
		f.Status = &published
	}
	if v := c.Query("course_id"); v != "" {
		f.CourseID = &v
	}
	if v := c.Query("lineage_id"); v != "" {
		f.LineageID = &v
	}
	list, err := h.service.List(c.Request.Context(), f)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Get mengembalikan satu versi assessment.
//
//	@Summary	Get assessment
//	@Tags		assessments
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	model.Assessment
//	@Failure	404	{object}	map[string]string
//	@Router		/assessments/{id} [get]
func (h *AssessmentHandler) Get(c *gin.Context) {
	a, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	if !h.isPrivileged(c) && a.Status != "published" {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	c.JSON(http.StatusOK, a)
}

// Update memperbarui assessment — hanya draft.
//
//	@Summary	Update assessment (draft only)
//	@Tags		assessments
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		UpdateAssessmentRequest	true	"Field yang diubah"
//	@Success	200		{object}	model.Assessment
//	@Failure	400		{object}	map[string]string
//	@Failure	404		{object}	map[string]string
//	@Router		/assessments/{id} [patch]
func (h *AssessmentHandler) Update(c *gin.Context) {
	var req UpdateAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a, err := h.service.Update(c.Request.Context(), c.Param("id"), repository.AssessmentUpdate{
		CourseID: req.CourseID, Title: req.Title,
		Description: req.Description, Instructions: req.Instructions,
		TimeLimitMinutes: req.TimeLimitMinutes, PassingScore: req.PassingScore,
		MaxAttempts: req.MaxAttempts,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// Delete menghapus assessment — hanya draft.
//
//	@Summary	Delete assessment (draft only)
//	@Tags		assessments
//	@Security	BearerAuth
//	@Success	204
//	@Failure	400	{object}	map[string]string
//	@Failure	404	{object}	map[string]string
//	@Failure	409	{object}	map[string]string
//	@Router		/assessments/{id} [delete]
func (h *AssessmentHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Publish mengunci versi assessment setelah validasi pohon soal.
//
//	@Summary	Publish assessment
//	@Tags		assessments
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	model.Assessment
//	@Failure	400	{object}	map[string]string
//	@Failure	404	{object}	map[string]string
//	@Router		/assessments/{id}/publish [post]
func (h *AssessmentHandler) Publish(c *gin.Context) {
	a, err := h.service.Publish(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// NewVersion menyalin versi published menjadi draft versi berikutnya.
//
//	@Summary	Create new assessment version
//	@Tags		assessments
//	@Security	BearerAuth
//	@Produce	json
//	@Success	201	{object}	model.Assessment
//	@Failure	400	{object}	map[string]string
//	@Failure	404	{object}	map[string]string
//	@Router		/assessments/{id}/new-version [post]
func (h *AssessmentHandler) NewVersion(c *gin.Context) {
	a, err := h.service.NewVersion(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, a)
}
