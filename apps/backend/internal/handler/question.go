package handler

import (
	"net/http"

	"assessment/backend/internal/repository"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// QuestionHandler menangani endpoint questions.
type QuestionHandler struct {
	service *service.QuestionService
}

func NewQuestionHandler(s *service.QuestionService) *QuestionHandler {
	return &QuestionHandler{service: s}
}

// CreateQuestionRequest payload pembuatan soal.
type CreateQuestionRequest struct {
	Type              string   `json:"type" binding:"required" example:"single_choice"`
	Text              string   `json:"text" binding:"required" example:"Ibukota Indonesia?"`
	Points            *float64 `json:"points" example:"2"`
	ModelAnswer       *string  `json:"model_answer"`
	ExplanationAnswer *string  `json:"explanation_answer"`
	Position          *int     `json:"position"`
}

// UpdateQuestionRequest payload pembaruan soal; nil = biarkan.
type UpdateQuestionRequest struct {
	Type              *string  `json:"type"`
	Text              *string  `json:"text" binding:"omitempty,min=1"`
	Points            *float64 `json:"points"`
	ModelAnswer       *string  `json:"model_answer"`
	ExplanationAnswer *string  `json:"explanation_answer"`
	Position          *int     `json:"position"`
}

// Create membuat soal dalam satu section (draft only).
//
//	@Summary		Create question
//	@Tags			questions
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateQuestionRequest	true	"Data soal"
//	@Success		201		{object}	model.Question
//	@Failure		400		{object}	map[string]string
//	@Router			/sections/{id}/questions [post]
func (h *QuestionHandler) Create(c *gin.Context) {
	var req CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	points := 1.0
	if req.Points != nil {
		points = *req.Points
	}
	q, err := h.service.Create(c.Request.Context(), c.Param("id"),
		req.Type, req.Text, points, req.ModelAnswer, req.ExplanationAnswer, req.Position)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, q)
}

// List mengembalikan semua soal satu section.
//
//	@Summary	List questions
//	@Tags		questions
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{array}	model.Question
//	@Router		/sections/{id}/questions [get]
func (h *QuestionHandler) List(c *gin.Context) {
	list, err := h.service.ListBySection(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Get mengembalikan satu soal.
//
//	@Summary	Get question
//	@Tags		questions
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	model.Question
//	@Failure	404	{object}	map[string]string
//	@Router		/questions/{id} [get]
func (h *QuestionHandler) Get(c *gin.Context) {
	q, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, q)
}

// Update memperbarui soal (draft only).
//
//	@Summary	Update question
//	@Tags		questions
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		UpdateQuestionRequest	true	"Field yang diubah"
//	@Success	200		{object}	model.Question
//	@Router		/questions/{id} [patch]
func (h *QuestionHandler) Update(c *gin.Context) {
	var req UpdateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	q, err := h.service.Update(c.Request.Context(), c.Param("id"), repository.QuestionUpdate{
		Type: req.Type, Text: req.Text, Points: req.Points,
		ModelAnswer: req.ModelAnswer, ExplanationAnswer: req.ExplanationAnswer, Position: req.Position,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, q)
}

// Delete menghapus soal (draft only).
//
//	@Summary	Delete question
//	@Tags		questions
//	@Security	BearerAuth
//	@Success	204
//	@Router		/questions/{id} [delete]
func (h *QuestionHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
