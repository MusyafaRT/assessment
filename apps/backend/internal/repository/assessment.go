package repository

import (
	"context"
	"errors"
	"fmt"

	"assessment/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AssessmentFilter untuk List.
type AssessmentFilter struct {
	Status    *string
	CourseID  *string
	LineageID *string
}

// AssessmentRepository mendefinisikan akses data untuk assessments.
// Catatan: perubahan pada baris berstatus published dijaga di service.
type AssessmentRepository interface {
	Create(ctx context.Context, in AssessmentInput, createdBy string) (*model.Assessment, error)
	FindByID(ctx context.Context, id string) (*model.Assessment, error)
	List(ctx context.Context, f AssessmentFilter) ([]model.Assessment, error)
	Update(ctx context.Context, id string, in AssessmentUpdate) (*model.Assessment, error)
	Delete(ctx context.Context, id string) error
	// Publish mengunci versi: status -> published (hanya dari draft).
	Publish(ctx context.Context, id string) (*model.Assessment, error)
	// CreateNewVersion menyalin assessment + seluruh pohon soal ke versi
	// draft baru pada lineage yang sama, dalam satu transaksi.
	CreateNewVersion(ctx context.Context, id string) (*model.Assessment, error)
	// QuestionStats untuk validasi sebelum publish.
	QuestionStats(ctx context.Context, id string) ([]model.QuestionStat, error)
}

// AssessmentInput adalah data pembuatan assessment versi 1.
type AssessmentInput struct {
	CourseID         *string
	Title            string
	Description      *string
	Instructions     *string
	TimeLimitMinutes *int
	PassingScore     *float64
	MaxAttempts      *int
}

// AssessmentUpdate adalah field yang boleh diubah; nil = biarkan.
type AssessmentUpdate struct {
	CourseID         *string
	Title            *string
	Description      *string
	Instructions     *string
	TimeLimitMinutes *int
	PassingScore     *float64
	MaxAttempts      *int
}

type assessmentRepository struct {
	pool *pgxpool.Pool
}

func NewAssessmentRepository(pool *pgxpool.Pool) AssessmentRepository {
	return &assessmentRepository{pool: pool}
}

const assessmentColumns = `id::text, lineage_id::text, version, course_id::text, title,
	description, instructions, status::text, time_limit_minutes, passing_score,
	max_attempts, created_by::text, published_at, created_at, updated_at`

func scanAssessment(scan func(dest ...any) error) (*model.Assessment, error) {
	a := &model.Assessment{}
	err := scan(&a.ID, &a.LineageID, &a.Version, &a.CourseID, &a.Title,
		&a.Description, &a.Instructions, &a.Status, &a.TimeLimitMinutes,
		&a.PassingScore, &a.MaxAttempts, &a.CreatedBy, &a.PublishedAt,
		&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *assessmentRepository) Create(ctx context.Context, in AssessmentInput, createdBy string) (*model.Assessment, error) {
	a, err := scanAssessment(func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			INSERT INTO assessments (lineage_id, version, course_id, title, description,
				instructions, time_limit_minutes, passing_score, max_attempts, created_by)
			VALUES (gen_random_uuid(), 1, $1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING `+assessmentColumns,
			in.CourseID, in.Title, in.Description, in.Instructions,
			in.TimeLimitMinutes, in.PassingScore, in.MaxAttempts, createdBy,
		).Scan(dest...)
	})
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("create assessment: %w", err))
	}
	return a, nil
}

func (r *assessmentRepository) FindByID(ctx context.Context, id string) (*model.Assessment, error) {
	a, err := scanAssessment(func(dest ...any) error {
		return r.pool.QueryRow(ctx,
			`SELECT `+assessmentColumns+` FROM assessments WHERE id = $1::uuid`, id,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find assessment by id: %w", err)
	}
	return a, nil
}

func (r *assessmentRepository) List(ctx context.Context, f AssessmentFilter) ([]model.Assessment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+assessmentColumns+`,
			(SELECT COUNT(*) FROM assessment_sections s WHERE s.assessment_id = assessments.id) AS total_sections,
			(SELECT COUNT(*) FROM questions q JOIN assessment_sections s ON s.id = q.section_id WHERE s.assessment_id = assessments.id) AS total_question
		FROM assessments
		WHERE ($1::assessment_status IS NULL OR status = $1)
		  AND ($2::uuid IS NULL OR course_id = $2)
		  AND ($3::uuid IS NULL OR lineage_id = $3)
		ORDER BY lineage_id, version DESC`,
		f.Status, f.CourseID, f.LineageID,
	)
	if err != nil {
		return nil, fmt.Errorf("list assessments: %w", err)
	}
	defer rows.Close()

	out := []model.Assessment{}
	for rows.Next() {
		var totalSections, totalQuestion int
		a, err := scanAssessment(func(dest ...any) error {
			return rows.Scan(append(dest, &totalSections, &totalQuestion)...)
		})
		if err != nil {
			return nil, err
		}
		a.TotalSections = totalSections
		a.TotalQuestion = totalQuestion
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (r *assessmentRepository) Update(ctx context.Context, id string, in AssessmentUpdate) (*model.Assessment, error) {
	a, err := scanAssessment(func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			UPDATE assessments SET
				course_id          = COALESCE($2::uuid, course_id),
				title              = COALESCE($3, title),
				description        = COALESCE($4, description),
				instructions       = COALESCE($5, instructions),
				time_limit_minutes = COALESCE($6::int, time_limit_minutes),
				passing_score      = COALESCE($7::numeric, passing_score),
				max_attempts       = COALESCE($8::int, max_attempts),
				updated_at         = now()
			WHERE id = $1::uuid
			RETURNING `+assessmentColumns,
			id, in.CourseID, in.Title, in.Description, in.Instructions,
			in.TimeLimitMinutes, in.PassingScore, in.MaxAttempts,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("update assessment: %w", err))
	}
	return a, nil
}

func (r *assessmentRepository) Delete(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM assessments WHERE id = $1::uuid`, id)
	if err != nil {
		// FK dari attempts menahan penghapusan ujian yang sudah dikerjakan.
		return mapPgErr(fmt.Errorf("delete assessment: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *assessmentRepository) Publish(ctx context.Context, id string) (*model.Assessment, error) {
	a, err := scanAssessment(func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			UPDATE assessments SET status = 'published', published_at = now(), updated_at = now()
			WHERE id = $1::uuid AND status = 'draft'
			RETURNING `+assessmentColumns, id,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("publish assessment: %w", err))
	}
	return a, nil
}

func (r *assessmentRepository) CreateNewVersion(ctx context.Context, id string) (*model.Assessment, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) // no-op kalau sudah commit

	a, err := scanAssessment(func(dest ...any) error {
		return tx.QueryRow(ctx, `
			INSERT INTO assessments (lineage_id, version, course_id, title, description,
				instructions, time_limit_minutes, passing_score, max_attempts, created_by)
			SELECT lineage_id,
			       (SELECT max(version) + 1 FROM assessments a2 WHERE a2.lineage_id = a.lineage_id),
			       course_id, title, description, instructions,
			       time_limit_minutes, passing_score, max_attempts, created_by
			FROM assessments a
			WHERE a.id = $1::uuid
			RETURNING `+assessmentColumns, id,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("create assessment version: %w", err))
	}

	// Salin pohon section -> question -> choice. Pemetaan id lama->baru
	// memakai position yang unik per assessment/per section.
	if _, err := tx.Exec(ctx, `
		WITH old_sections AS (
			SELECT id, position FROM assessment_sections WHERE assessment_id = $1::uuid
		), new_sections AS (
			INSERT INTO assessment_sections (assessment_id, title, description, position, time_limit_minutes)
			SELECT $2::uuid, title, description, position, time_limit_minutes
			FROM assessment_sections WHERE assessment_id = $1::uuid
			RETURNING id, position
		), sec_map AS (
			SELECT o.id AS old_id, n.id AS new_id
			FROM old_sections o JOIN new_sections n ON n.position = o.position
		), new_questions AS (
			INSERT INTO questions (section_id, type, text, points, model_answer, explanation_answer, position)
			SELECT m.new_id, q.type, q.text, q.points, q.model_answer, q.explanation_answer, q.position
			FROM questions q JOIN sec_map m ON m.old_id = q.section_id
			RETURNING id, section_id, position
		), q_map AS (
			SELECT q.id AS old_id, n.id AS new_id
			FROM questions q
			JOIN sec_map m ON m.old_id = q.section_id
			JOIN new_questions n ON n.section_id = m.new_id AND n.position = q.position
		)
		INSERT INTO question_choices (question_id, content, is_correct, position)
		SELECT qm.new_id, c.content, c.is_correct, c.position
		FROM question_choices c JOIN q_map qm ON qm.old_id = c.question_id`,
		id, a.ID,
	); err != nil {
		return nil, mapPgErr(fmt.Errorf("copy assessment tree: %w", err))
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return a, nil
}

func (r *assessmentRepository) QuestionStats(ctx context.Context, id string) ([]model.QuestionStat, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT q.id::text, q.type::text,
		       (SELECT count(*) FROM question_choices qc WHERE qc.question_id = q.id),
		       (SELECT count(*) FROM question_choices qc WHERE qc.question_id = q.id AND qc.is_correct)
		FROM questions q
		JOIN assessment_sections s ON s.id = q.section_id
		WHERE s.assessment_id = $1::uuid
		ORDER BY s.position, q.position`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("assessment question stats: %w", err)
	}
	defer rows.Close()

	out := []model.QuestionStat{}
	for rows.Next() {
		var st model.QuestionStat
		if err := rows.Scan(&st.QuestionID, &st.Type, &st.NChoices, &st.NCorrect); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}
