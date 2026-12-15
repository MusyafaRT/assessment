package service

import (
	"context"
	"fmt"

	"assessment/backend/internal/model"
	"assessment/backend/internal/repository"
)

// SectionService berisi logika bisnis assessment_sections.
// Semua perubahan hanya boleh terjadi pada assessment berstatus draft.
type SectionService struct {
	repo     repository.SectionRepository
	assessments repository.AssessmentRepository
}

func NewSectionService(repo repository.SectionRepository, assessments repository.AssessmentRepository) *SectionService {
	return &SectionService{repo: repo, assessments: assessments}
}

// assertDraft memastikan assessment induk masih draft (aturan 2).
func (s *SectionService) assertDraft(ctx context.Context, assessmentID string) error {
	a, err := s.assessments.FindByID(ctx, assessmentID)
	if err != nil {
		return mapRepoErr(err, "get assessment")
	}
	if a.Status != model.AssessmentStatusDraft {
		return fmt.Errorf("%w: assessment sudah %s, buat versi baru untuk mengedit", ErrInvalidState, a.Status)
	}
	return nil
}

func (s *SectionService) Create(ctx context.Context, assessmentID string, title string, description *string, position *int, timeLimitMinutes *int, weight *float64, targetQuestions *int, pointsPerQuestion *float64, topic *string) (*model.Section, error) {
	if err := s.assertDraft(ctx, assessmentID); err != nil {
		return nil, err
	}
	sec, err := s.repo.Create(ctx, assessmentID, title, description, position, timeLimitMinutes, weight, targetQuestions, pointsPerQuestion, topic)
	if err != nil {
		return nil, mapRepoErr(err, "create section")
	}
	return sec, nil
}

func (s *SectionService) Get(ctx context.Context, id string) (*model.Section, error) {
	sec, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get section")
	}
	return sec, nil
}

func (s *SectionService) ListByAssessment(ctx context.Context, assessmentID string) ([]model.Section, error) {
	return s.repo.ListByAssessment(ctx, assessmentID)
}

func (s *SectionService) Update(ctx context.Context, id string, in repository.SectionUpdate) (*model.Section, error) {
	sec, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get section")
	}
	if err := s.assertDraft(ctx, sec.AssessmentID); err != nil {
		return nil, err
	}
	sec, err = s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, mapRepoErr(err, "update section")
	}
	return sec, nil
}

func (s *SectionService) Delete(ctx context.Context, id string) error {
	sec, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapRepoErr(err, "get section")
	}
	if err := s.assertDraft(ctx, sec.AssessmentID); err != nil {
		return err
	}
	return mapRepoErr(s.repo.Delete(ctx, id), "delete section")
}
