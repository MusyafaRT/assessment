import { createStore } from 'zustand/vanilla';
import type { ModelCourse } from '../api/api';
import {
  api,
  getApiErrorMessage,
  isApiForbidden,
  isApiUnauthorized,
} from '../lib/api';
import { createSvelteStore } from '../lib/zustand.svelte';
import type { CourseItem } from '../types';
import { useAuthStore } from './auth.store';

function deriveCourseCode(title: string): string {
  const words = title.trim().split(/\s+/).filter(Boolean);
  if (words.length === 0) return 'CRS';
  if (words.length === 1) return words[0].slice(0, 6).toUpperCase();
  return words
    .slice(0, 4)
    .map((w) => w[0]?.toUpperCase() ?? '')
    .join('');
}

function mapCourse(c: ModelCourse, fallbackInstructor = ''): CourseItem {
  const title = c.title ?? 'Untitled Course';
  return {
    id: c.id ?? '',
    code: deriveCourseCode(title),
    name: title,
    instructor: fallbackInstructor,
    status: 'Active',
    description: c.description ?? '',
  };
}

export interface CourseState {
  courses: CourseItem[];
  loading: boolean;
  error: string | null;
  fetchCourses: () => Promise<void>;
  getCourse: (courseId: string) => CourseItem | undefined;
  createCourse: (
    input: Omit<CourseItem, 'id'>
  ) => Promise<CourseItem | undefined>;
  updateCourse: (
    id: string,
    patch: Partial<Omit<CourseItem, 'id'>>
  ) => Promise<void>;
  archiveCourse: (id: string) => void;
  deleteCourse: (id: string) => Promise<void>;
  clearError: () => void;
  reset: () => void;
}

export const useCourseStore = createStore<CourseState>((set, get) => ({
  courses: [],
  loading: false,
  error: null,

  clearError: () => set({ error: null }),
  reset: () => set({ courses: [], loading: false, error: null }),

  fetchCourses: async () => {
    const auth = useAuthStore.getState();
    set({ loading: true, error: null });
    try {
      const res = await api.courses.coursesList();
      const mapped = (res.data ?? []).map((c) =>
        mapCourse(
          c,
          c.created_by && c.created_by === auth.session?.id
            ? auth.session.name
            : ''
        )
      );
      set({ courses: mapped, loading: false });
    } catch (err) {
      if (isApiForbidden(err)) {
        auth.setForbiddenMaker(true);
        set({ loading: false });
      } else if (isApiUnauthorized(err)) {
        auth.logout();
        set({ loading: false });
      } else {
        const msg = getApiErrorMessage(err, 'Failed to load courses.');
        set({ error: msg, loading: false });
      }
    }
  },

  getCourse: (courseId) => get().courses.find((c) => c.id === courseId),

  createCourse: async (input) => {
    const session = useAuthStore.getState().session;
    set({ error: null });
    try {
      const res = await api.courses.coursesCreate({
        title: input.name,
        description: input.description,
      });
      const created: CourseItem = {
        ...mapCourse(res.data, input.instructor || session?.name || ''),
        code: input.code || deriveCourseCode(res.data.title ?? input.name),
        status: input.status,
      };
      set((state) => ({ courses: [...state.courses, created] }));
      return created;
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to create course.') });
      return undefined;
    }
  },

  updateCourse: async (id, patch) => {
    set({ error: null });
    try {
      const res = await api.courses.coursesPartialUpdate(id, {
        title: patch.name,
        description: patch.description,
      });
      set((state) => ({
        courses: state.courses.map((c) =>
          c.id === id
            ? {
                ...c,
                ...patch,
                name: res.data.title ?? patch.name ?? c.name,
                description:
                  res.data.description ?? patch.description ?? c.description,
              }
            : c
        ),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to update course.') });
    }
  },

  archiveCourse: (id) => {
    set((state) => ({
      courses: state.courses.map((c) =>
        c.id === id ? { ...c, status: 'Archived' } : c
      ),
    }));
  },

  deleteCourse: async (id) => {
    set({ error: null });
    try {
      await api.courses.coursesDelete(id);
      set((state) => ({
        courses: state.courses.filter((c) => c.id !== id),
      }));
    } catch (err) {
      set({ error: getApiErrorMessage(err, 'Failed to delete course.') });
    }
  },
}));

export const courseStore = createSvelteStore(useCourseStore);
