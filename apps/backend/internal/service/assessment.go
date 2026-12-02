package service

import (
	"context"
	"fmt"

	"assessment/backend/internal/model"
	"assessment/backend/internal/repository"
)

// AssessmentService berisi logika bisnis assessments, termasuk versioning:
// versi published tidak boleh diubah; mengubah = membuat versi draft baru.
type AssessmentService struct {
	repo repository.AssessmentRepository
}

func NewAssessmentService(repo repository.AssessmentRepository) *AssessmentService {
	return &AssessmentService{repo: repo}
}

func (s *AssessmentService) Create(ctx context.Context, in repository.AssessmentInput, createdBy string) (*model.Assessment, error) {
	if err := validatePassingScore(in.PassingScore); err != nil {
		return nil, err
	}
	a, err := s.repo.Create(ctx, in, createdBy)
	if err != nil {
		return nil, mapRepoErr(err, "create assessment")
	}
	return a, nil
}

func (s *AssessmentService) Get(ctx context.Context, id string) (*model.Assessment, error) {
	a, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get assessment")
	}
	return a, nil
}

func (s *AssessmentService) List(ctx context.Context, f repository.AssessmentFilter) ([]model.Assessment, error) {
	return s.repo.List(ctx, f)
}

// Update hanya untuk draft (aturan 2: published tidak boleh diubah).
func (s *AssessmentService) Update(ctx context.Context, id string, in repository.AssessmentUpdate) (*model.Assessment, error) {
	if err := validatePassingScore(in.PassingScore); err != nil {
		return nil, err
	}
	a, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get assessment")
	}
	if a.Status != model.AssessmentStatusDraft {
		return nil, fmt.Errorf("%w: assessment %s, edit lewat versi baru", ErrInvalidState, a.Status)
	}
	a, err = s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, mapRepoErr(err, "update assessment")
	}
	return a, nil
}

// Delete hanya untuk draft; versi yang sudah dikerjakan ditahan FK attempts.
func (s *AssessmentService) Delete(ctx context.Context, id string) error {
	a, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapRepoErr(err, "get assessment")
	}
	if a.Status != model.AssessmentStatusDraft {
		return fmt.Errorf("%w: assessment %s tidak boleh dihapus", ErrInvalidState, a.Status)
	}
	return mapRepoErr(s.repo.Delete(ctx, id), "delete assessment")
}

// Publish mengunci versi: validasi pohon soal dulu, lalu status -> published.
func (s *AssessmentService) Publish(ctx context.Context, id string) (*model.Assessment, error) {
	a, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get assessment")
	}
	if a.Status != model.AssessmentStatusDraft {
		return nil, fmt.Errorf("%w: hanya draft yang bisa dipublish (status: %s)", ErrInvalidState, a.Status)
	}

	stats, err := s.repo.QuestionStats(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "validasi assessment")
	}
	if err := validateQuestionStats(stats); err != nil {
		return nil, err
	}

	a, err = s.repo.Publish(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "publish assessment")
	}
	return a, nil
}

// NewVersion menyalin versi published menjadi draft versi berikutnya pada
// lineage yang sama, lengkap dengan section/soal/pilihan.
func (s *AssessmentService) NewVersion(ctx context.Context, id string) (*model.Assessment, error) {
	a, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get assessment")
	}
	if a.Status == model.AssessmentStatusDraft {
		return nil, fmt.Errorf("%w: masih draft, edit langsung saja", ErrInvalidState)
	}
	a, err = s.repo.CreateNewVersion(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "create new version")
	}
	return a, nil
}

func validatePassingScore(p *float64) error {
	if p != nil && (*p < 0 || *p > 100) {
		return fmt.Errorf("%w: passing_score harus 0-100 (persen)", ErrValidation)
	}
	return nil
}

// validateQuestionStats menjaga aturan 8 + kunci jawaban yang masuk akal.
func validateQuestionStats(stats []model.QuestionStat) error {
	if len(stats) == 0 {
		return fmt.Errorf("%w: assessment harus punya minimal satu soal", ErrValidation)
	}
	for _, st := range stats {
		switch st.Type {
		case model.QuestionTypeSingleChoice:
			if st.NChoices < 2 {
				return fmt.Errorf("%w: soal %s (single_choice) butuh >= 2 pilihan", ErrValidation, st.QuestionID)
			}
			if st.NCorrect != 1 {
				return fmt.Errorf("%w: soal %s (single_choice) butuh tepat 1 kunci", ErrValidation, st.QuestionID)
			}
		case model.QuestionTypeMultipleChoice:
			if st.NChoices < 2 {
				return fmt.Errorf("%w: soal %s (multiple_choice) butuh >= 2 pilihan", ErrValidation, st.QuestionID)
			}
			if st.NCorrect < 1 {
				return fmt.Errorf("%w: soal %s (multiple_choice) butuh >= 1 kunci", ErrValidation, st.QuestionID)
			}
		default:
			if st.NChoices != 0 {
				return fmt.Errorf("%w: soal %s (%s) tidak boleh punya pilihan", ErrValidation, st.QuestionID, st.Type)
			}
		}
	}
	return nil
}
