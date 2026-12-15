package repository

import (
	"context"
	"errors"
	"fmt"

	"assessment/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SectionRepository mendefinisikan akses data untuk assessment_sections.
type SectionRepository interface {
	Create(ctx context.Context, assessmentID string, title string, description *string, position *int, timeLimitMinutes *int, weight *float64, targetQuestions *int, pointsPerQuestion *float64, topic *string) (*model.Section, error)
	FindByID(ctx context.Context, id string) (*model.Section, error)
	ListByAssessment(ctx context.Context, assessmentID string) ([]model.Section, error)
	Update(ctx context.Context, id string, in SectionUpdate) (*model.Section, error)
	Delete(ctx context.Context, id string) error
}

// SectionUpdate adalah field yang boleh diubah; nil = biarkan.
type SectionUpdate struct {
	Title             *string
	Description       *string
	Position          *int
	TimeLimitMinutes  *int
	Weight            *float64
	TargetQuestions   *int
	PointsPerQuestion *float64
	Topic             *string
}

type sectionRepository struct {
	pool *pgxpool.Pool
}

func NewSectionRepository(pool *pgxpool.Pool) SectionRepository {
	return &sectionRepository{pool: pool}
}

const sectionColumns = `id::text, assessment_id::text, title, description, position, time_limit_minutes, weight, target_questions, points_per_question, topic, created_at, updated_at`

func scanSection(scan func(dest ...any) error) (*model.Section, error) {
	s := &model.Section{}
	err := scan(&s.ID, &s.AssessmentID, &s.Title, &s.Description, &s.Position,
		&s.TimeLimitMinutes, &s.Weight, &s.TargetQuestions, &s.PointsPerQuestion, &s.Topic,
		&s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *sectionRepository) Create(ctx context.Context, assessmentID string, title string, description *string, position *int, timeLimitMinutes *int, weight *float64, targetQuestions *int, pointsPerQuestion *float64, topic *string) (*model.Section, error) {
	s, err := scanSection(func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			INSERT INTO assessment_sections (assessment_id, title, description, position, time_limit_minutes, weight, target_questions, points_per_question, topic)
			VALUES ($1::uuid, $2, $3,
			        COALESCE($4, (SELECT COALESCE(MAX(position), 0) + 1
			                      FROM assessment_sections WHERE assessment_id = $1::uuid)),
			        $5, COALESCE($6, 0), $7, $8, $9)
			RETURNING `+sectionColumns,
			assessmentID, title, description, position, timeLimitMinutes, weight, targetQuestions, pointsPerQuestion, topic,
		).Scan(dest...)
	})
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("create section: %w", err))
	}
	return s, nil
}

func (r *sectionRepository) FindByID(ctx context.Context, id string) (*model.Section, error) {
	s, err := scanSection(func(dest ...any) error {
		return r.pool.QueryRow(ctx,
			`SELECT `+sectionColumns+` FROM assessment_sections WHERE id = $1::uuid`, id,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find section by id: %w", err)
	}
	return s, nil
}

func (r *sectionRepository) ListByAssessment(ctx context.Context, assessmentID string) ([]model.Section, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+sectionColumns+` FROM assessment_sections
		WHERE assessment_id = $1::uuid ORDER BY position`,
		assessmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sections: %w", err)
	}
	defer rows.Close()

	out := []model.Section{}
	for rows.Next() {
		s, err := scanSection(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

func (r *sectionRepository) Update(ctx context.Context, id string, in SectionUpdate) (*model.Section, error) {
	s, err := scanSection(func(dest ...any) error {
		return r.pool.QueryRow(ctx, `
			UPDATE assessment_sections SET
				title               = COALESCE($2, title),
				description         = COALESCE($3, description),
				position            = COALESCE($4, position),
				time_limit_minutes  = COALESCE($5::int, time_limit_minutes),
				weight              = COALESCE($6::double precision, weight),
				target_questions    = COALESCE($7::int, target_questions),
				points_per_question = COALESCE($8::double precision, points_per_question),
				topic               = COALESCE($9, topic),
				updated_at          = now()
			WHERE id = $1::uuid
			RETURNING `+sectionColumns,
			id, in.Title, in.Description, in.Position, in.TimeLimitMinutes,
			in.Weight, in.TargetQuestions, in.PointsPerQuestion, in.Topic,
		).Scan(dest...)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("update section: %w", err))
	}
	return s, nil
}

func (r *sectionRepository) Delete(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM assessment_sections WHERE id = $1::uuid`, id)
	if err != nil {
		return mapPgErr(fmt.Errorf("delete section: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
