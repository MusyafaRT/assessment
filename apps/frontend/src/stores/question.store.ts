import { createStore } from 'zustand/vanilla';
import type { ModelQuestion, ModelQuestionChoice } from '../api/api';
import { api, getApiErrorMessage, isApiForbidden } from '../lib/api';
import { createSvelteStore } from '../lib/zustand.svelte';
import type { ChoiceItem, QuestionItem, SectionItem } from '../types';
import { useAssessmentStore } from './assessment.store';

function mapChoice(c: ModelQuestionChoice): ChoiceItem {
  return {
    id: c.id ?? '',
    text: c.content ?? '',
    isKey: Boolean(c.is_correct),
    position: c.position ?? 1,
  };
}

function mapQuestion(
  q: ModelQuestion,
  choices: ChoiceItem[] = []
): QuestionItem {
  return {
    id: q.id ?? '',
    sectionId: q.section_id ?? '',
    text: q.text ?? '',
    weight: q.points ?? 1,
    type: q.type === 'multiple_choice' ? 'multiple' : 'single',
    backendType: q.type ?? 'single_choice',
    explanation: q.explanation_answer ?? '',
    position: q.position ?? 1,
    choices,
  };
}

export interface QuestionState {
  questions: QuestionItem[];
  loading: boolean;
  error: string | null;
  loadedSectionQuestions: Record<string, boolean>;
  ensureSectionQuestions: (
    sectionId: string,
    force?: boolean
  ) => Promise<void>;
  getQuestionsBySection: (sectionId: string) => QuestionItem[];
  getQuestion: (questionId: string) => QuestionItem | undefined;
  getQuestionsByAssessment: (assessmentId: string) => {
    question: QuestionItem;
    section: SectionItem;
    sectionName: string;
    globalNumber: number;
  }[];
  createQuestion: (sectionId: string) => Promise<QuestionItem | undefined>;
  updateQuestion: (
    id: string,
    patch: Partial<Omit<QuestionItem, 'id'>>
  ) => Promise<void>;
  deleteQuestion: (id: string) => Promise<void>;
  addChoice: (questionId: string) => Promise<void>;
  updateChoiceText: (
    questionId: string,
    choiceId: string,
    text: string
  ) => Promise<void>;
  toggleChoiceKey: (questionId: string, choiceId: string) => Promise<void>;
  deleteChoice: (questionId: string, choiceId: string) => Promise<void>;
  removeBySectionIds: (sectionIds: string[]) => void;
  upsertQuestionsForSections: (
    sectionIds: string[],
    questions: QuestionItem[]
  ) => void;
  clearError: () => void;
  reset: () => void;
}

export const useQuestionStore = createStore<QuestionState>((set, get) => ({
  questions: [],
  loading: false,
  error: null,
  loadedSectionQuestions: {},

  clearError: () => set({ error: null }),
  reset: () =>
    set({
      questions: [],
      loading: false,
      error: null,
      loadedSectionQuestions: {},
    }),

  ensureSectionQuestions: async (sectionId, force = false) => {
    if (!sectionId) return;
    if (!force && get().loadedSectionQuestions[sectionId]) return;
    try {
      const res = await api.sections.questionsList(sectionId);
      const rawQuestions = res.data ?? [];
      const withChoices = await Promise.all(
        rawQuestions.map(async (q) => {
          if (!q.id) return mapQuestion(q, []);
          try {
            const chRes = await api.questions.choicesList(q.id);
            const choices = (chRes.data ?? []).map(mapChoice);
            return mapQuestion(q, choices);
          } catch {
            return mapQuestion(q, []);
          }
        })
      );

      set((state) => ({
        questions: [
          ...state.questions.filter((q) => q.sectionId !== sectionId),
          ...withChoices,
        ],
        loadedSectionQuestions: {
          ...state.loadedSectionQuestions,
          [sectionId]: true,
        },
      }));
    } catch (err) {
      if (!isApiForbidden(err)) {
        set({ error: getApiErrorMessage(err, 'Failed to load questions.') });
      }
    }
  },

  getQuestionsBySection: (sectionId) =>
    get()
      .questions.filter((q) => q.sectionId === sectionId)
      .sort((a, b) => (a.position ?? 0) - (b.position ?? 0)),

  getQuestion: (questionId) =>
    get().questions.find((q) => q.id === questionId),

  getQuestionsByAssessment: (assessmentId) => {
    const secs = useAssessmentStore
      .getState()
      .getSectionsByAssessment(assessmentId);
    const list: {
      question: QuestionItem;
      section: SectionItem;
      sectionName: string;
      globalNumber: number;
    }[] = [];
    let num = 1;
    for (const sec of secs) {
      for (const q of get().getQuestionsBySection(sec.id)) {
        list.push({
          question: q,
          section: sec,
          sectionName: sec.name,
          globalNumber: num++,
        });
      }
    }
    return list;
  },

  createQuestion: async (sectionId) => {
    set({ error: null });
    const existing = get().getQuestionsBySection(sectionId);
    const nextPos = existing.length + 1;
    try {
      const res = await api.sections.questionsCreate(sectionId, {
        text: 'New question',
        type: 'single_choice',
        points: 10,
        position: nextPos,
      });
      const q = res.data;
      let choices: ChoiceItem[] = [];
      if (q.id) {
        const [c1, c2] = await Promise.all([
          api.questions.choicesCreate(q.id, {
            content: 'Option A',
            is_correct: true,
            position: 1,
          }),
          api.questions.choicesCreate(q.id, {
            content: 'Option B',
            is_correct: false,
            position: 2,
          }),
        ]);
        choices = [mapChoice(c1.data), mapChoice(c2.data)];
      }
      const created = mapQuestion(q, choices);
      set((state) => ({ questions: [...state.questions, created] }));
      return created;
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to create question.') });
      return undefined;
    }
  },

  updateQuestion: async (id, patch) => {
    set({ error: null });
    const current = get().getQuestion(id);
    if (!current) return;

    const nextType = patch.type ?? current.type;
    const backendType =
      patch.backendType ??
      (nextType === 'multiple' ? 'multiple_choice' : 'single_choice');

    try {
      const res = await api.questions.questionsPartialUpdate(id, {
        text: patch.text,
        points: patch.weight,
        type: backendType,
        explanation_answer: patch.explanation,
        position: patch.position,
      });

      const updatedBase = mapQuestion(res.data, current.choices);
      let nextChoices = current.choices;

      if (patch.type === 'single' && current.type === 'multiple') {
        let keptFirst = false;
        nextChoices = current.choices.map((c) => {
          if (c.isKey && !keptFirst) {
            keptFirst = true;
            return c;
          }
          return { ...c, isKey: false };
        });
      }

      set((state) => ({
        questions: state.questions.map((q) =>
          q.id === id
            ? {
                ...updatedBase,
                ...patch,
                choices: nextChoices,
              }
            : q
        ),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to update question.') });
    }
  },

  deleteQuestion: async (id) => {
    set({ error: null });
    try {
      await api.questions.questionsDelete(id);
      set((state) => ({
        questions: state.questions.filter((q) => q.id !== id),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to delete question.') });
    }
  },

  addChoice: async (questionId) => {
    const q = get().getQuestion(questionId);
    if (!q) return;
    const nextPos = q.choices.length + 1;
    try {
      const res = await api.questions.choicesCreate(questionId, {
        content: `Option ${String.fromCharCode(65 + q.choices.length)}`,
        is_correct: false,
        position: nextPos,
      });
      const created = mapChoice(res.data);
      set((state) => ({
        questions: state.questions.map((item) =>
          item.id === questionId
            ? { ...item, choices: [...item.choices, created] }
            : item
        ),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to add choice.') });
    }
  },

  updateChoiceText: async (questionId, choiceId, text) => {
    try {
      await api.choices.choicesPartialUpdate(choiceId, { content: text });
      set((state) => ({
        questions: state.questions.map((q) =>
          q.id === questionId
            ? {
                ...q,
                choices: q.choices.map((c) =>
                  c.id === choiceId ? { ...c, text } : c
                ),
              }
            : q
        ),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to update choice.') });
    }
  },

  toggleChoiceKey: async (questionId, choiceId) => {
    const q = get().getQuestion(questionId);
    if (!q) return;
    const target = q.choices.find((c) => c.id === choiceId);
    if (!target) return;

    const nextIsKey = q.type === 'single' ? true : !target.isKey;

    try {
      if (q.type === 'single') {
        await Promise.all(
          q.choices.map((c) =>
            api.choices.choicesPartialUpdate(c.id, {
              is_correct: c.id === choiceId,
            })
          )
        );
      } else {
        await api.choices.choicesPartialUpdate(choiceId, {
          is_correct: nextIsKey,
        });
      }

      set((state) => ({
        questions: state.questions.map((item) => {
          if (item.id !== questionId) return item;
          if (item.type === 'single') {
            return {
              ...item,
              choices: item.choices.map((c) => ({
                ...c,
                isKey: c.id === choiceId,
              })),
            };
          }
          return {
            ...item,
            choices: item.choices.map((c) =>
              c.id === choiceId ? { ...c, isKey: nextIsKey } : c
            ),
          };
        }),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to update answer key.') });
    }
  },

  deleteChoice: async (questionId, choiceId) => {
    const q = get().getQuestion(questionId);
    if (!q || q.choices.length <= 2) return;
    try {
      await api.choices.choicesDelete(choiceId);
      set((state) => ({
        questions: state.questions.map((item) =>
          item.id === questionId
            ? {
                ...item,
                choices: item.choices.filter((c) => c.id !== choiceId),
              }
            : item
        ),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to delete choice.') });
    }
  },

  removeBySectionIds: (sectionIds) => {
    const setIds = new Set(sectionIds);
    set((state) => ({
      questions: state.questions.filter((q) => !setIds.has(q.sectionId)),
    }));
  },

  upsertQuestionsForSections: (sectionIds, questions) => {
    const setIds = new Set(sectionIds);
    set((state) => ({
      questions: [
        ...state.questions.filter((q) => !setIds.has(q.sectionId)),
        ...questions,
      ],
    }));
  },
}));

export const questionStore = createSvelteStore(useQuestionStore);
