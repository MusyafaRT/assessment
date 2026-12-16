package model

import "time"

// Status assessment.
const (
	AssessmentStatusDraft     = "draft"
	AssessmentStatusPublished = "published"
	AssessmentStatusArchived  = "archived"
)

// Tipe soal.
const (
	QuestionTypeSingleChoice   = "single_choice"
	QuestionTypeMultipleChoice = "multiple_choice"
	QuestionTypeShortAnswer    = "short_answer"
	QuestionTypeEssay          = "essay"
)

// QuestionTypes adalah daftar tipe soal yang dikenal aplikasi.
var QuestionTypes = []string{
	QuestionTypeSingleChoice,
	QuestionTypeMultipleChoice,
	QuestionTypeShortAnswer,
	QuestionTypeEssay,
}

// IsChoiceType melaporkan apakah tipe soal memakai question_choices.
func IsChoiceType(qType string) bool {
	return qType == QuestionTypeSingleChoice || qType == QuestionTypeMultipleChoice
}

// Assessment adalah satu VERSI ujian. Semua versi dari ujian yang sama
// berbagi lineage_id; attempt menunjuk id versi tertentu.
type Assessment struct {
	ID               string     `json:"id"`
	LineageID        string     `json:"lineage_id"`
	Version          int        `json:"version"`
	CourseID         *string    `json:"course_id"`
	Title            string     `json:"title"`
	Description      *string    `json:"description"`
	Instructions     *string    `json:"instructions"`
	Status           string     `json:"status"`
	TimeLimitMinutes *int       `json:"time_limit_minutes"`
	PassingScore     *float64   `json:"passing_score"` // persen 0-100
	MaxAttempts      *int       `json:"max_attempts"`
	TotalSections    int        `json:"total_sections"`
	TotalQuestion    int        `json:"total_question"`
	CreatedBy        string     `json:"created_by"`
	PublishedAt      *time.Time `json:"published_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// Section adalah pengelompokan soal dalam satu versi assessment.
type Section struct {
	ID                string    `json:"id"`
	AssessmentID      string    `json:"assessment_id"`
	Title             string    `json:"title"`
	Description       *string   `json:"description"`
	Position          int       `json:"position"`
	TimeLimitMinutes  *int      `json:"time_limit_minutes"`
	Weight            float64   `json:"weight"`
	TargetQuestions   *int      `json:"target_questions,omitempty"`
	PointsPerQuestion *float64  `json:"points_per_question,omitempty"`
	Topic             *string   `json:"topic,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Question adalah soal. ModelAnswer hanya untuk short_answer/essay dan
// HANYA boleh dikirim ke penilai, bukan peserta.
type Question struct {
	ID           string    `json:"id"`
	SectionID    string    `json:"section_id"`
	Type         string    `json:"type"`
	Text         string    `json:"text"`
	Points            float64   `json:"points"`
	ModelAnswer       *string   `json:"model_answer,omitempty"`
	ExplanationAnswer *string   `json:"explanation_answer,omitempty"`
	Position          int       `json:"position"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// QuestionChoice adalah pilihan jawaban soal pilihan ganda.
// IsCorrect tidak boleh ikut respons API untuk peserta.
type QuestionChoice struct {
	ID         string    `json:"id"`
	QuestionID string    `json:"question_id"`
	Content    string    `json:"content"`
	IsCorrect  bool      `json:"is_correct"`
	Position   int       `json:"position"`
	CreatedAt  time.Time `json:"created_at"`
}
