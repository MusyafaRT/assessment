package repository

import (
	"context"
	"errors"
	"fmt"

	"assessment/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CourseRepository mendefinisikan akses data untuk courses.
type CourseRepository interface {
	Create(ctx context.Context, title string, description *string, createdBy string) (*model.Course, error)
	FindByID(ctx context.Context, id string) (*model.Course, error)
	List(ctx context.Context) ([]model.Course, error)
	Update(ctx context.Context, id string, title *string, description *string) (*model.Course, error)
	Delete(ctx context.Context, id string) error
}

type courseRepository struct {
	pool *pgxpool.Pool
}

func NewCourseRepository(pool *pgxpool.Pool) CourseRepository {
	return &courseRepository{pool: pool}
}

const courseColumns = `id::text, title, description, created_by::text, created_at, updated_at`

func (r *courseRepository) Create(ctx context.Context, title string, description *string, createdBy string) (*model.Course, error) {
	c := &model.Course{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO courses (title, description, created_by)
		VALUES ($1, $2, $3)
		RETURNING `+courseColumns,
		title, description, createdBy,
	).Scan(&c.ID, &c.Title, &c.Description, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("create course: %w", err))
	}
	return c, nil
}

func (r *courseRepository) FindByID(ctx context.Context, id string) (*model.Course, error) {
	c := &model.Course{}
	err := r.pool.QueryRow(ctx, `
		SELECT `+courseColumns+` FROM courses WHERE id = $1::uuid`,
		id,
	).Scan(&c.ID, &c.Title, &c.Description, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find course by id: %w", err)
	}
	return c, nil
}

func (r *courseRepository) List(ctx context.Context) ([]model.Course, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+courseColumns+` FROM courses ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list courses: %w", err)
	}
	defer rows.Close()

	out := []model.Course{}
	for rows.Next() {
		var c model.Course
		if err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *courseRepository) Update(ctx context.Context, id string, title *string, description *string) (*model.Course, error) {
	c := &model.Course{}
	err := r.pool.QueryRow(ctx, `
		UPDATE courses SET
			title       = COALESCE($2, title),
			description = COALESCE($3, description),
			updated_at  = now()
		WHERE id = $1::uuid
		RETURNING `+courseColumns,
		id, title, description,
	).Scan(&c.ID, &c.Title, &c.Description, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("update course: %w", err))
	}
	return c, nil
}

func (r *courseRepository) Delete(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM courses WHERE id = $1::uuid`, id)
	if err != nil {
		return mapPgErr(fmt.Errorf("delete course: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
