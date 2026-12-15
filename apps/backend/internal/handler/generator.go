package handler

import (
	"net/http"

	"assessment/backend/internal/middleware"
	"assessment/backend/internal/model"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// GeneratorHandler menangani endpoint pembuatan assessment/soal dengan AI.
type GeneratorHandler struct {
	service *service.GeneratorService
}

// NewGeneratorHandler membuat instance GeneratorHandler baru.
func NewGeneratorHandler(s *service.GeneratorService) *GeneratorHandler {
	return &GeneratorHandler{service: s}
}

// GenerateAssessmentRequest payload generate assessment + soal otomatis.
type GenerateAssessmentRequest struct {
	AssessmentID     *string  `json:"assessment_id"`
	SectionID        *string  `json:"section_id"`
	CourseID         *string  `json:"course_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Title            string   `json:"title" example:"Kuis Aljabar Linear"`
	Description      *string  `json:"description" example:"Kuis otomatis dari Modul 1"`
	Instructions     *string  `json:"instructions"`
	Topic            string   `json:"topic" example:"Operasi matriks dan determinan"`
	SourceText       string   `json:"source_text" example:"Matriks adalah susunan bilangan berbentuk persegi panjang..."`
	RagQuery         string   `json:"rag_query" example:"matriks identitas dan determinan"`
	DocumentIDs      []string `json:"document_ids"`
	NumQuestions     int      `json:"num_questions" example:"5"`
	QuestionTypes    []string `json:"question_types" example:"single_choice,multiple_choice"`
	Difficulty       string   `json:"difficulty" example:"medium"`
	Language         string   `json:"language" example:"id"`
	Points           *float64 `json:"points" example:"1"`
	TimeLimitMinutes *int     `json:"time_limit_minutes" example:"30"`
	SectionTitle     string   `json:"section_title" example:"Bagian A"`
}

// GeneratedQuestionResponse satu soal hasil AI beserta pilihan jawabannya.
type GeneratedQuestionResponse struct {
	Question *model.Question        `json:"question"`
	Choices  []model.QuestionChoice `json:"choices"`
}

// GenerateAssessmentResponse hasil generate assessment lengkap.
type GenerateAssessmentResponse struct {
	Assessment *model.Assessment           `json:"assessment"`
	Section    *model.Section              `json:"section"`
	Questions  []GeneratedQuestionResponse `json:"questions"`
	Model      string                      `json:"model"`
}

// Generate membuat assessment draft + section + soal + pilihan memakai LLM OpenRouter.
//
//	@Summary		Generate assessment & questions with AI
//	@Description	Membuat assessment draft lengkap dari topik, teks materi, dan/atau semantic search RAG. Hanya instructor/admin. Memerlukan BE_OPENROUTER_API_KEY dan BE_OPENROUTER_MODEL.
//	@Tags			ai
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		GenerateAssessmentRequest	true	"Parameter generasi"
//	@Success		201		{object}	GenerateAssessmentResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		503		{object}	map[string]string
//	@Router			/assessments/generate [post]
func (h *GeneratorHandler) Generate(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)

	var req GenerateAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	points := 1.0
	if req.Points != nil {
		points = *req.Points
	}

	result, err := h.service.Generate(c.Request.Context(), service.GenerateAssessmentInput{
		AssessmentID:     req.AssessmentID,
		SectionID:        req.SectionID,
		CourseID:         req.CourseID,
		Title:            req.Title,
		Description:      req.Description,
		Instructions:     req.Instructions,
		Topic:            req.Topic,
		SourceText:       req.SourceText,
		RagQuery:         req.RagQuery,
		DocumentIDs:      req.DocumentIDs,
		NumQuestions:     req.NumQuestions,
		QuestionTypes:    req.QuestionTypes,
		Difficulty:       req.Difficulty,
		Language:         req.Language,
		Points:           points,
		TimeLimitMinutes: req.TimeLimitMinutes,
		SectionTitle:     req.SectionTitle,
		CreatedBy:        userID,
	})
	if err != nil {
		respondError(c, err)
		return
	}

	resp := GenerateAssessmentResponse{
		Assessment: result.Assessment,
		Section:    result.Section,
		Questions:  make([]GeneratedQuestionResponse, len(result.Questions)),
		Model:      result.Model,
	}
	for i, q := range result.Questions {
		resp.Questions[i] = GeneratedQuestionResponse{Question: q.Question, Choices: q.Choices}
	}
	c.JSON(http.StatusCreated, resp)
}
