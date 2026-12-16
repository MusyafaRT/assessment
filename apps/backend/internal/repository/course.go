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
	List(ctx context.Context, userID *string) ([]model.Course, error)
	Update(ctx context.Context, id string, title *string, description *string) (*model.Course, error)
	Delete(ctx context.Context, id string) error
	AddUser(ctx context.Context, courseID, userID string) (*model.CourseUser, error)
	ListUsers(ctx context.Context, courseID string) ([]model.CourseUser, error)
	GetUser(ctx context.Context, courseID, userID string) (*model.CourseUser, error)
	RemoveUser(ctx context.Context, courseID, userID string) error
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

func (r *courseRepository) List(ctx context.Context, userID *string) ([]model.Course, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+courseColumns+` FROM courses
		WHERE ($1::uuid IS NULL OR EXISTS (
			SELECT 1 FROM course_users cu
			WHERE cu.course_id = courses.id AND cu.user_id = $1::uuid
		))
		ORDER BY created_at DESC`,
		userID,
	)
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

func (r *courseRepository) AddUser(ctx context.Context, courseID, userID string) (*model.CourseUser, error) {
	cu := &model.CourseUser{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO course_users (course_id, user_id)
		VALUES ($1::uuid, $2::uuid)
		RETURNING course_id::text, user_id::text, created_at`,
		courseID, userID,
	).Scan(&cu.CourseID, &cu.UserID, &cu.CreatedAt)
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("add course user: %w", err))
	}
	return cu, nil
}

func (r *courseRepository) ListUsers(ctx context.Context, courseID string) ([]model.CourseUser, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT course_id::text, user_id::text, created_at
		FROM course_users
		WHERE course_id = $1::uuid
		ORDER BY created_at DESC`,
		courseID,
	)
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("list course users: %w", err))
	}
	defer rows.Close()

	out := []model.CourseUser{}
	for rows.Next() {
		var cu model.CourseUser
		if err := rows.Scan(&cu.CourseID, &cu.UserID, &cu.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, cu)
	}
	return out, rows.Err()
}

func (r *courseRepository) GetUser(ctx context.Context, courseID, userID string) (*model.CourseUser, error) {
	cu := &model.CourseUser{}
	err := r.pool.QueryRow(ctx, `
		SELECT course_id::text, user_id::text, created_at
		FROM course_users
		WHERE course_id = $1::uuid AND user_id = $2::uuid`,
		courseID, userID,
	).Scan(&cu.CourseID, &cu.UserID, &cu.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("get course user: %w", err))
	}
	return cu, nil
}

func (r *courseRepository) RemoveUser(ctx context.Context, courseID, userID string) error {
	ct, err := r.pool.Exec(ctx, `
		DELETE FROM course_users
		WHERE course_id = $1::uuid AND user_id = $2::uuid`,
		courseID, userID,
	)
	if err != nil {
		return mapPgErr(fmt.Errorf("remove course user: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
