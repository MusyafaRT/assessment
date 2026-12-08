<script lang="ts">
  import { onMount } from 'svelte';
  import TopBar from './components/TopBar.svelte';
  import AnswererHomeScreen from './screens/AnswererHomeScreen.svelte';
  import AssessmentDetailScreen from './screens/AssessmentDetailScreen.svelte';
  import AssessmentScreen from './screens/AssessmentScreen.svelte';
  import CourseScreen from './screens/CourseScreen.svelte';
  import LoginScreen from './screens/LoginScreen.svelte';
  import QuestionDetailScreen from './screens/QuestionDetailScreen.svelte';
  import RagDocumentScreen from './screens/RagDocumentScreen.svelte';
  import QuestionsScreen from './screens/QuestionsScreen.svelte';
  import WorksheetScreen from './screens/WorksheetScreen.svelte';
  import {
    assessmentStore,
    attemptStore,
    authStore,
    courseStore,
    ensureAllQuestionsLoaded,
    ensureAssessmentTree,
    initWorkspace,
    loadWorkspaceData,
    logoutAll,
    questionStore,
  } from './stores';
  import type { ScreenId, SessionUser, UserRole } from './types';

  const VALID_SCREENS: ScreenId[] = [
    'login',
    'answerer-home',
    'worksheet',
    'courses',
    'assessments',
    'assessment-detail',
    'questions',
    'question-detail',
    'rag-documents',
  ];

  const MAKER_SCREENS: ScreenId[] = [
    'courses',
    'assessments',
    'assessment-detail',
    'questions',
    'question-detail',
    'rag-documents',
  ];

  function getScreenFromHash(): ScreenId {
    const hash = window.location.hash.replace(/^#/, '') as ScreenId;
    if (!authStore.session) return 'login';
    if (!VALID_SCREENS.includes(hash) || hash === 'login') {
      return authStore.session.role === 'answerer' ? 'answerer-home' : 'courses';
    }
    if (
      authStore.session.role === 'answerer' &&
      MAKER_SCREENS.includes(hash)
    ) {
      return 'answerer-home';
    }
    return hash;
  }

  let activeScreen = $state<ScreenId>(getScreenFromHash());
  let answererCourseId = $state<string | null>(null);
  let ragCourseId = $state<string>('');
  let assessmentCourseFilter = $state<string>('all');
  let detailAssessmentId = $state<string>(assessmentStore.assessments[0]?.id ?? '');
  let questionAssessmentFilter = $state<string>('all');
  let questionSectionFilter = $state<string>('all');
  let detailQuestionId = $state<string>(questionStore.questions[0]?.id ?? '');
  let worksheetAssessmentId = $state<string>(
    assessmentStore.getPublishedAssessments()[0]?.id ??
      assessmentStore.assessments[0]?.id ??
      ''
  );
  let worksheetPreviewMode = $state<boolean>(false);
  let worksheetReturnScreen = $state<ScreenId>('answerer-home');

  const globalError = $derived(
    authStore.error ||
      courseStore.error ||
      assessmentStore.error ||
      questionStore.error ||
      attemptStore.error
  );

  function clearGlobalError() {
    authStore.clearError();
    courseStore.clearError();
    assessmentStore.clearError();
    questionStore.clearError();
    attemptStore.clearError();
  }

  onMount(() => {
    void initWorkspace();
    const onHashChange = () => {
      activeScreen = getScreenFromHash();
    };
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  });

  function navigate(screen: ScreenId) {
    activeScreen = screen;
    window.history.replaceState(null, '', `#${screen}`);
    if (screen === 'questions') {
      void ensureAllQuestionsLoaded();
    } else if (screen === 'assessment-detail' && detailAssessmentId) {
      void ensureAssessmentTree(detailAssessmentId);
    }
  }

  function handleLoginSuccess(user: SessionUser) {
    authStore.login(user);
    answererCourseId = null;
    void loadWorkspaceData();
    navigate(user.role === 'answerer' ? 'answerer-home' : 'courses');
  }

  function handleSwitchRole(role: UserRole) {
    authStore.switchRole(role);
    answererCourseId = null;
    void loadWorkspaceData();
    navigate(role === 'answerer' ? 'answerer-home' : 'courses');
  }

  function handleLogout() {
    logoutAll();
    answererCourseId = null;
    navigate('login');
  }

  function handleOpenDocumentsForCourse(courseId: string) {
    ragCourseId = courseId;
    navigate('rag-documents');
  }

  function handleOpenAssessmentsForCourse(courseId: string) {
    assessmentCourseFilter = courseId;
    navigate('assessments');
  }

  function handleOpenAssessmentDetail(assessmentId: string) {
    detailAssessmentId = assessmentId;
    void ensureAssessmentTree(assessmentId);
    navigate('assessment-detail');
  }

  function handleOpenQuestions(assessmentId: string, sectionId = 'all') {
    questionAssessmentFilter = assessmentId;
    questionSectionFilter = sectionId;
    if (assessmentId !== 'all') {
      void ensureAssessmentTree(assessmentId);
    } else {
      void ensureAllQuestionsLoaded();
    }
    navigate('questions');
  }

  function handleOpenQuestionDetail(questionId: string) {
    detailQuestionId = questionId;
    navigate('question-detail');
  }

  function handlePreviewWorksheet(assessmentId: string) {
    worksheetAssessmentId = assessmentId;
    worksheetPreviewMode = true;
    worksheetReturnScreen = activeScreen;
    void ensureAssessmentTree(assessmentId);
    navigate('worksheet');
  }

  function handleStartAssessment(assessmentId: string) {
    worksheetAssessmentId = assessmentId;
    worksheetPreviewMode = false;
    worksheetReturnScreen = 'answerer-home';
    navigate('worksheet');
  }

  function handleExitWorksheet() {
    if (worksheetPreviewMode) {
      worksheetPreviewMode = false;
      navigate(
        worksheetReturnScreen === 'assessment-detail'
          ? 'assessment-detail'
          : 'assessments'
      );
    } else {
      navigate('answerer-home');
    }
  }
</script>

{#if !authStore.session || activeScreen === 'login'}
  <LoginScreen onLoginSuccess={handleLoginSuccess} />
{:else if activeScreen === 'worksheet'}
  <WorksheetScreen
    assessmentId={worksheetAssessmentId}
    previewMode={worksheetPreviewMode}
    onExit={handleExitWorksheet}
  />
{:else}
  <div class="min-h-screen bg-background text-foreground">
    <TopBar
      {activeScreen}
      role={authStore.session.role}
      onNavigate={(screen) => {
        if (screen === 'answerer-home') answererCourseId = null;
        navigate(screen);
      }}
      onSwitchRole={handleSwitchRole}
      onLogout={handleLogout}
    />
    <main class="app-container page-shell py-6 pb-16">
      {#if globalError}
        <div
          class="mb-4 flex items-center justify-between gap-3 rounded-[var(--radius-chip)] border border-destructive/40 bg-destructive/10 px-4 py-2.5 text-sm text-destructive"
          role="alert"
        >
          <span>{globalError}</span>
          <button
            type="button"
            class="cursor-pointer text-xs font-medium underline"
            onclick={clearGlobalError}
          >
            Dismiss
          </button>
        </div>
      {/if}
      {#if authStore.forbiddenMaker && authStore.session.role === 'maker'}
        <div
          class="mb-4 rounded-[var(--radius-chip)] border border-border bg-muted px-4 py-2.5 text-sm text-muted-foreground"
          role="status"
        >
          Your account has participant permissions only. Maker endpoints require an instructor or admin role.
        </div>
      {/if}
      {#if activeScreen === 'answerer-home' || authStore.session.role === 'answerer'}
        <AnswererHomeScreen
          selectedCourseId={answererCourseId}
          onSelectCourse={(id) => (answererCourseId = id)}
          onStartAssessment={handleStartAssessment}
        />
      {:else if activeScreen === 'courses'}
        <CourseScreen
          onOpenAssessments={handleOpenAssessmentsForCourse}
          onOpenDocuments={handleOpenDocumentsForCourse}
        />
      {:else if activeScreen === 'rag-documents'}
        <RagDocumentScreen
          courseId={ragCourseId}
          onBack={() => navigate('courses')}
        />
      {:else if activeScreen === 'assessments'}
        <AssessmentScreen
          courseFilterId={assessmentCourseFilter}
          onChangeCourseFilter={(id) => (assessmentCourseFilter = id)}
          onOpenDetail={handleOpenAssessmentDetail}
          onOpenQuestions={(id) => handleOpenQuestions(id, 'all')}
          onPreviewWorksheet={handlePreviewWorksheet}
        />
      {:else if activeScreen === 'assessment-detail'}
        <AssessmentDetailScreen
          assessmentId={detailAssessmentId}
          onBack={() => navigate('assessments')}
          onOpenQuestions={(aId, sId) => handleOpenQuestions(aId, sId)}
          onPreviewWorksheet={handlePreviewWorksheet}
        />
      {:else if activeScreen === 'questions'}
        <QuestionsScreen
          assessmentFilterId={questionAssessmentFilter}
          sectionFilterId={questionSectionFilter}
          onChangeAssessmentFilter={(id) => (questionAssessmentFilter = id)}
          onChangeSectionFilter={(id) => (questionSectionFilter = id)}
          onOpenDetail={handleOpenQuestionDetail}
        />
      {:else if activeScreen === 'question-detail'}
        <QuestionDetailScreen
          questionId={detailQuestionId}
          onBack={() => navigate('questions')}
        />
      {/if}
    </main>
  </div>
{/if}
