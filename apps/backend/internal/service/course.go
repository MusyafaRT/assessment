package service

import (
	"context"
	"errors"
	"fmt"

	"assessment/backend/internal/model"
	"assessment/backend/internal/repository"
)

// CourseService berisi logika bisnis courses.
type CourseService struct {
	repo repository.CourseRepository
}

func NewCourseService(repo repository.CourseRepository) *CourseService {
	return &CourseService{repo: repo}
}

func (s *CourseService) Create(ctx context.Context, title string, description *string, createdBy string) (*model.Course, error) {
	c, err := s.repo.Create(ctx, title, description, createdBy)
	if err != nil {
		return nil, mapRepoErr(err, "create course")
	}
	return c, nil
}

func (s *CourseService) Get(ctx context.Context, id string) (*model.Course, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get course")
	}
	return c, nil
}

func (s *CourseService) List(ctx context.Context, userID *string) ([]model.Course, error) {
	return s.repo.List(ctx, userID)
}

func (s *CourseService) Update(ctx context.Context, id string, title, description *string) (*model.Course, error) {
	c, err := s.repo.Update(ctx, id, title, description)
	if err != nil {
		return nil, mapRepoErr(err, "update course")
	}
	return c, nil
}

func (s *CourseService) Delete(ctx context.Context, id string) error {
	return mapRepoErr(s.repo.Delete(ctx, id), "delete course")
}

func (s *CourseService) AddUser(ctx context.Context, courseID, userID string) (*model.CourseUser, error) {
	cu, err := s.repo.AddUser(ctx, courseID, userID)
	if err != nil {
		return nil, mapRepoErr(err, "add course user")
	}
	return cu, nil
}

func (s *CourseService) ListUsers(ctx context.Context, courseID string) ([]model.CourseUser, error) {
	users, err := s.repo.ListUsers(ctx, courseID)
	if err != nil {
		return nil, mapRepoErr(err, "list course users")
	}
	return users, nil
}

func (s *CourseService) GetUser(ctx context.Context, courseID, userID string) (*model.CourseUser, error) {
	cu, err := s.repo.GetUser(ctx, courseID, userID)
	if err != nil {
		return nil, mapRepoErr(err, "get course user")
	}
	return cu, nil
}

func (s *CourseService) RemoveUser(ctx context.Context, courseID, userID string) error {
	return mapRepoErr(s.repo.RemoveUser(ctx, courseID, userID), "remove course user")
}

// mapRepoErr menerjemahkan error repository ke error semantik service.
func mapRepoErr(err error, wrap string) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repository.ErrConflict):
		return fmt.Errorf("%w: %s", ErrConflict, wrap)
	case errors.Is(err, repository.ErrInvalid):
		return fmt.Errorf("%w: %s", ErrValidation, wrap)
	}
	return fmt.Errorf("%s: %w", wrap, err)
}
