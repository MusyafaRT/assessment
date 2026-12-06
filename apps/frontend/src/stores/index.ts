import { useAssessmentStore } from './assessment.store';
import { useAttemptStore } from './attempt.store';
import { useAuthStore } from './auth.store';
import { useCourseStore } from './course.store';
import { useQuestionStore } from './question.store';

export { authStore, useAuthStore } from './auth.store';
export { courseStore, useCourseStore } from './course.store';
export { assessmentStore, useAssessmentStore } from './assessment.store';
export { questionStore, useQuestionStore } from './question.store';
export { attemptStore, useAttemptStore } from './attempt.store';

export async function loadWorkspaceData(): Promise<void> {
  if (!useAuthStore.getState().session) return;
  useAuthStore.getState().setForbiddenMaker(false);

  await Promise.all([
    useAttemptStore.getState().fetchMyAttempts(),
    useCourseStore.getState().fetchCourses(),
    useAssessmentStore.getState().fetchAssessments(),
  ]);
}

export async function initWorkspace(): Promise<boolean> {
  const ok = await useAuthStore.getState().initSession();
  if (ok) {
    await loadWorkspaceData();
  }
  return ok;
}

export function logoutAll(): void {
  useAuthStore.getState().logout();
  useCourseStore.getState().reset();
  useAssessmentStore.getState().reset();
  useQuestionStore.getState().reset();
  useAttemptStore.getState().reset();
}

export async function ensureAssessmentTree(
  assessmentId: string
): Promise<void> {
  if (!assessmentId) return;
  await useAssessmentStore.getState().ensureAssessmentSections(assessmentId);
  const secs = useAssessmentStore
    .getState()
    .getSectionsByAssessment(assessmentId);
  await Promise.all(
    secs.map((s) => useQuestionStore.getState().ensureSectionQuestions(s.id))
  );
}

export async function ensureAllQuestionsLoaded(): Promise<void> {
  const assessments = useAssessmentStore.getState().assessments;
  await Promise.all(assessments.map((a) => ensureAssessmentTree(a.id)));
}

export async function deleteCourseCascade(courseId: string): Promise<void> {
  await useCourseStore.getState().deleteCourse(courseId);
  const removedSectionIds = useAssessmentStore
    .getState()
    .removeByCourse(courseId);
  useQuestionStore.getState().removeBySectionIds(removedSectionIds);
}

export async function deleteAssessmentCascade(
  assessmentId: string
): Promise<void> {
  const sectionIds = useAssessmentStore
    .getState()
    .getSectionsByAssessment(assessmentId)
    .map((s) => s.id);
  await useAssessmentStore.getState().deleteAssessment(assessmentId);
  useQuestionStore.getState().removeBySectionIds(sectionIds);
  useAttemptStore.getState().removeAttempt(assessmentId);
}

export async function deleteSectionCascade(sectionId: string): Promise<void> {
  await useAssessmentStore.getState().deleteSection(sectionId);
  useQuestionStore.getState().removeBySectionIds([sectionId]);
}
