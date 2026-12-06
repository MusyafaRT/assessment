package handler

import (
	"net/http"

	"assessment/backend/internal/middleware"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AttemptHandler menangani endpoint pengerjaan assessment.
type AttemptHandler struct {
	service *service.AttemptService
}

func NewAttemptHandler(s *service.AttemptService) *AttemptHandler {
	return &AttemptHandler{service: s}
}

// SaveAnswerRequest payload penyimpanan satu jawaban.
type SaveAnswerRequest struct {
	QuestionID string   `json:"question_id" binding:"required" example:"uuid"`
	ChoiceIDs  []string `json:"choice_ids"`                     // untuk pilihan ganda
	AnswerText *string  `json:"answer_text" example:"fotosintesis adalah..."` // untuk isian/esai
}

// GradeAnswerRequest payload penilaian manual satu jawaban.
type GradeAnswerRequest struct {
	Points   *float64 `json:"points" binding:"required" example:"6"`
	Feedback *string  `json:"feedback" example:"Kurang penjelasan tentang klorofil"`
}

// Start membuat attempt baru pada versi assessment published.
//
//	@Summary		Start attempt
//	@Description	Buat sesi pengerjaan; deadline dihitung server.
//	@Tags			attempts
//	@Security		BearerAuth
//	@Produce		json
//	@Success		201	{object}	model.Attempt
//	@Failure		400	{object}	map[string]string
//	@Failure		404	{object}	map[string]string
//	@Failure		409	{object}	map[string]string
//	@Router			/assessments/{id}/attempts [post]
func (h *AttemptHandler) Start(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	att, err := h.service.Start(c.Request.Context(), c.Param("id"), userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, att)
}

// ListByAssessment mengembalikan semua attempt satu versi assessment.
//
//	@Summary	List attempts of an assessment
//	@Tags		attempts
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{array}	model.AttemptListItem
//	@Router		/assessments/{id}/attempts [get]
func (h *AttemptHandler) ListByAssessment(c *gin.Context) {
	list, err := h.service.ListByAssessment(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// ListMine mengembalikan semua attempt milik pengguna yang login.
//
//	@Summary	List my attempts
//	@Tags		attempts
//	@Security	BearerAuth
//	@Produce	json
//	@Success	200	{array}	model.AttemptListItem
//	@Router		/attempts [get]
func (h *AttemptHandler) ListMine(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	list, err := h.service.ListMine(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Get mengembalikan detail attempt milik sendiri. Kunci jawaban dan skor
// hanya muncul setelah attempt selesai (submitted/expired/graded).
//
//	@Summary		Get my attempt detail
//	@Description	Tanpa is_correct/model_answer/explanation_answer/skor selama masih dikerjakan.
//	@Tags			attempts
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	model.AttemptView
//	@Failure		403	{object}	map[string]string
//	@Failure		404	{object}	map[string]string
//	@Router			/attempts/{id} [get]
func (h *AttemptHandler) Get(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	v, err := h.service.GetView(c.Request.Context(), c.Param("id"), userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

// GetFull mengembalikan detail attempt lengkap (kunci + skor), untuk penilai.
//
//	@Summary		Get attempt detail with answer keys
//	@Tags			attempts
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	model.AttemptView
//	@Failure		404	{object}	map[string]string
//	@Router			/attempts/{id}/full [get]
func (h *AttemptHandler) GetFull(c *gin.Context) {
	v, err := h.service.GetFullView(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

// SaveAnswer menyimpan satu jawaban selama attempt berjalan.
//
//	@Summary		Save answer
//	@Description	Pilihan ganda kirim choice_ids; isian/esai kirim answer_text.
//	@Tags			attempts
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		SaveAnswerRequest	true	"Jawaban"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	map[string]string
//	@Failure		403		{object}	map[string]string
//	@Router			/attempts/{id}/answers [put]
func (h *AttemptHandler) SaveAnswer(c *gin.Context) {
	var req SaveAnswerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID, _ := middleware.UserIDFromContext(c)
	if err := h.service.SaveAnswer(c.Request.Context(), c.Param("id"), userID,
		req.QuestionID, req.AnswerText, req.ChoiceIDs); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}

// Submit menutup attempt; penilaian pilihan ganda otomatis all-or-nothing.
//
//	@Summary		Submit attempt
//	@Description	Lewat deadline (server) ditandai expired, bukan submitted.
//	@Tags			attempts
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	model.Attempt
//	@Failure		400	{object}	map[string]string
//	@Router			/attempts/{id}/submit [post]
func (h *AttemptHandler) Submit(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)
	att, err := h.service.Submit(c.Request.Context(), c.Param("id"), userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, att)
}

// Grade menilai manual satu jawaban (isian/esai).
//
//	@Summary		Grade an answer
//	@Description	Attempt otomatis jadi graded saat semua jawaban dinilai.
//	@Tags			attempts
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		GradeAnswerRequest	true	"Nilai"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	map[string]string
//	@Failure		404		{object}	map[string]string
//	@Router			/attempts/{id}/answers/{answerId}/grade [post]
func (h *AttemptHandler) Grade(c *gin.Context) {
	var req GradeAnswerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	graderID, _ := middleware.UserIDFromContext(c)
	if err := h.service.Grade(c.Request.Context(), c.Param("id"), c.Param("answerId"),
		graderID, *req.Points, req.Feedback); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "graded"})
}
