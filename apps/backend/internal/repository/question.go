package repository

import (
	"context"
	"errors"
	"fmt"

	"assessment/backend/internal/crypto"
	"assessment/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// QuestionRepository mendefinisikan akses data untuk questions.
type QuestionRepository interface {
	Create(ctx context.Context, sectionID string, qType, text string, points float64, modelAnswer, explanationAnswer *string, position *int) (*model.Question, error)
	FindByID(ctx context.Context, id string) (*model.Question, error)
	ListBySection(ctx context.Context, sectionID string) ([]model.Question, error)
	// FindAssessmentID menelusuri question -> section -> assessment.
	FindAssessmentID(ctx context.Context, questionID string) (string, error)
	Update(ctx context.Context, id string, in QuestionUpdate) (*model.Question, error)
	Delete(ctx context.Context, id string) error
}

// QuestionUpdate adalah field yang boleh diubah; nil = biarkan.
type QuestionUpdate struct {
	Type              *string
	Text              *string
	Points            *float64
	ModelAnswer       *string
	ExplanationAnswer *string
	Position          *int
}

type questionRepository struct {
	pool   *pgxpool.Pool
	cipher *crypto.Cipher
}

// NewQuestionRepository: cipher dipakai untuk mengenkripsi model_answer
// sebelum disimpan dan mendekripsinya saat dibaca.
func NewQuestionRepository(pool *pgxpool.Pool, cipher *crypto.Cipher) QuestionRepository {
	return &questionRepository{pool: pool, cipher: cipher}
}

const questionColumns = `id::text, section_id::text, type::text, text, points, model_answer, explanation_answer, position, created_at, updated_at`

func scanQuestion(cipher *crypto.Cipher, scan func(dest ...any) error) (*model.Question, error) {
	q := &model.Question{}
	var modelAnswer []byte
	var explanationAnswer []byte
	err := scan(&q.ID, &q.SectionID, &q.Type, &q.Text, &q.Points, &modelAnswer, &explanationAnswer,
		&q.Position, &q.CreatedAt, &q.UpdatedAt)
	if err != nil {
		return nil, err
	}
	// Gagal decrypt = data korup / kunci salah; jangan ditelan diam-diam.
	q.ModelAnswer, err = decryptStr(cipher, modelAnswer)
	if err != nil {
		return nil, fmt.Errorf("decrypt model_answer: %w", err)
	}
	q.ExplanationAnswer, err = decryptStr(cipher, explanationAnswer)
	if err != nil {
		return nil, fmt.Errorf("decrypt explanation_answer: %w", err)
	}
	return q, nil
}

func (r *questionRepository) Create(ctx context.Context, sectionID string, qType, text string, points float64, modelAnswer, explanationAnswer *string, position *int) (*model.Question, error) {
	encAnswer, err := encryptStr(r.cipher, modelAnswer)
	if err != nil {
		return nil, fmt.Errorf("encrypt model_answer: %w", err)
	}
	encExplanation, err := encryptStr(r.cipher, explanationAnswer)
	if err != nil {
		return nil, fmt.Errorf("encrypt explanation_answer: %w", err)
	}
	q, err := scanQuestion(r.cipher, func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			INSERT INTO questions (section_id, type, text, points, model_answer, explanation_answer, position)
			VALUES ($1::uuid, $2::question_type, $3, $4, $5, $6,
			        COALESCE($7, (SELECT COALESCE(MAX(position), 0) + 1
			                      FROM questions WHERE section_id = $1::uuid)))
			RETURNING `+questionColumns,
			sectionID, qType, text, points, encAnswer, encExplanation, position,
		).Scan(dest...)
	})
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("create question: %w", err))
	}
	return q, nil
}

func (r *questionRepository) FindByID(ctx context.Context, id string) (*model.Question, error) {
	q, err := scanQuestion(r.cipher, func(dest ...any) error {
		return r.pool.QueryRow(ctx,
			`SELECT `+questionColumns+` FROM questions WHERE id = $1::uuid`, id,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find question by id: %w", err)
	}
	return q, nil
}

func (r *questionRepository) ListBySection(ctx context.Context, sectionID string) ([]model.Question, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+questionColumns+` FROM questions
		WHERE section_id = $1::uuid ORDER BY position`,
		sectionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list questions: %w", err)
	}
	defer rows.Close()

	out := []model.Question{}
	for rows.Next() {
		q, err := scanQuestion(r.cipher, rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *q)
	}
	return out, rows.Err()
}

func (r *questionRepository) FindAssessmentID(ctx context.Context, questionID string) (string, error) {
	var assessmentID string
	err := r.pool.QueryRow(ctx, `
		SELECT s.assessment_id::text
		FROM questions q JOIN assessment_sections s ON s.id = q.section_id
		WHERE q.id = $1::uuid`,
		questionID,
	).Scan(&assessmentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find assessment of question: %w", err)
	}
	return assessmentID, nil
}

func (r *questionRepository) Update(ctx context.Context, id string, in QuestionUpdate) (*model.Question, error) {
	encAnswer, err := encryptStr(r.cipher, in.ModelAnswer)
	if err != nil {
		return nil, fmt.Errorf("encrypt model_answer: %w", err)
	}
	encExplanation, err := encryptStr(r.cipher, in.ExplanationAnswer)
	if err != nil {
		return nil, fmt.Errorf("encrypt explanation_answer: %w", err)
	}
	q, err := scanQuestion(r.cipher, func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			UPDATE questions SET
				type               = COALESCE($2::question_type, type),
				text               = COALESCE($3, text),
				points             = COALESCE($4::numeric, points),
				model_answer       = COALESCE($5, model_answer),
				explanation_answer = COALESCE($6, explanation_answer),
				position           = COALESCE($7, position),
				updated_at         = now()
			WHERE id = $1::uuid
			RETURNING `+questionColumns,
			id, in.Type, in.Text, in.Points, encAnswer, encExplanation, in.Position,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("update question: %w", err))
	}
	return q, nil
}

func (r *questionRepository) Delete(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM questions WHERE id = $1::uuid`, id)
	if err != nil {
		return mapPgErr(fmt.Errorf("delete question: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
