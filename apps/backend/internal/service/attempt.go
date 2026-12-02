package service

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"time"

	"assessment/backend/internal/model"
	"assessment/backend/internal/repository"
)

// defaultDeadline dipakai saat assessment tidak punya time_limit_minutes.
const defaultDeadline = 24 * time.Hour

// AttemptService berisi logika bisnis pengerjaan assessment: mulai,
// menyimpan jawaban, submit, penilaian otomatis (all-or-nothing) dan manual.
type AttemptService struct {
	repo         repository.AttemptRepository
	assessments  repository.AssessmentRepository
}

func NewAttemptService(repo repository.AttemptRepository, assessments repository.AssessmentRepository) *AttemptService {
	return &AttemptService{repo: repo, assessments: assessments}
}

// Start membuat attempt baru (aturan 1: hanya versi published; aturan 4:
// deadline dihitung server; aturan 7: snapshot poin).
func (s *AttemptService) Start(ctx context.Context, assessmentID, userID string) (*model.Attempt, error) {
	a, err := s.assessments.FindByID(ctx, assessmentID)
	if err != nil {
		return nil, mapRepoErr(err, "get assessment")
	}
	if a.Status != model.AssessmentStatusPublished {
		return nil, fmt.Errorf("%w: assessment belum published (status: %s)", ErrInvalidState, a.Status)
	}
	if a.MaxAttempts != nil {
		n, err := s.repo.CountByUserAndAssessment(ctx, assessmentID, userID)
		if err != nil {
			return nil, fmt.Errorf("count attempts: %w", err)
		}
		if n >= *a.MaxAttempts {
			return nil, fmt.Errorf("%w: kuota attempt habis (maks %d)", ErrConflict, *a.MaxAttempts)
		}
	}

	limit := defaultDeadline
	if a.TimeLimitMinutes != nil {
		limit = time.Duration(*a.TimeLimitMinutes) * time.Minute
	}

	att, err := s.repo.CreateWithSnapshot(ctx, assessmentID, userID, time.Now().Add(limit))
	if err != nil {
		return nil, mapRepoErr(err, "start attempt")
	}
	return att, nil
}

// GetView merakit detail attempt untuk pemiliknya. Kunci jawaban hanya
// diungkap setelah attempt selesai (aturan 6).
func (s *AttemptService) GetView(ctx context.Context, attemptID, userID string) (*model.AttemptView, error) {
	att, err := s.repo.FindByID(ctx, attemptID)
	if err != nil {
		return nil, mapRepoErr(err, "get attempt")
	}
	if att.UserID != userID {
		return nil, ErrForbidden
	}
	reveal := att.Status != model.AttemptStatusInProgress
	return s.repo.LoadView(ctx, attemptID, reveal)
}

// GetFullView merakit detail attempt lengkap dengan kunci jawaban dan
// skor, untuk penilai.
func (s *AttemptService) GetFullView(ctx context.Context, attemptID string) (*model.AttemptView, error) {
	if _, err := s.repo.FindByID(ctx, attemptID); err != nil {
		return nil, mapRepoErr(err, "get attempt")
	}
	return s.repo.LoadView(ctx, attemptID, true)
}

func (s *AttemptService) ListMine(ctx context.Context, userID string) ([]model.AttemptListItem, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *AttemptService) ListByAssessment(ctx context.Context, assessmentID string) ([]model.AttemptListItem, error) {
	return s.repo.ListByAssessment(ctx, assessmentID)
}

// SaveAnswer menyimpan satu jawaban. Pilihan ganda mengirim choice_ids,
// isian/esai mengirim answer_text (aturan 8 dijaga di sini).
func (s *AttemptService) SaveAnswer(ctx context.Context, attemptID, userID, questionID string, answerText *string, choiceIDs []string) error {
	att, err := s.repo.FindByID(ctx, attemptID)
	if err != nil {
		return mapRepoErr(err, "get attempt")
	}
	if att.UserID != userID {
		return ErrForbidden
	}
	if err := s.checkOpen(att); err != nil {
		return err
	}

	qType, err := s.repo.QuestionTypeInAssessment(ctx, att.AssessmentID, questionID)
	if err != nil {
		return mapRepoErr(err, "get question")
	}

	in := repository.SaveAnswerInput{AttemptID: attemptID, QuestionID: questionID}
	if model.IsChoiceType(qType) {
		if answerText != nil {
			return fmt.Errorf("%w: soal %s tidak menerima answer_text", ErrValidation, qType)
		}
		if len(choiceIDs) == 0 {
			return fmt.Errorf("%w: choice_ids wajib untuk %s", ErrValidation, qType)
		}
		if qType == model.QuestionTypeSingleChoice && len(choiceIDs) > 1 {
			return fmt.Errorf("%w: single_choice hanya boleh satu pilihan", ErrValidation)
		}
		in.ChoiceIDs = choiceIDs
	} else {
		if len(choiceIDs) > 0 {
			return fmt.Errorf("%w: soal %s tidak menerima choice_ids", ErrValidation, qType)
		}
		if answerText == nil {
			return fmt.Errorf("%w: answer_text wajib untuk %s", ErrValidation, qType)
		}
		in.AnswerText = answerText
	}

	return mapRepoErr(s.repo.SaveAnswer(ctx, in), "save answer")
}

// Submit menutup attempt: cek deadline di server (aturan 5), lalu nilai
// pilihan ganda otomatis (all-or-nothing). Kalau tidak ada soal manual,
// attempt langsung graded.
func (s *AttemptService) Submit(ctx context.Context, attemptID, userID string) (*model.Attempt, error) {
	att, err := s.repo.FindByID(ctx, attemptID)
	if err != nil {
		return nil, mapRepoErr(err, "get attempt")
	}
	if att.UserID != userID {
		return nil, ErrForbidden
	}
	if att.Status != model.AttemptStatusInProgress {
		return nil, fmt.Errorf("%w: attempt sudah %s", ErrInvalidState, att.Status)
	}

	// Aturan 5: lewat deadline = expired, bukan submit.
	if time.Now().After(att.DeadlineAt) {
		if err := s.repo.MarkExpired(ctx, attemptID); err != nil {
			return nil, mapRepoErr(err, "expire attempt")
		}
		att, err = s.repo.FindByID(ctx, attemptID)
		return att, fmt.Errorf("%w: deadline terlewat, attempt ditandai expired", ErrInvalidState)
	}

	if err := s.repo.MarkSubmitted(ctx, attemptID); err != nil {
		return nil, mapRepoErr(err, "submit attempt")
	}

	if err := s.autoGrade(ctx, attemptID); err != nil {
		return nil, err
	}
	// Attempt tanpa soal manual langsung graded; graded_by NULL (sistem).
	if err := s.finalizeIfComplete(ctx, attemptID, ""); err != nil {
		return nil, err
	}

	att, err = s.repo.FindByID(ctx, attemptID)
	if err != nil {
		return nil, mapRepoErr(err, "get attempt")
	}
	return att, nil
}

// Grade menilai satu jawaban manual, lalu memfinalisasi attempt kalau semua
// jawaban sudah dinilai.
func (s *AttemptService) Grade(ctx context.Context, attemptID, answerID, graderID string, points float64, feedback *string) error {
	att, err := s.repo.FindByID(ctx, attemptID)
	if err != nil {
		return mapRepoErr(err, "get attempt")
	}
	if att.Status != model.AttemptStatusSubmitted && att.Status != model.AttemptStatusGraded {
		return fmt.Errorf("%w: attempt belum submitted (status: %s)", ErrInvalidState, att.Status)
	}
	if points < 0 {
		return fmt.Errorf("%w: points tidak boleh negatif", ErrValidation)
	}

	// is_correct untuk jawaban manual: dinilai berarti ada poin.
	isCorrect := points > 0
	if err := s.repo.UpdateAnswerGrading(ctx, attemptID, answerID, points, isCorrect, feedback, graderID); err != nil {
		return mapRepoErr(err, "grade answer") // 23514 -> points > possible
	}
	return s.finalizeIfComplete(ctx, attemptID, graderID)
}

// autoGrade menerapkan aturan all-or-nothing untuk pilihan ganda:
// benar hanya jika himpunan pilihan peserta IDENTIK dengan kunci.
func (s *AttemptService) autoGrade(ctx context.Context, attemptID string) error {
	items, err := s.repo.ListForGrading(ctx, attemptID)
	if err != nil {
		return fmt.Errorf("list for grading: %w", err)
	}
	for _, it := range items {
		if !model.IsChoiceType(it.Type) {
			continue
		}
		ok := sameSet(it.Selected, it.Correct)
		points := 0.0
		if ok {
			points = it.PointsPossible
		}
		// Auto-grade ditandai graded_by NULL (dikerjakan sistem).
		if err := s.repo.UpdateAnswerGrading(ctx, attemptID, it.AnswerID, points, ok, nil, ""); err != nil {
			return mapRepoErr(err, "auto grade")
		}
	}
	return nil
}

// finalizeIfComplete menghitung total dan menandai graded kalau tidak ada
// lagi jawaban tanpa skor. Dipanggil lagi saat re-grade untuk memperbarui
// total.
func (s *AttemptService) finalizeIfComplete(ctx context.Context, attemptID, graderID string) error {
	remaining, err := s.repo.HasUngraded(ctx, attemptID)
	if err != nil {
		return err
	}
	if remaining {
		return nil
	}

	att, err := s.repo.FindByID(ctx, attemptID)
	if err != nil {
		return mapRepoErr(err, "get attempt")
	}
	if att.Status != model.AttemptStatusSubmitted && att.Status != model.AttemptStatusGraded {
		return nil
	}

	earned, possible, err := s.repo.Totals(ctx, attemptID)
	if err != nil {
		return fmt.Errorf("totals: %w", err)
	}
	passed, err := s.passed(ctx, att.AssessmentID, earned, possible)
	if err != nil {
		return err
	}

	return mapRepoErr(s.repo.Finalize(ctx, attemptID, graderID, earned, passed), "finalize attempt")
}

// passed menghitung kelulusan: persentase >= passing_score (persen).
// Tanpa passing_score (atau total poin 0) dianggap lulus.
func (s *AttemptService) passed(ctx context.Context, assessmentID string, earned, possible float64) (bool, error) {
	a, err := s.assessments.FindByID(ctx, assessmentID)
	if err != nil {
		return false, mapRepoErr(err, "get assessment")
	}
	if a.PassingScore == nil || possible <= 0 {
		return true, nil
	}
	return earned/possible*100 >= *a.PassingScore, nil
}

// checkOpen memastikan attempt masih in_progress dan belum lewat deadline;
// kalau lewat, tandai expired dulu (aturan 5).
func (s *AttemptService) checkOpen(att *model.Attempt) error {
	if att.Status != model.AttemptStatusInProgress {
		return fmt.Errorf("%w: attempt sudah %s", ErrInvalidState, att.Status)
	}
	if time.Now().After(att.DeadlineAt) {
		_ = s.repo.MarkExpired(context.Background(), att.ID)
		return fmt.Errorf("%w: deadline terlewat, attempt ditandai expired", ErrInvalidState)
	}
	return nil
}

// sameSet membandingkan dua slice sebagai himpunan.
func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x := slices.Clone(a)
	y := slices.Clone(b)
	sort.Strings(x)
	sort.Strings(y)
	return slices.Equal(x, y)
}
