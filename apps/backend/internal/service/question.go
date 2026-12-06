package service

import (
	"context"
	"fmt"
	"slices"

	"assessment/backend/internal/model"
	"assessment/backend/internal/repository"
)

// QuestionService berisi logika bisnis questions.
type QuestionService struct {
	repo         repository.QuestionRepository
	sections     repository.SectionRepository
	assessments  repository.AssessmentRepository
}

func NewQuestionService(repo repository.QuestionRepository, sections repository.SectionRepository, assessments repository.AssessmentRepository) *QuestionService {
	return &QuestionService{repo: repo, sections: sections, assessments: assessments}
}

// assertDraft memastikan section induk berada di assessment yang masih draft.
func (s *QuestionService) assertDraft(ctx context.Context, sectionID string) error {
	sec, err := s.sections.FindByID(ctx, sectionID)
	if err != nil {
		return mapRepoErr(err, "get section")
	}
	a, err := s.assessments.FindByID(ctx, sec.AssessmentID)
	if err != nil {
		return mapRepoErr(err, "get assessment")
	}
	if a.Status != model.AssessmentStatusDraft {
		return fmt.Errorf("%w: assessment sudah %s, buat versi baru untuk mengedit", ErrInvalidState, a.Status)
	}
	return nil
}

func (s *QuestionService) Create(ctx context.Context, sectionID string, qType, text string, points float64, modelAnswer, explanationAnswer *string, position *int) (*model.Question, error) {
	if !slices.Contains(model.QuestionTypes, qType) {
		return nil, fmt.Errorf("%w: tipe soal tidak dikenal: %s", ErrValidation, qType)
	}
	if points <= 0 {
		return nil, fmt.Errorf("%w: points harus > 0", ErrValidation)
	}
	if modelAnswer != nil && model.IsChoiceType(qType) {
		return nil, fmt.Errorf("%w: model_answer tidak berlaku untuk %s", ErrValidation, qType)
	}
	if err := s.assertDraft(ctx, sectionID); err != nil {
		return nil, err
	}
	q, err := s.repo.Create(ctx, sectionID, qType, text, points, modelAnswer, explanationAnswer, position)
	if err != nil {
		return nil, mapRepoErr(err, "create question")
	}
	return q, nil
}

func (s *QuestionService) Get(ctx context.Context, id string) (*model.Question, error) {
	q, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get question")
	}
	return q, nil
}

func (s *QuestionService) ListBySection(ctx context.Context, sectionID string) ([]model.Question, error) {
	return s.repo.ListBySection(ctx, sectionID)
}

func (s *QuestionService) Update(ctx context.Context, id string, in repository.QuestionUpdate) (*model.Question, error) {
	q, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get question")
	}
	// Tipe final setelah update menentukan validasi model_answer.
	finalType := q.Type
	if in.Type != nil {
		if !slices.Contains(model.QuestionTypes, *in.Type) {
			return nil, fmt.Errorf("%w: tipe soal tidak dikenal: %s", ErrValidation, *in.Type)
		}
		finalType = *in.Type
	}
	finalModelAnswer := q.ModelAnswer
	if in.ModelAnswer != nil {
		finalModelAnswer = in.ModelAnswer
	}
	if finalModelAnswer != nil && model.IsChoiceType(finalType) {
		return nil, fmt.Errorf("%w: model_answer tidak berlaku untuk %s", ErrValidation, finalType)
	}
	if err := s.assertDraft(ctx, q.SectionID); err != nil {
		return nil, err
	}
	q, err = s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, mapRepoErr(err, "update question")
	}
	return q, nil
}

func (s *QuestionService) Delete(ctx context.Context, id string) error {
	q, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapRepoErr(err, "get question")
	}
	if err := s.assertDraft(ctx, q.SectionID); err != nil {
		return err
	}
	return mapRepoErr(s.repo.Delete(ctx, id), "delete question")
}
