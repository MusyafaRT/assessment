package repository

import (
	"context"
	"errors"
	"fmt"

	"assessment/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ChoiceRepository mendefinisikan akses data untuk question_choices.
// Respons untuk PESERTA tidak boleh memakai hasil repo ini (ada is_correct);
// untuk itu pakai view di AttemptRepository.
type ChoiceRepository interface {
	Create(ctx context.Context, questionID string, content string, isCorrect bool, position *int) (*model.QuestionChoice, error)
	FindByID(ctx context.Context, id string) (*model.QuestionChoice, error)
	ListByQuestion(ctx context.Context, questionID string) ([]model.QuestionChoice, error)
	// FindAssessmentID menelusuri question -> section -> assessment.
	FindAssessmentID(ctx context.Context, questionID string) (string, error)
	// FindQuestionType mengembalikan tipe soal pemilik choice.
	FindQuestionType(ctx context.Context, choiceID string) (string, error)
	// FindQuestionTypeByQuestion mengembalikan tipe soal berdasarkan id soal.
	FindQuestionTypeByQuestion(ctx context.Context, questionID string) (string, error)
	Update(ctx context.Context, id string, in ChoiceUpdate) (*model.QuestionChoice, error)
	Delete(ctx context.Context, id string) error
}

// ChoiceUpdate adalah field yang boleh diubah; nil = biarkan.
type ChoiceUpdate struct {
	Content  *string
	IsCorrect *bool
	Position *int
}

type choiceRepository struct {
	pool *pgxpool.Pool
}

func NewChoiceRepository(pool *pgxpool.Pool) ChoiceRepository {
	return &choiceRepository{pool: pool}
}

const choiceColumns = `id::text, question_id::text, content, is_correct, position, created_at`

func scanChoice(scan func(dest ...any) error) (*model.QuestionChoice, error) {
	c := &model.QuestionChoice{}
	err := scan(&c.ID, &c.QuestionID, &c.Content, &c.IsCorrect, &c.Position, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *choiceRepository) Create(ctx context.Context, questionID string, content string, isCorrect bool, position *int) (*model.QuestionChoice, error) {
	c, err := scanChoice(func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			INSERT INTO question_choices (question_id, content, is_correct, position)
			VALUES ($1::uuid, $2, $3,
			        COALESCE($4, (SELECT COALESCE(MAX(position), 0) + 1
			                      FROM question_choices WHERE question_id = $1::uuid)))
			RETURNING `+choiceColumns,
			questionID, content, isCorrect, position,
		).Scan(dest...)
	})
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("create choice: %w", err))
	}
	return c, nil
}

func (r *choiceRepository) FindByID(ctx context.Context, id string) (*model.QuestionChoice, error) {
	c, err := scanChoice(func(dest ...any) error {
		return r.pool.QueryRow(ctx,
			`SELECT `+choiceColumns+` FROM question_choices WHERE id = $1::uuid`, id,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find choice by id: %w", err)
	}
	return c, nil
}

func (r *choiceRepository) ListByQuestion(ctx context.Context, questionID string) ([]model.QuestionChoice, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+choiceColumns+` FROM question_choices
		WHERE question_id = $1::uuid ORDER BY position`,
		questionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list choices: %w", err)
	}
	defer rows.Close()

	out := []model.QuestionChoice{}
	for rows.Next() {
		c, err := scanChoice(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *choiceRepository) FindAssessmentID(ctx context.Context, questionID string) (string, error) {
	var assessmentID string
	err := r.pool.QueryRow(ctx, `
		SELECT s.assessment_id::text
		FROM questions q
		JOIN assessment_sections s ON s.id = q.section_id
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

func (r *choiceRepository) FindQuestionType(ctx context.Context, choiceID string) (string, error) {
	var qType string
	err := r.pool.QueryRow(ctx, `
		SELECT q.type::text
		FROM question_choices qc JOIN questions q ON q.id = qc.question_id
		WHERE qc.id = $1::uuid`,
		choiceID,
	).Scan(&qType)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find question type of choice: %w", err)
	}
	return qType, nil
}

func (r *choiceRepository) FindQuestionTypeByQuestion(ctx context.Context, questionID string) (string, error) {
	var qType string
	err := r.pool.QueryRow(ctx, `
		SELECT type::text FROM questions WHERE id = $1::uuid`,
		questionID,
	).Scan(&qType)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find question type: %w", err)
	}
	return qType, nil
}

func (r *choiceRepository) Update(ctx context.Context, id string, in ChoiceUpdate) (*model.QuestionChoice, error) {
	c, err := scanChoice(func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			UPDATE question_choices SET
				content    = COALESCE($2, content),
				is_correct = COALESCE($3, is_correct),
				position   = COALESCE($4, position)
			WHERE id = $1::uuid
			RETURNING `+choiceColumns,
			id, in.Content, in.IsCorrect, in.Position,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("update choice: %w", err))
	}
	return c, nil
}

func (r *choiceRepository) Delete(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM question_choices WHERE id = $1::uuid`, id)
	if err != nil {
		return mapPgErr(fmt.Errorf("delete choice: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
