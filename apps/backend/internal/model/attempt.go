package model

import "time"

// Status attempt.
const (
	AttemptStatusInProgress = "in_progress"
	AttemptStatusSubmitted  = "submitted"
	AttemptStatusExpired    = "expired"
	AttemptStatusGraded     = "graded"
)

// Attempt adalah satu sesi pengerjaan oleh satu peserta pada satu VERSI
// assessment. Waktu dihitung server.
type Attempt struct {
	ID            string     `json:"id"`
	AssessmentID  string     `json:"assessment_id"`
	UserID        string     `json:"user_id"`
	AttemptNumber int        `json:"attempt_number"`
	Status        string     `json:"status"`
	StartedAt     time.Time  `json:"started_at"`
	DeadlineAt    time.Time  `json:"deadline_at"`
	SubmittedAt   *time.Time `json:"submitted_at"`
	ExpiredAt     *time.Time `json:"expired_at"`
	GradedAt      *time.Time `json:"graded_at"`
	GradedBy      *string    `json:"graded_by"`
	MaxScore      *float64   `json:"max_score"`
	TotalScore    *float64   `json:"total_score"`
	Passed        *bool      `json:"passed"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// AttemptListItem adalah attempt plus judul assessment untuk daftar.
type AttemptListItem struct {
	Attempt
	AssessmentTitle string `json:"assessment_title"`
}

// AttemptView adalah respons detail attempt untuk peserta maupun penilai.
// Kolom kunci jawaban hanya diisi saat reveal (attempt sudah selesai).
type AttemptView struct {
	Attempt
	AssessmentTitle string              `json:"assessment_title"`
	Sections        []AttemptSectionView `json:"sections"`
}

// AttemptSectionView adalah section beserta soal-soalnya dalam satu attempt.
type AttemptSectionView struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	Position  int            `json:"position"`
	Questions []QuestionView `json:"questions"`
}

// QuestionView adalah soal yang dilihat peserta: tanpa model_answer,
// explanation_answer, dan is_correct sampai attempt selesai.
type QuestionView struct {
	ID          string       `json:"id"`
	Type        string       `json:"type"`
	Text        string       `json:"text"`
	Points      float64      `json:"points"`
	Position    int          `json:"position"`
	Choices     []ChoiceView `json:"choices,omitempty"`
	Answer            *AnswerView  `json:"answer,omitempty"`
	ModelAnswer       *string      `json:"model_answer,omitempty"`       // hanya saat reveal
	ExplanationAnswer *string      `json:"explanation_answer,omitempty"` // hanya saat reveal
}

// ChoiceView adalah pilihan jawaban tanpa kunci, kecuali saat reveal.
type ChoiceView struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	Position  int    `json:"position"`
	IsCorrect *bool  `json:"is_correct,omitempty"` // hanya saat reveal
}

// AnswerView adalah jawaban peserta untuk satu soal. Skor dan feedback
// hanya diisi saat reveal.
type AnswerView struct {
	ID         string   `json:"id"` // id attempt_answers, dipakai endpoint grade
	AnswerText *string  `json:"answer_text"`
	ChoiceIDs  []string `json:"choice_ids"` // kosong = [] supaya JSON stabil

	IsCorrect      *bool    `json:"is_correct,omitempty"`       // hanya saat reveal
	PointsPossible *float64 `json:"points_possible,omitempty"` // hanya saat reveal
	PointsEarned   *float64 `json:"points_earned,omitempty"`   // hanya saat reveal
	Feedback       *string  `json:"feedback,omitempty"`         // hanya saat reveal
}

// GradingAnswer adalah data satu jawaban yang dipakai penilaian otomatis.
type GradingAnswer struct {
	AnswerID       string
	QuestionID     string
	Type           string
	PointsPossible float64
	Selected       []string // id pilihan yang dipilih peserta
	Correct        []string // id pilihan yang benar
}

// QuestionStat ringkasan satu soal untuk validasi sebelum publish.
type QuestionStat struct {
	QuestionID string
	Type       string
	NChoices   int
	NCorrect   int
}
