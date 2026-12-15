package handler

import (
	"net/http"

	"assessment/backend/internal/repository"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// SectionHandler menangani endpoint assessment_sections.
type SectionHandler struct {
	service *service.SectionService
}

func NewSectionHandler(s *service.SectionService) *SectionHandler {
	return &SectionHandler{service: s}
}

// CreateSectionRequest payload pembuatan section.
type CreateSectionRequest struct {
	Title             string   `json:"title" binding:"required" example:"Bagian A"`
	Description       *string  `json:"description"`
	Position          *int     `json:"position" example:"1"`
	TimeLimitMinutes  *int     `json:"time_limit_minutes"`
	Weight            *float64 `json:"weight"`
	TargetQuestions   *int     `json:"target_questions"`
	PointsPerQuestion *float64 `json:"points_per_question"`
	Topic             *string  `json:"topic"`
}

// UpdateSectionRequest payload pembaruan section; nil = biarkan.
type UpdateSectionRequest struct {
	Title             *string  `json:"title" binding:"omitempty,min=1"`
	Description       *string  `json:"description"`
	Position          *int     `json:"position"`
	TimeLimitMinutes  *int     `json:"time_limit_minutes"`
	Weight            *float64 `json:"weight"`
	TargetQuestions   *int     `json:"target_questions"`
	PointsPerQuestion *float64 `json:"points_per_question"`
	Topic             *string  `json:"topic"`
}

// Create membuat section dalam satu assessment (draft only).
//
//	@Summary	Create section
//	@Tags		sections
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		CreateSectionRequest	true	"Data section"
//	@Success	201		{object}	model.Section
//	@Failure	400		{object}	map[string]string
//	@Router		/assessments/{id}/sections [post]
func (h *SectionHandler) Create(c *gin.Context) {
	var req CreateSectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s, err := h.service.Create(c.Request.Context(), c.Param("id"),
		req.Title, req.Description, req.Position, req.TimeLimitMinutes,
		req.Weight, req.TargetQuestions, req.PointsPerQuestion, req.Topic)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, s)
}

// List mengembalikan semua section satu assessment.
//
//	@Summary	List sections
//	@Tags		sections
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{array}	model.Section
//	@Router		/assessments/{id}/sections [get]
func (h *SectionHandler) List(c *gin.Context) {
	list, err := h.service.ListByAssessment(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Get mengembalikan satu section.
//
//	@Summary	Get section
//	@Tags		sections
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	model.Section
//	@Failure	404	{object}	map[string]string
//	@Router		/sections/{id} [get]
func (h *SectionHandler) Get(c *gin.Context) {
	s, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

// Update memperbarui section (draft only).
//
//	@Summary	Update section
//	@Tags		sections
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		UpdateSectionRequest	true	"Field yang diubah"
//	@Success	200		{object}	model.Section
//	@Router		/sections/{id} [patch]
func (h *SectionHandler) Update(c *gin.Context) {
	var req UpdateSectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s, err := h.service.Update(c.Request.Context(), c.Param("id"), repository.SectionUpdate{
		Title: req.Title, Description: req.Description,
		Position: req.Position, TimeLimitMinutes: req.TimeLimitMinutes,
		Weight: req.Weight, TargetQuestions: req.TargetQuestions,
		PointsPerQuestion: req.PointsPerQuestion, Topic: req.Topic,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

// Delete menghapus section (draft only).
//
//	@Summary	Delete section
//	@Tags		sections
//	@Security	BearerAuth
//	@Success	204
//	@Router		/sections/{id} [delete]
func (h *SectionHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
