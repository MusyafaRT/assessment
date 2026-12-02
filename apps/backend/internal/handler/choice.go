package handler

import (
	"net/http"

	"assessment/backend/internal/repository"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// ChoiceHandler menangani endpoint question_choices.
// Hanya untuk penulis soal; respons untuk peserta lewat endpoint attempt.
type ChoiceHandler struct {
	service *service.ChoiceService
}

func NewChoiceHandler(s *service.ChoiceService) *ChoiceHandler {
	return &ChoiceHandler{service: s}
}

// CreateChoiceRequest payload pembuatan pilihan.
type CreateChoiceRequest struct {
	Content   string `json:"content" binding:"required" example:"Jakarta"`
	IsCorrect bool   `json:"is_correct" example:"true"`
	Position  *int   `json:"position"`
}

// UpdateChoiceRequest payload pembaruan pilihan; nil = biarkan.
type UpdateChoiceRequest struct {
	Content   *string `json:"content" binding:"omitempty,min=1"`
	IsCorrect *bool   `json:"is_correct"`
	Position  *int    `json:"position"`
}

// Create membuat pilihan untuk soal pilihan ganda (draft only).
//
//	@Summary		Create choice
//	@Tags			choices
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateChoiceRequest	true	"Data pilihan"
//	@Success		201		{object}	model.QuestionChoice
//	@Failure		400		{object}	map[string]string
//	@Router			/questions/{id}/choices [post]
func (h *ChoiceHandler) Create(c *gin.Context) {
	var req CreateChoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	choice, err := h.service.Create(c.Request.Context(), c.Param("id"),
		req.Content, req.IsCorrect, req.Position)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, choice)
}

// List mengembalikan semua pilihan satu soal (termasuk kunci).
//
//	@Summary	List choices
//	@Tags		choices
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{array}	model.QuestionChoice
//	@Router		/questions/{id}/choices [get]
func (h *ChoiceHandler) List(c *gin.Context) {
	list, err := h.service.ListByQuestion(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Get mengembalikan satu pilihan.
//
//	@Summary	Get choice
//	@Tags		choices
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{object}	model.QuestionChoice
//	@Failure	404	{object}	map[string]string
//	@Router		/choices/{id} [get]
func (h *ChoiceHandler) Get(c *gin.Context) {
	choice, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, choice)
}

// Update memperbarui pilihan (draft only).
//
//	@Summary	Update choice
//	@Tags		choices
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		UpdateChoiceRequest	true	"Field yang diubah"
//	@Success	200		{object}	model.QuestionChoice
//	@Router		/choices/{id} [patch]
func (h *ChoiceHandler) Update(c *gin.Context) {
	var req UpdateChoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	choice, err := h.service.Update(c.Request.Context(), c.Param("id"), repository.ChoiceUpdate{
		Content: req.Content, IsCorrect: req.IsCorrect, Position: req.Position,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, choice)
}

// Delete menghapus pilihan (draft only).
//
//	@Summary	Delete choice
//	@Tags		choices
//	@Security	BearerAuth
//	@Success	204
//	@Router		/choices/{id} [delete]
func (h *ChoiceHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
