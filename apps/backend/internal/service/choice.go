package service

import (
	"context"
	"fmt"

	"assessment/backend/internal/model"
	"assessment/backend/internal/repository"
)

// ChoiceService berisi logika bisnis question_choices. Pilihan hanya
// berlaku untuk soal single_choice/multiple_choice (aturan 8).
type ChoiceService struct {
	repo        repository.ChoiceRepository
	assessments repository.AssessmentRepository
}

func NewChoiceService(repo repository.ChoiceRepository, assessments repository.AssessmentRepository) *ChoiceService {
	return &ChoiceService{repo: repo, assessments: assessments}
}

// assertDraft memastikan soal induk berada di assessment yang masih draft.
func (s *ChoiceService) assertDraft(ctx context.Context, questionID string) error {
	assessmentID, err := s.repo.FindAssessmentID(ctx, questionID)
	if err != nil {
		return mapRepoErr(err, "get assessment")
	}
	a, err := s.assessments.FindByID(ctx, assessmentID)
	if err != nil {
		return mapRepoErr(err, "get assessment")
	}
	if a.Status != model.AssessmentStatusDraft {
		return fmt.Errorf("%w: assessment sudah %s, buat versi baru untuk mengedit", ErrInvalidState, a.Status)
	}
	return nil
}

func (s *ChoiceService) Create(ctx context.Context, questionID string, content string, isCorrect bool, position *int) (*model.QuestionChoice, error) {
	// questionRepo dipakai untuk cek tipe soal.
	qType, err := s.questionType(ctx, questionID)
	if err != nil {
		return nil, err
	}
	if !model.IsChoiceType(qType) {
		return nil, fmt.Errorf("%w: soal %s tidak menerima pilihan", ErrValidation, qType)
	}
	if err := s.assertDraft(ctx, questionID); err != nil {
		return nil, err
	}
	c, err := s.repo.Create(ctx, questionID, content, isCorrect, position)
	if err != nil {
		return nil, mapRepoErr(err, "create choice")
	}
	return c, nil
}

func (s *ChoiceService) Get(ctx context.Context, id string) (*model.QuestionChoice, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get choice")
	}
	return c, nil
}

func (s *ChoiceService) ListByQuestion(ctx context.Context, questionID string) ([]model.QuestionChoice, error) {
	return s.repo.ListByQuestion(ctx, questionID)
}

func (s *ChoiceService) Update(ctx context.Context, id string, in repository.ChoiceUpdate) (*model.QuestionChoice, error) {
	qType, err := s.repo.FindQuestionType(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get question")
	}
	if !model.IsChoiceType(qType) {
		return nil, fmt.Errorf("%w: soal %s tidak menerima pilihan", ErrValidation, qType)
	}
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get choice")
	}
	if err := s.assertDraft(ctx, c.QuestionID); err != nil {
		return nil, err
	}
	c, err = s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, mapRepoErr(err, "update choice")
	}
	return c, nil
}

func (s *ChoiceService) Delete(ctx context.Context, id string) error {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapRepoErr(err, "get choice")
	}
	if err := s.assertDraft(ctx, c.QuestionID); err != nil {
		return err
	}
	return mapRepoErr(s.repo.Delete(ctx, id), "delete choice")
}

// questionType membaca tipe soal untuk validasi aturan 8.
func (s *ChoiceService) questionType(ctx context.Context, questionID string) (string, error) {
	qType, err := s.repo.FindQuestionTypeByQuestion(ctx, questionID)
	if err != nil {
		return "", mapRepoErr(err, "get question")
	}
	return qType, nil
}
