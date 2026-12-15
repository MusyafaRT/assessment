import { createStore } from 'zustand/vanilla';
import type { ModelAssessment, ModelSection } from '../api/api';
import {
  api,
  getApiErrorMessage,
  isApiForbidden,
  isApiUnauthorized,
} from '../lib/api';
import { createSvelteStore } from '../lib/zustand.svelte';
import type { AssessmentItem, SectionItem } from '../types';
import { useAuthStore } from './auth.store';

function mapAssessment(a: ModelAssessment): AssessmentItem {
  return {
    id: a.id ?? '',
    courseId: a.course_id ?? '',
    title: a.title ?? 'Untitled Assessment',
    description: a.description ?? '',
    instructions: a.instructions ?? '',
    status: a.status?.toLowerCase() === 'published' ? 'Published' : 'Draft',
    durationMinutes: a.time_limit_minutes ?? 30,
    passingScore: a.passing_score ?? 70,
    maxAttempts: a.max_attempts ?? 1,
    version: a.version ?? 1,
    openAt: '',
    closeAt: '',
  };
}

function mapSection(s: ModelSection, assessmentIdFallback = ''): SectionItem {
  return {
    id: s.id ?? '',
    assessmentId: s.assessment_id ?? assessmentIdFallback,
    name: s.title ?? 'Untitled section',
    description: s.description ?? '',
    weight: s.time_limit_minutes ?? 0,
    order: s.position ?? 1,
  };
}

export interface AssessmentState {
  assessments: AssessmentItem[];
  sections: SectionItem[];
  loading: boolean;
  error: string | null;
  loadedAssessmentSections: Record<string, boolean>;
  fetchAssessments: () => Promise<void>;
  ensureAssessmentSections: (
    assessmentId: string,
    force?: boolean
  ) => Promise<void>;
  getAssessment: (assessmentId: string) => AssessmentItem | undefined;
  getAssessmentsByCourse: (courseId: string) => AssessmentItem[];
  getPublishedAssessments: () => AssessmentItem[];
  getSectionsByAssessment: (assessmentId: string) => SectionItem[];
  getSection: (sectionId: string) => SectionItem | undefined;
  createAssessment: (courseId: string) => Promise<AssessmentItem | undefined>;
  updateAssessment: (
    id: string,
    patch: Partial<Omit<AssessmentItem, 'id'>>
  ) => Promise<void>;
  togglePublishAssessment: (
    id: string
  ) => Promise<{ ok: boolean; error?: string }>;
  deleteAssessment: (id: string) => Promise<void>;
  removeByCourse: (courseId: string) => string[];
  createSection: (
    assessmentId: string,
    input?: {
      name?: string;
      weight?: number;
      topic?: string;
      targetQuestions?: number;
    }
  ) => Promise<SectionItem | undefined>;
  updateSection: (
    id: string,
    patch: Partial<Omit<SectionItem, 'id' | 'assessmentId'>>
  ) => Promise<void>;
  moveSection: (
    assessmentId: string,
    sectionId: string,
    dir: 'up' | 'down'
  ) => Promise<void>;
  deleteSection: (id: string) => Promise<void>;
  upsertSectionsForAssessment: (
    assessmentId: string,
    sections: SectionItem[]
  ) => void;
  clearError: () => void;
  reset: () => void;
}

export const useAssessmentStore = createStore<AssessmentState>((set, get) => ({
  assessments: [],
  sections: [],
  loading: false,
  error: null,
  loadedAssessmentSections: {},

  clearError: () => set({ error: null }),
  reset: () =>
    set({
      assessments: [],
      sections: [],
      loading: false,
      error: null,
      loadedAssessmentSections: {},
    }),

  fetchAssessments: async () => {
    const auth = useAuthStore.getState();
    set({ loading: true, error: null });
    try {
      const res = await api.assessments.assessmentsList();
      set({
        assessments: (res.data ?? []).map(mapAssessment),
        loading: false,
      });
    } catch (err) {
      if (isApiForbidden(err)) {
        auth.setForbiddenMaker(true);
        set({ loading: false });
      } else if (isApiUnauthorized(err)) {
        auth.logout();
        set({ loading: false });
      } else {
        set({
          error: getApiErrorMessage(err, 'Failed to load assessments.'),
          loading: false,
        });
      }
    }
  },

  ensureAssessmentSections: async (assessmentId, force = false) => {
    if (!assessmentId) return;
    if (!force && get().loadedAssessmentSections[assessmentId]) return;
    try {
      const res = await api.assessments.sectionsList(assessmentId);
      const fetched = (res.data ?? []).map((s) => mapSection(s, assessmentId));
      set((state) => ({
        sections: [
          ...state.sections.filter((s) => s.assessmentId !== assessmentId),
          ...fetched,
        ],
        loadedAssessmentSections: {
          ...state.loadedAssessmentSections,
          [assessmentId]: true,
        },
      }));
    } catch (err) {
      if (!isApiForbidden(err)) {
        set({ error: getApiErrorMessage(err, 'Failed to load sections.') });
      }
    }
  },

  getAssessment: (assessmentId) =>
    get().assessments.find((a) => a.id === assessmentId),

  getAssessmentsByCourse: (courseId) =>
    get().assessments.filter((a) => a.courseId === courseId),

  getPublishedAssessments: () =>
    get().assessments.filter((a) => a.status === 'Published'),

  getSectionsByAssessment: (assessmentId) =>
    get()
      .sections.filter((s) => s.assessmentId === assessmentId)
      .sort((a, b) => a.order - b.order),

  getSection: (sectionId) => get().sections.find((s) => s.id === sectionId),

  createAssessment: async (courseId) => {
    set({ error: null });
    try {
      const res = await api.assessments.assessmentsCreate({
        course_id: courseId || undefined,
        title: 'Untitled assessment',
        description: '',
        time_limit_minutes: 30,
        passing_score: 70,
        max_attempts: 1,
      });
      const created = mapAssessment(res.data);
      set((state) => ({ assessments: [...state.assessments, created] }));
      return created;
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to create assessment.') });
      return undefined;
    }
  },

  updateAssessment: async (id, patch) => {
    set({ error: null });
    try {
      const res = await api.assessments.assessmentsPartialUpdate(id, {
        course_id: patch.courseId,
        title: patch.title,
        description: patch.description,
        instructions: patch.instructions,
        time_limit_minutes: patch.durationMinutes,
        passing_score: patch.passingScore,
        max_attempts: patch.maxAttempts,
      });
      const mapped = mapAssessment(res.data);
      set((state) => ({
        assessments: state.assessments.map((a) =>
          a.id === id
            ? {
                ...a,
                ...mapped,
                openAt: a.openAt,
                closeAt: a.closeAt,
                ...patch,
              }
            : a
        ),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to update assessment.') });
    }
  },

  togglePublishAssessment: async (id) => {
    const assessment = get().getAssessment(id);
    if (!assessment) return { ok: false, error: 'Assessment not found.' };

    if (assessment.status === 'Published') {
      try {
        const res = await api.assessments.newVersionCreate(id);
        const created = mapAssessment(res.data);
        set((state) => ({ assessments: [...state.assessments, created] }));
        return { ok: true };
      } catch (err) {
        const msg = getApiErrorMessage(err, 'Failed to create draft version.');
        set({ error: msg });
        return { ok: false, error: msg };
      }
    }

    try {
      const res = await api.assessments.publishCreate(id);
      const updated = mapAssessment(res.data);
      set((state) => ({
        assessments: state.assessments.map((a) => (a.id === id ? updated : a)),
      }));
      return { ok: true };
    } catch (err) {
      const msg = getApiErrorMessage(err, 'Failed to publish assessment.');
      set({ error: msg });
      return { ok: false, error: msg };
    }
  },

  deleteAssessment: async (id) => {
    set({ error: null });
    try {
      await api.assessments.assessmentsDelete(id);
      set((state) => ({
        assessments: state.assessments.filter((a) => a.id !== id),
        sections: state.sections.filter((s) => s.assessmentId !== id),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to delete assessment.') });
    }
  },

  removeByCourse: (courseId) => {
    const removedAssessmentIds = new Set(
      get()
        .assessments.filter((a) => a.courseId === courseId)
        .map((a) => a.id)
    );
    const removedSectionIds = get()
      .sections.filter((s) => removedAssessmentIds.has(s.assessmentId))
      .map((s) => s.id);
    set((state) => ({
      assessments: state.assessments.filter((a) => a.courseId !== courseId),
      sections: state.sections.filter(
        (s) => !removedAssessmentIds.has(s.assessmentId)
      ),
    }));
    return removedSectionIds;
  },

  createSection: async (assessmentId, input) => {
    set({ error: null });
    const existing = get().getSectionsByAssessment(assessmentId);
    const nextOrder =
      existing.length > 0 ? Math.max(...existing.map((s) => s.order)) + 1 : 1;
    const title = input?.name?.trim() || `Section ${nextOrder}`;
    try {
      const res = await api.assessments.sectionsCreate(assessmentId, {
        title,
        position: nextOrder,
      });
      const created = mapSection(res.data, assessmentId);
      if (input?.weight !== undefined) {
        created.weight = input.weight;
      }
      if (input?.topic !== undefined) {
        created.topic = input.topic;
      }
      if (input?.targetQuestions !== undefined) {
        created.targetQuestions = input.targetQuestions;
      }
      set((state) => ({ sections: [...state.sections, created] }));
      return created;
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to create section.') });
      return undefined;
    }
  },

  updateSection: async (id, patch) => {
    set({ error: null });
    try {
      const res = await api.sections.sectionsPartialUpdate(id, {
        title: patch.name,
        description: patch.description,
        position: patch.order,
        time_limit_minutes: patch.weight,
      });
      const mapped = mapSection(res.data);
      set((state) => ({
        sections: state.sections.map((s) =>
          s.id === id ? { ...s, ...patch, ...mapped } : s
        ),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to update section.') });
    }
  },

  moveSection: async (assessmentId, sectionId, dir) => {
    const list = get().getSectionsByAssessment(assessmentId);
    const idx = list.findIndex((s) => s.id === sectionId);
    if (idx === -1) return;
    const swapIdx = dir === 'up' ? idx - 1 : idx + 1;
    if (swapIdx < 0 || swapIdx >= list.length) return;

    const curr = list[idx];
    const target = list[swapIdx];

    await Promise.all([
      get().updateSection(curr.id, { order: target.order }),
      get().updateSection(target.id, { order: curr.order }),
    ]);
  },

  deleteSection: async (id) => {
    set({ error: null });
    try {
      await api.sections.sectionsDelete(id);
      set((state) => ({
        sections: state.sections.filter((s) => s.id !== id),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to delete section.') });
    }
  },

  upsertSectionsForAssessment: (assessmentId, sections) => {
    set((state) => ({
      sections: [
        ...state.sections.filter((s) => s.assessmentId !== assessmentId),
        ...sections,
      ],
    }));
  },
}));

export const assessmentStore = createSvelteStore(useAssessmentStore);
