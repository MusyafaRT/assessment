package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"assessment/backend/internal/ai"
	"assessment/backend/internal/model"
	"assessment/backend/internal/repository"
)

type fakeGeneratorAssessments struct {
	repository.AssessmentRepository
	created      *model.Assessment
	createdInput repository.AssessmentInput
	createdBy    string
	deletedID    string
}

func (f *fakeGeneratorAssessments) Create(_ context.Context, in repository.AssessmentInput, createdBy string) (*model.Assessment, error) {
	f.createdInput = in
	f.createdBy = createdBy
	f.created = &model.Assessment{ID: "assessment-1", Title: in.Title, CourseID: in.CourseID, Status: model.AssessmentStatusDraft}
	return f.created, nil
}

func (f *fakeGeneratorAssessments) Delete(_ context.Context, id string) error {
	f.deletedID = id
	return nil
}

type fakeGeneratorSections struct {
	repository.SectionRepository
	count int
}

func (f *fakeGeneratorSections) Create(_ context.Context, assessmentID, title string, _ *string, _ *int, _ *int, _ *float64, _ *int, _ *float64, _ *string) (*model.Section, error) {
	f.count++
	return &model.Section{ID: "section-1", AssessmentID: assessmentID, Title: title}, nil
}

type fakeGeneratorQuestions struct {
	repository.QuestionRepository
	count int
}

func (f *fakeGeneratorQuestions) Create(_ context.Context, sectionID, qType, text string, points float64, modelAnswer, explanation *string, _ *int) (*model.Question, error) {
	f.count++
	return &model.Question{
		ID: fmt.Sprintf("question-%d", f.count), SectionID: sectionID,
		Type: qType, Text: text, Points: points,
		ModelAnswer: modelAnswer, ExplanationAnswer: explanation,
	}, nil
}

type fakeGeneratorChoices struct {
	repository.ChoiceRepository
	count int
}

func (f *fakeGeneratorChoices) Create(_ context.Context, questionID, content string, isCorrect bool, _ *int) (*model.QuestionChoice, error) {
	f.count++
	return &model.QuestionChoice{ID: fmt.Sprintf("choice-%d", f.count), QuestionID: questionID, Content: content, IsCorrect: isCorrect}, nil
}

type fakeRAGSearcher struct {
	results []model.RagSearchResult
	err     error
}

func (f *fakeRAGSearcher) Search(_ context.Context, _ RagSearchInput) ([]model.RagSearchResult, error) {
	return f.results, f.err
}

type fakeAIClient struct {
	content      string
	err          error
	model        string
	lastMessages []ai.Message
}

func (f *fakeAIClient) Model() string { return f.model }

func (f *fakeAIClient) Complete(_ context.Context, messages []ai.Message, _ ai.CompleteOptions) (string, error) {
	f.lastMessages = messages
	if f.err != nil {
		return "", f.err
	}
	return f.content, nil
}

func newTestGenerator(client ai.Client, rag ragSearcher) (*GeneratorService, *fakeGeneratorAssessments, *fakeGeneratorSections, *fakeGeneratorQuestions, *fakeGeneratorChoices) {
	assessments := &fakeGeneratorAssessments{}
	sections := &fakeGeneratorSections{}
	questions := &fakeGeneratorQuestions{}
	choices := &fakeGeneratorChoices{}
	return NewGeneratorService(assessments, sections, questions, choices, rag, client), assessments, sections, questions, choices
}

func TestGeneratorGenerateHappyPath(t *testing.T) {
	client := &fakeAIClient{
		model: "openai/gpt-4o-mini",
		content: "```json\n" + `{"questions":[
			{"type":"single_choice","text":"2+2?","points":2,"explanation":"4","choices":[{"content":"4","is_correct":true},{"content":"5","is_correct":false}]},
			{"type":"essay","text":"Jelaskan vektor","points":3,"explanation":"konsep","model_answer":"panjang dan arah"}
		]}` + "\n```",
	}
	svc, assessments, sections, questions, choices := newTestGenerator(client, nil)

	out, err := svc.Generate(context.Background(), GenerateAssessmentInput{
		CourseID:      nil,
		Title:         "Kuis",
		Topic:         "Aritmetika",
		NumQuestions:  2,
		QuestionTypes: []string{model.QuestionTypeSingleChoice, model.QuestionTypeEssay},
		CreatedBy:     "user-1",
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if assessments.created == nil || assessments.created.Status != model.AssessmentStatusDraft {
		t.Fatalf("expected draft assessment, got %+v", assessments.created)
	}
	if assessments.createdBy != "user-1" {
		t.Fatalf("unexpected createdBy: %q", assessments.createdBy)
	}
	if sections.count != 1 || questions.count != 2 || choices.count != 2 {
		t.Fatalf("unexpected persisted counts: sections=%d questions=%d choices=%d", sections.count, questions.count, choices.count)
	}
	if len(out.Questions) != 2 {
		t.Fatalf("expected 2 generated questions, got %d", len(out.Questions))
	}
	if len(out.Questions[0].Choices) != 2 || len(out.Questions[1].Choices) != 0 {
		t.Fatalf("unexpected choices: %+v", out.Questions)
	}
	if out.Model != "openai/gpt-4o-mini" {
		t.Fatalf("unexpected model: %q", out.Model)
	}
}

func TestGeneratorGenerateValidation(t *testing.T) {
	svc, _, _, _, _ := newTestGenerator(&fakeAIClient{}, nil)

	cases := []GenerateAssessmentInput{
		{Topic: "x", NumQuestions: maxGeneratedQuestions + 1},
		{Topic: "x", QuestionTypes: []string{"unknown"}},
		{Topic: "x", Difficulty: "impossible"},
		{NumQuestions: 1}, // tanpa topic/source_text/rag_query
	}
	for i, in := range cases {
		if _, err := svc.Generate(context.Background(), in); !errors.Is(err, ErrValidation) {
			t.Fatalf("case %d: expected ErrValidation, got %v", i, err)
		}
	}
}

func TestGeneratorGenerateNotConfigured(t *testing.T) {
	client := &fakeAIClient{err: ai.ErrNotConfigured}
	svc, assessments, _, _, _ := newTestGenerator(client, nil)

	_, err := svc.Generate(context.Background(), GenerateAssessmentInput{Topic: "x", NumQuestions: 1})
	if !errors.Is(err, ErrServiceUnavailable) {
		t.Fatalf("expected ErrServiceUnavailable, got %v", err)
	}
	if assessments.created != nil {
		t.Fatal("assessment must not be created when AI is unavailable")
	}
}

func TestGeneratorUsesRAGMaterial(t *testing.T) {
	client := &fakeAIClient{content: `{"questions":[{"type":"essay","text":"Q","model_answer":"A"}]}`}
	rag := &fakeRAGSearcher{results: []model.RagSearchResult{
		{DocumentTitle: "Modul 1", Content: "Materi rahasia tentang matriks"},
	}}
	svc, _, _, _, _ := newTestGenerator(client, rag)

	if _, err := svc.Generate(context.Background(), GenerateAssessmentInput{
		RagQuery: "matriks", NumQuestions: 1, QuestionTypes: []string{model.QuestionTypeEssay},
	}); err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if len(client.lastMessages) != 2 || !strings.Contains(client.lastMessages[1].Content, "Materi rahasia") {
		t.Fatalf("RAG material was not injected into prompt: %+v", client.lastMessages)
	}
}

func TestParseGeneratedPayload(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		ok   bool
	}{
		{"plain", `{"questions":[{"type":"essay","text":"Q"}]}`, true},
		{"fenced", "```json\n{\"questions\":[{\"type\":\"essay\",\"text\":\"Q\"}]}\n```", true},
		{"array", `[{"type":"essay","text":"Q"}]`, true},
		{"no json", `maaf saya tidak bisa`, false},
		{"empty questions", `{"questions":[]}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseGeneratedPayload(tc.raw)
			if tc.ok && err != nil {
				t.Fatalf("expected success, got %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestNormalizeGeneratedQuestion(t *testing.T) {
	allowed := map[string]struct{}{
		model.QuestionTypeSingleChoice:   {},
		model.QuestionTypeMultipleChoice: {},
		model.QuestionTypeEssay:          {},
	}

	// Duplikat dan pilihan kosong dibuang, tepat 1 kunci.
	q, err := normalizeGeneratedQuestion(generatedQuestion{
		Type: model.QuestionTypeSingleChoice, Text: "Q",
		Choices: []generatedChoice{
			{Content: "A", IsCorrect: true},
			{Content: " a ", IsCorrect: false},
			{Content: "", IsCorrect: true},
			{Content: "B", IsCorrect: false},
		},
	}, allowed, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Choices) != 2 {
		t.Fatalf("expected 2 unique choices, got %d", len(q.Choices))
	}

	// single_choice dengan 2 kunci harus ditolak.
	if _, err := normalizeGeneratedQuestion(generatedQuestion{
		Type: model.QuestionTypeSingleChoice, Text: "Q",
		Choices: []generatedChoice{{Content: "A", IsCorrect: true}, {Content: "B", IsCorrect: true}},
	}, allowed, 1); err == nil {
		t.Fatal("expected error for two correct answers on single_choice")
	}

	// Essay membuang choices dan model_answer kosong.
	q, err = normalizeGeneratedQuestion(generatedQuestion{
		Type: model.QuestionTypeEssay, Text: "Q",
		ModelAnswer: stringPtr("  "),
		Choices:     []generatedChoice{{Content: "A", IsCorrect: true}},
	}, allowed, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Choices != nil || q.ModelAnswer != nil {
		t.Fatalf("essay should not keep choices/model_answer: %+v", q)
	}

	// Tipe di luar daftar ditolak.
	if _, err := normalizeGeneratedQuestion(generatedQuestion{Type: "essay", Text: "Q"}, map[string]struct{}{}, 1); err == nil {
		t.Fatal("expected error for disallowed type")
	}
}

func stringPtr(s string) *string { return &s }
