package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"assessment/backend/internal/crypto"
	"assessment/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SaveAnswerInput adalah payload penyimpanan satu jawaban.
type SaveAnswerInput struct {
	AttemptID  string
	QuestionID string
	AnswerText *string   // untuk short_answer/essay
	ChoiceIDs  []string  // untuk single_choice/multiple_choice; nil = jangan ubah pilihan
}

// AttemptRepository mendefinisikan akses data untuk attempts dan jawabannya.
type AttemptRepository interface {
	CountByUserAndAssessment(ctx context.Context, assessmentID, userID string) (int, error)
	// CreateWithSnapshot membuat attempt + baris attempt_answers untuk semua
	// soal pada versi tersebut (snapshot points_possible & max_score).
	CreateWithSnapshot(ctx context.Context, assessmentID, userID string, deadlineAt time.Time) (*model.Attempt, error)
	FindByID(ctx context.Context, id string) (*model.Attempt, error)
	ListByUser(ctx context.Context, userID string) ([]model.AttemptListItem, error)
	ListByAssessment(ctx context.Context, assessmentID string) ([]model.AttemptListItem, error)
	// QuestionTypeInAssessment memvalidasi soal memang bagian dari versi
	// assessment yang dikerjakan; ErrNotFound kalau tidak.
	QuestionTypeInAssessment(ctx context.Context, assessmentID, questionID string) (string, error)
	SaveAnswer(ctx context.Context, in SaveAnswerInput) error
	MarkSubmitted(ctx context.Context, id string) error
	MarkExpired(ctx context.Context, id string) error
	ListForGrading(ctx context.Context, attemptID string) ([]model.GradingAnswer, error)
	UpdateAnswerGrading(ctx context.Context, attemptID, answerID string, points float64, isCorrect bool, feedback *string, gradedBy string) error
	HasUngraded(ctx context.Context, attemptID string) (bool, error)
	Totals(ctx context.Context, attemptID string) (earned, possible float64, err error)
	Finalize(ctx context.Context, id, gradedBy string, totalScore float64, passed bool) error
	// LoadView merakit detail attempt. includeKeys=false TIDAK menyentuh
	// is_correct/model_answer sama sekali di level SQL (aturan 6).
	LoadView(ctx context.Context, attemptID string, includeKeys bool) (*model.AttemptView, error)
}

type attemptRepository struct {
	pool   *pgxpool.Pool
	cipher *crypto.Cipher
}

// NewAttemptRepository: cipher dipakai untuk mengenkripsi answer_text
// sebelum disimpan dan mendekripsinya saat dibaca.
func NewAttemptRepository(pool *pgxpool.Pool, cipher *crypto.Cipher) AttemptRepository {
	return &attemptRepository{pool: pool, cipher: cipher}
}

const attemptColumns = `id::text, assessment_id::text, user_id::text, attempt_number, status::text,
	started_at, deadline_at, submitted_at, expired_at, graded_at, graded_by::text,
	max_score, total_score, passed, created_at, updated_at`

func scanAttempt(scan func(dest ...any) error) (*model.Attempt, error) {
	a := &model.Attempt{}
	err := scan(&a.ID, &a.AssessmentID, &a.UserID, &a.AttemptNumber, &a.Status,
		&a.StartedAt, &a.DeadlineAt, &a.SubmittedAt, &a.ExpiredAt, &a.GradedAt,
		&a.GradedBy, &a.MaxScore, &a.TotalScore, &a.Passed, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *attemptRepository) CountByUserAndAssessment(ctx context.Context, assessmentID, userID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM attempts WHERE assessment_id = $1::uuid AND user_id = $2::uuid`,
		assessmentID, userID,
	).Scan(&n)
	return n, err
}

func (r *attemptRepository) CreateWithSnapshot(ctx context.Context, assessmentID, userID string, deadlineAt time.Time) (*model.Attempt, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) // no-op kalau sudah commit

	// max_score = total poin semua soal pada versi ini, di-snapshot sekarang.
	var maxScore float64
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(q.points), 0)
		FROM questions q
		JOIN assessment_sections s ON s.id = q.section_id
		WHERE s.assessment_id = $1::uuid`,
		assessmentID,
	).Scan(&maxScore); err != nil {
		return nil, fmt.Errorf("snapshot max_score: %w", err)
	}

	// Nomor attempt berurutan; race dijaga unique constraint (uq_attempts_number).
	var attemptNumber int
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(attempt_number), 0) + 1
		FROM attempts WHERE assessment_id = $1::uuid AND user_id = $2::uuid`,
		assessmentID, userID,
	).Scan(&attemptNumber); err != nil {
		return nil, fmt.Errorf("next attempt number: %w", err)
	}

	a, err := scanAttempt(func(dest ...any) error {
		return tx.QueryRow(ctx, `
			INSERT INTO attempts (assessment_id, user_id, attempt_number, deadline_at, max_score)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5)
			RETURNING `+attemptColumns,
			assessmentID, userID, attemptNumber, deadlineAt, maxScore,
		).Scan(dest...)
	})
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("create attempt: %w", err))
	}

	// Baris jawaban kosong untuk semua soal, points_possible di-snapshot.
	if _, err := tx.Exec(ctx, `
		INSERT INTO attempt_answers (attempt_id, question_id, points_possible)
		SELECT $1::uuid, q.id, q.points
		FROM questions q
		JOIN assessment_sections s ON s.id = q.section_id
		WHERE s.assessment_id = $2::uuid`,
		a.ID, assessmentID,
	); err != nil {
		return nil, fmt.Errorf("snapshot answers: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return a, nil
}

func (r *attemptRepository) FindByID(ctx context.Context, id string) (*model.Attempt, error) {
	a, err := scanAttempt(func(dest ...any) error {
		return r.pool.QueryRow(ctx,
			`SELECT `+attemptColumns+` FROM attempts WHERE id = $1::uuid`, id,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find attempt by id: %w", err)
	}
	return a, nil
}

const attemptListColumns = `a.id::text, a.assessment_id::text, a.user_id::text, a.attempt_number, a.status::text,
	a.started_at, a.deadline_at, a.submitted_at, a.expired_at, a.graded_at, a.graded_by::text,
	a.max_score, a.total_score, a.passed, a.created_at, a.updated_at, ast.title`

func scanAttemptListItem(scan func(dest ...any) error) (*model.AttemptListItem, error) {
	it := &model.AttemptListItem{}
	err := scan(&it.ID, &it.AssessmentID, &it.UserID, &it.AttemptNumber, &it.Status,
		&it.StartedAt, &it.DeadlineAt, &it.SubmittedAt, &it.ExpiredAt, &it.GradedAt,
		&it.GradedBy, &it.MaxScore, &it.TotalScore, &it.Passed, &it.CreatedAt, &it.UpdatedAt,
		&it.AssessmentTitle)
	if err != nil {
		return nil, err
	}
	return it, nil
}

func (r *attemptRepository) ListByUser(ctx context.Context, userID string) ([]model.AttemptListItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+attemptListColumns+`
		FROM attempts a JOIN assessments ast ON ast.id = a.assessment_id
		WHERE a.user_id = $1::uuid
		ORDER BY a.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list attempts by user: %w", err)
	}
	defer rows.Close()

	out := []model.AttemptListItem{}
	for rows.Next() {
		it, err := scanAttemptListItem(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *it)
	}
	return out, rows.Err()
}

func (r *attemptRepository) ListByAssessment(ctx context.Context, assessmentID string) ([]model.AttemptListItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+attemptListColumns+`
		FROM attempts a JOIN assessments ast ON ast.id = a.assessment_id
		WHERE a.assessment_id = $1::uuid
		ORDER BY a.created_at DESC`,
		assessmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("list attempts by assessment: %w", err)
	}
	defer rows.Close()

	out := []model.AttemptListItem{}
	for rows.Next() {
		it, err := scanAttemptListItem(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *it)
	}
	return out, rows.Err()
}

func (r *attemptRepository) QuestionTypeInAssessment(ctx context.Context, assessmentID, questionID string) (string, error) {
	var qType string
	err := r.pool.QueryRow(ctx, `
		SELECT q.type::text
		FROM questions q
		JOIN assessment_sections s ON s.id = q.section_id
		WHERE q.id = $2::uuid AND s.assessment_id = $1::uuid`,
		assessmentID, questionID,
	).Scan(&qType)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("question type in assessment: %w", err)
	}
	return qType, nil
}

func (r *attemptRepository) SaveAnswer(ctx context.Context, in SaveAnswerInput) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // no-op kalau sudah commit

	encText, err := encryptStr(r.cipher, in.AnswerText)
	if err != nil {
		return fmt.Errorf("encrypt answer_text: %w", err)
	}
	var answerID string
	err = tx.QueryRow(ctx, `
		INSERT INTO attempt_answers (attempt_id, question_id, answer_text, points_possible)
		VALUES ($1::uuid, $2::uuid, $3, (SELECT points FROM questions WHERE id = $2::uuid))
		ON CONFLICT (attempt_id, question_id)
		DO UPDATE SET answer_text = EXCLUDED.answer_text, updated_at = now()
		RETURNING id::text`,
		in.AttemptID, in.QuestionID, encText,
	).Scan(&answerID)
	if err != nil {
		return mapPgErr(fmt.Errorf("save answer: %w", err))
	}

	if in.ChoiceIDs != nil {
		// Ganti seluruh pilihan: hapus lama, isi baru.
		if _, err := tx.Exec(ctx, `
			DELETE FROM attempt_answer_choices WHERE attempt_answer_id = $1::uuid`,
			answerID,
		); err != nil {
			return fmt.Errorf("clear choices: %w", err)
		}
		if len(in.ChoiceIDs) > 0 {
			ct, err := tx.Exec(ctx, `
				INSERT INTO attempt_answer_choices (attempt_answer_id, question_choice_id)
				SELECT $1::uuid, c.id
				FROM question_choices c
				WHERE c.question_id = $2::uuid AND c.id = ANY($3::uuid[])`,
				answerID, in.QuestionID, in.ChoiceIDs,
			)
			if err != nil {
				return mapPgErr(fmt.Errorf("save choices: %w", err))
			}
			// Kalau ada id yang bukan milik soal ini, jumlah baris tidak cocok.
			if int(ct.RowsAffected()) != len(in.ChoiceIDs) {
				return ErrInvalid
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *attemptRepository) MarkSubmitted(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `
		UPDATE attempts SET status = 'submitted', submitted_at = now(), updated_at = now()
		WHERE id = $1::uuid AND status = 'in_progress'`,
		id,
	)
	if err != nil {
		return mapPgErr(fmt.Errorf("submit attempt: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *attemptRepository) MarkExpired(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `
		UPDATE attempts SET status = 'expired', expired_at = now(), updated_at = now()
		WHERE id = $1::uuid AND status = 'in_progress'`,
		id,
	)
	if err != nil {
		return mapPgErr(fmt.Errorf("expire attempt: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *attemptRepository) ListForGrading(ctx context.Context, attemptID string) ([]model.GradingAnswer, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT aa.id::text, aa.question_id::text, q.type::text, aa.points_possible,
		       COALESCE(ARRAY(
		           SELECT aac.question_choice_id::text
		           FROM attempt_answer_choices aac WHERE aac.attempt_answer_id = aa.id
		       ), '{}'),
		       COALESCE(ARRAY(
		           SELECT qc.id::text
		           FROM question_choices qc WHERE qc.question_id = q.id AND qc.is_correct
		       ), '{}')
		FROM attempt_answers aa
		JOIN questions q ON q.id = aa.question_id
		WHERE aa.attempt_id = $1::uuid`,
		attemptID,
	)
	if err != nil {
		return nil, fmt.Errorf("list for grading: %w", err)
	}
	defer rows.Close()

	out := []model.GradingAnswer{}
	for rows.Next() {
		var g model.GradingAnswer
		if err := rows.Scan(&g.AnswerID, &g.QuestionID, &g.Type, &g.PointsPossible,
			&g.Selected, &g.Correct); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *attemptRepository) UpdateAnswerGrading(ctx context.Context, attemptID, answerID string, points float64, isCorrect bool, feedback *string, gradedBy string) error {
	ct, err := r.pool.Exec(ctx, `
		UPDATE attempt_answers SET
			points_earned = $3, is_correct = $4, feedback = $5,
			graded_by = NULLIF($6::text, '')::uuid, graded_at = now(), updated_at = now()
		WHERE id = $2::uuid AND attempt_id = $1::uuid`,
		attemptID, answerID, points, isCorrect, feedback, gradedBy,
	)
	if err != nil {
		// 23514 = points_earned > points_possible (CHECK constraint).
		return mapPgErr(fmt.Errorf("grade answer: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *attemptRepository) HasUngraded(ctx context.Context, attemptID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM attempt_answers
			WHERE attempt_id = $1::uuid AND points_earned IS NULL
		)`,
		attemptID,
	).Scan(&exists)
	return exists, err
}

func (r *attemptRepository) Totals(ctx context.Context, attemptID string) (float64, float64, error) {
	var earned, possible float64
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(points_earned), 0), COALESCE(SUM(points_possible), 0)
		FROM attempt_answers WHERE attempt_id = $1::uuid`,
		attemptID,
	).Scan(&earned, &possible)
	return earned, possible, err
}

func (r *attemptRepository) Finalize(ctx context.Context, id, gradedBy string, totalScore float64, passed bool) error {
	ct, err := r.pool.Exec(ctx, `
		UPDATE attempts SET
			status = 'graded', graded_at = now(), graded_by = NULLIF($2::text, '')::uuid,
			total_score = $3, passed = $4, updated_at = now()
		WHERE id = $1::uuid AND status IN ('submitted', 'graded')`,
		id, gradedBy, totalScore, passed,
	)
	if err != nil {
		return mapPgErr(fmt.Errorf("finalize attempt: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// LoadView merakit AttemptView: attempt + judul + pohon section/question/
// choice + jawaban peserta. includeKeys=false tidak meng-select kolom kunci
// sama sekali, jadi mustahil bocor lewat respons peserta.
func (r *attemptRepository) LoadView(ctx context.Context, attemptID string, includeKeys bool) (*model.AttemptView, error) {
	v := &model.AttemptView{}
	a, err := scanAttempt(func(dest ...any) error {
		return r.pool.QueryRow(ctx,
			`SELECT `+attemptColumns+` FROM attempts WHERE id = $1::uuid`, attemptID,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load attempt: %w", err)
	}
	v.Attempt = *a

	if err := r.pool.QueryRow(ctx, `
		SELECT title FROM assessments WHERE id = $1::uuid`,
		a.AssessmentID,
	).Scan(&v.AssessmentTitle); err != nil {
		return nil, fmt.Errorf("load assessment title: %w", err)
	}

	// --- Soal per section ---
	type sq struct {
		SectionID, SectionTitle string
		SectionPosition         int
		model.QuestionView
	}
	qKeys := ""
	choiceKeys := ""
	if includeKeys {
		qKeys = `, q.model_answer, q.explanation_answer`
		choiceKeys = `, qc.is_correct`
	}
	rows, err := r.pool.Query(ctx, `
		SELECT s.id::text, s.title, s.position, q.id::text, q.type::text, q.text, q.points, q.position`+qKeys+`
		FROM assessment_sections s
		JOIN questions q ON q.section_id = s.id
		WHERE s.assessment_id = $1::uuid
		ORDER BY s.position, q.position`,
		a.AssessmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("load questions: %w", err)
	}
	defer rows.Close()

	var flat []sq
	for rows.Next() {
		var x sq
		var modelAnswer []byte
		var explanationAnswer []byte
		dest := []any{&x.SectionID, &x.SectionTitle, &x.SectionPosition,
			&x.ID, &x.Type, &x.Text, &x.Points, &x.Position}
		if includeKeys {
			dest = append(dest, &modelAnswer, &explanationAnswer)
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		if includeKeys {
			ma, err := decryptStr(r.cipher, modelAnswer)
			if err != nil {
				return nil, fmt.Errorf("decrypt model_answer: %w", err)
			}
			x.ModelAnswer = ma
			ea, err := decryptStr(r.cipher, explanationAnswer)
			if err != nil {
				return nil, fmt.Errorf("decrypt explanation_answer: %w", err)
			}
			x.ExplanationAnswer = ea
		}
		flat = append(flat, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Lokasi soal berdasarkan indeks (bukan pointer — append bisa
	// merealokasi backing array dan membatalkan pointer lama).
	type qLoc struct{ secIdx, qIdx int }
	loc := map[string]qLoc{}
	for _, x := range flat {
		secIdx := -1
		for i := range v.Sections {
			if v.Sections[i].ID == x.SectionID {
				secIdx = i
				break
			}
		}
		if secIdx == -1 {
			v.Sections = append(v.Sections, model.AttemptSectionView{
				ID: x.SectionID, Title: x.SectionTitle, Position: x.SectionPosition,
			})
			secIdx = len(v.Sections) - 1
		}
		v.Sections[secIdx].Questions = append(v.Sections[secIdx].Questions, x.QuestionView)
		loc[x.ID] = qLoc{secIdx, len(v.Sections[secIdx].Questions) - 1}
	}

	// --- Pilihan jawaban ---
	crows, err := r.pool.Query(ctx, `
		SELECT qc.question_id::text, qc.id::text, qc.content, qc.position`+choiceKeys+`
		FROM question_choices qc
		JOIN questions q ON q.id = qc.question_id
		JOIN assessment_sections s ON s.id = q.section_id
		WHERE s.assessment_id = $1::uuid
		ORDER BY qc.position`,
		a.AssessmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("load choices: %w", err)
	}
	defer crows.Close()
	for crows.Next() {
		var questionID string
		var cv model.ChoiceView
		var isCorrect *bool
		dest := []any{&questionID, &cv.ID, &cv.Content, &cv.Position}
		if includeKeys {
			dest = append(dest, &isCorrect)
		}
		if err := crows.Scan(dest...); err != nil {
			return nil, err
		}
		if includeKeys {
			cv.IsCorrect = isCorrect
		}
		if l, ok := loc[questionID]; ok {
			qv := &v.Sections[l.secIdx].Questions[l.qIdx]
			qv.Choices = append(qv.Choices, cv)
		}
	}
	if err := crows.Err(); err != nil {
		return nil, err
	}

	// --- Jawaban peserta ---
	arows, err := r.pool.Query(ctx, `
		SELECT aa.question_id::text, aa.id::text, aa.answer_text`+aKeys(includeKeys)+`
		FROM attempt_answers aa
		JOIN questions q ON q.id = aa.question_id
		WHERE aa.attempt_id = $1::uuid`,
		attemptID,
	)
	if err != nil {
		return nil, fmt.Errorf("load answers: %w", err)
	}
	defer arows.Close()
	for arows.Next() {
		var questionID string
		var answerText []byte
		av := model.AnswerView{ChoiceIDs: []string{}}
		dest := []any{&questionID, &av.ID, &answerText}
		if includeKeys {
			dest = append(dest, &av.PointsPossible, &av.PointsEarned, &av.IsCorrect, &av.Feedback)
		}
		if err := arows.Scan(dest...); err != nil {
			return nil, err
		}
		at, err := decryptStr(r.cipher, answerText)
		if err != nil {
			return nil, fmt.Errorf("decrypt answer_text: %w", err)
		}
		av.AnswerText = at
		if l, ok := loc[questionID]; ok {
			v.Sections[l.secIdx].Questions[l.qIdx].Answer = &av
		}
	}
	if err := arows.Err(); err != nil {
		return nil, err
	}

	// Pilihan yang dipilih peserta (selalu boleh: itu jawaban dia sendiri).
	srows, err := r.pool.Query(ctx, `
		SELECT aa.question_id::text, aac.question_choice_id::text
		FROM attempt_answers aa
		JOIN attempt_answer_choices aac ON aac.attempt_answer_id = aa.id
		WHERE aa.attempt_id = $1::uuid`,
		attemptID,
	)
	if err != nil {
		return nil, fmt.Errorf("load selected choices: %w", err)
	}
	defer srows.Close()
	for srows.Next() {
		var questionID, choiceID string
		if err := srows.Scan(&questionID, &choiceID); err != nil {
			return nil, err
		}
		if l, ok := loc[questionID]; ok {
			if av := v.Sections[l.secIdx].Questions[l.qIdx].Answer; av != nil {
				av.ChoiceIDs = append(av.ChoiceIDs, choiceID)
			}
		}
	}
	if err := srows.Err(); err != nil {
		return nil, err
	}

	return v, nil
}

// aKeys menyusun kolom tambahan query jawaban saat reveal.
func aKeys(includeKeys bool) string {
	if !includeKeys {
		return ""
	}
	return `, aa.points_possible, aa.points_earned, aa.is_correct, aa.feedback`
}
