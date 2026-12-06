import { createStore } from 'zustand/vanilla';
import { api, getApiErrorMessage, isApiUnauthorized } from '../lib/api';
import { createSvelteStore } from '../lib/zustand.svelte';
import { useAssessmentStore } from './assessment.store';
import { useAuthStore } from './auth.store';
import { useQuestionStore } from './question.store';
function computeSecondsLeft(deadlineAt, fallbackMinutes = 30) {
    if (!deadlineAt)
        return fallbackMinutes * 60;
    const diff = Math.floor((new Date(deadlineAt).getTime() - Date.now()) / 1000);
    return Math.max(0, diff);
}
function mapAttemptListItem(a) {
    const maxScore = a.max_score ?? 0;
    const totalScore = a.total_score ?? 0;
    const isSubmitted = a.status === 'submitted' ||
        a.status === 'graded' ||
        a.status === 'expired';
    return {
        id: a.id,
        assessmentId: a.assessment_id ?? '',
        assessmentTitle: a.assessment_title,
        attemptNumber: a.attempt_number,
        answers: {},
        textAnswers: {},
        flagged: {},
        secondsLeft: isSubmitted ? 0 : computeSecondsLeft(a.deadline_at),
        status: isSubmitted ? 'submitted' : 'in_progress',
        submittedAt: a.submitted_at,
        earnedPoints: totalScore,
        totalPoints: maxScore,
        scorePercent: maxScore > 0 ? Math.round((totalScore / maxScore) * 100) : 0,
        passed: a.passed,
    };
}
function applyAttemptView(view, currentAttempts) {
    const assessmentId = view.assessment_id ?? '';
    const answers = {};
    const textAnswers = {};
    const nextSections = [];
    const nextQuestions = [];
    for (const sec of view.sections ?? []) {
        const secId = sec.id ?? '';
        nextSections.push({
            id: secId,
            assessmentId,
            name: sec.title ?? 'Section',
            weight: 0,
            order: sec.position ?? 1,
        });
        for (const qv of sec.questions ?? []) {
            const qId = qv.id ?? '';
            const choices = (qv.choices ?? []).map((c) => ({
                id: c.id ?? '',
                text: c.content ?? '',
                isKey: Boolean(c.is_correct),
                position: c.position ?? 1,
            }));
            nextQuestions.push({
                id: qId,
                sectionId: secId,
                text: qv.text ?? '',
                weight: qv.points ?? 1,
                type: qv.type === 'multiple_choice' ? 'multiple' : 'single',
                backendType: qv.type ?? 'single_choice',
                explanation: qv.explanation_answer ?? qv.model_answer ?? '',
                position: qv.position ?? 1,
                choices,
            });
            if (qv.answer) {
                answers[qId] = qv.answer.choice_ids ?? [];
                if (qv.answer.answer_text) {
                    textAnswers[qId] = qv.answer.answer_text;
                }
            }
        }
    }
    if (nextSections.length > 0) {
        useAssessmentStore
            .getState()
            .upsertSectionsForAssessment(assessmentId, nextSections);
        useQuestionStore.getState().upsertQuestionsForSections(nextSections.map((s) => s.id), nextQuestions);
    }
    const maxScore = view.max_score ?? 0;
    const totalScore = view.total_score ?? 0;
    const isSubmitted = view.status === 'submitted' ||
        view.status === 'graded' ||
        view.status === 'expired';
    const existing = currentAttempts[assessmentId];
    return {
        id: view.id,
        assessmentId,
        assessmentTitle: view.assessment_title,
        attemptNumber: view.attempt_number,
        answers,
        textAnswers,
        flagged: existing?.flagged ?? {},
        secondsLeft: isSubmitted ? 0 : computeSecondsLeft(view.deadline_at),
        status: isSubmitted ? 'submitted' : 'in_progress',
        submittedAt: view.submitted_at,
        earnedPoints: totalScore,
        totalPoints: maxScore,
        scorePercent: maxScore > 0 ? Math.round((totalScore / maxScore) * 100) : 0,
        passed: view.passed,
    };
}
export const useAttemptStore = createStore((set, get) => ({
    attempts: {},
    loading: false,
    error: null,
    clearError: () => set({ error: null }),
    reset: () => set({ attempts: {}, loading: false, error: null }),
    fetchMyAttempts: async () => {
        set({ loading: true, error: null });
        try {
            const res = await api.attempts.attemptsList();
            const nextAttempts = { ...get().attempts };
            const seen = new Set();
            for (const item of res.data ?? []) {
                if (!item.assessment_id || seen.has(item.assessment_id))
                    continue;
                seen.add(item.assessment_id);
                const mapped = mapAttemptListItem(item);
                const existing = nextAttempts[item.assessment_id];
                nextAttempts[item.assessment_id] = {
                    ...mapped,
                    answers: existing?.answers ?? mapped.answers,
                    flagged: existing?.flagged ?? mapped.flagged,
                };
            }
            set({ attempts: nextAttempts, loading: false });
        }
        catch (err) {
            if (isApiUnauthorized(err)) {
                useAuthStore.getState().logout();
            }
            else {
                set({ error: getApiErrorMessage(err, 'Failed to load attempts.') });
            }
            set({ loading: false });
        }
    },
    getAttempt: (assessmentId) => get().attempts[assessmentId],
    startOrResumeAttempt: async (assessmentId) => {
        set({ error: null });
        const existing = get().attempts[assessmentId];
        if (existing?.id) {
            try {
                const res = await api.attempts.attemptsDetail(existing.id);
                const attempt = applyAttemptView(res.data, get().attempts);
                set((state) => ({
                    attempts: { ...state.attempts, [assessmentId]: attempt },
                }));
                return attempt;
            }
            catch (err) {
                set({ error: getApiErrorMessage(err, 'Failed to load attempt.') });
            }
        }
        try {
            const res = await api.assessments.attemptsCreate(assessmentId);
            let viewData = res.data;
            if (res.data.id) {
                const detailRes = await api.attempts.attemptsDetail(res.data.id);
                viewData = detailRes.data;
            }
            const attempt = applyAttemptView(viewData, get().attempts);
            set((state) => ({
                attempts: { ...state.attempts, [assessmentId]: attempt },
            }));
            return attempt;
        }
        catch (err) {
            set({ error: getApiErrorMessage(err, 'Failed to start attempt.') });
            return existing;
        }
    },
    toggleAnswer: async (assessmentId, questionId, choiceId, type) => {
        const attempt = get().attempts[assessmentId];
        if (!attempt || attempt.status === 'submitted')
            return;
        const current = attempt.answers[questionId] ?? [];
        const next = type === 'single'
            ? [choiceId]
            : current.includes(choiceId)
                ? current.filter((id) => id !== choiceId)
                : [...current, choiceId];
        set((state) => ({
            attempts: {
                ...state.attempts,
                [assessmentId]: {
                    ...attempt,
                    answers: {
                        ...attempt.answers,
                        [questionId]: next,
                    },
                },
            },
        }));
        if (attempt.id) {
            try {
                await api.attempts.answersUpdate(attempt.id, {
                    question_id: questionId,
                    choice_ids: next,
                });
            }
            catch (err) {
                set({ error: getApiErrorMessage(err, 'Failed to save answer.') });
            }
        }
    },
    toggleFlag: (assessmentId, questionId) => {
        const attempt = get().attempts[assessmentId];
        if (!attempt)
            return;
        set((state) => ({
            attempts: {
                ...state.attempts,
                [assessmentId]: {
                    ...attempt,
                    flagged: {
                        ...attempt.flagged,
                        [questionId]: !attempt.flagged[questionId],
                    },
                },
            },
        }));
    },
    decrementTimer: (assessmentId) => {
        const attempt = get().attempts[assessmentId];
        if (!attempt || attempt.status !== 'in_progress')
            return;
        if (attempt.secondsLeft <= 0)
            return;
        set((state) => ({
            attempts: {
                ...state.attempts,
                [assessmentId]: {
                    ...attempt,
                    secondsLeft: attempt.secondsLeft - 1,
                },
            },
        }));
    },
    submitAttempt: async (assessmentId) => {
        const attempt = get().attempts[assessmentId];
        if (!attempt)
            return undefined;
        if (attempt.id) {
            try {
                await api.attempts.submitCreate(attempt.id);
                const detailRes = await api.attempts.attemptsDetail(attempt.id);
                const updated = applyAttemptView(detailRes.data, get().attempts);
                set((state) => ({
                    attempts: { ...state.attempts, [assessmentId]: updated },
                }));
                return updated;
            }
            catch (err) {
                set({ error: getApiErrorMessage(err, 'Failed to submit attempt.') });
                return attempt;
            }
        }
        return attempt;
    },
    resetAttempt: async (assessmentId) => {
        set({ error: null });
        try {
            const res = await api.assessments.attemptsCreate(assessmentId);
            let viewData = res.data;
            if (res.data.id) {
                const detailRes = await api.attempts.attemptsDetail(res.data.id);
                viewData = detailRes.data;
            }
            const attempt = applyAttemptView(viewData, get().attempts);
            set((state) => ({
                attempts: { ...state.attempts, [assessmentId]: attempt },
            }));
        }
        catch (err) {
            set({ error: getApiErrorMessage(err, 'Failed to start new attempt.') });
        }
    },
    removeAttempt: (assessmentId) => {
        set((state) => {
            const next = { ...state.attempts };
            delete next[assessmentId];
            return { attempts: next };
        });
    },
}));
export const attemptStore = createSvelteStore(useAttemptStore);
