<script lang="ts">
  import { onMount } from 'svelte';
  import TopBar from './components/TopBar.svelte';
  import { appStore } from './lib/store.svelte';
  import AnswererHomeScreen from './screens/AnswererHomeScreen.svelte';
  import AssessmentDetailScreen from './screens/AssessmentDetailScreen.svelte';
  import AssessmentScreen from './screens/AssessmentScreen.svelte';
  import CourseScreen from './screens/CourseScreen.svelte';
  import LoginScreen from './screens/LoginScreen.svelte';
  import QuestionDetailScreen from './screens/QuestionDetailScreen.svelte';
  import QuestionsScreen from './screens/QuestionsScreen.svelte';
  import WorksheetScreen from './screens/WorksheetScreen.svelte';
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
  ];

  const MAKER_SCREENS: ScreenId[] = [
    'courses',
    'assessments',
    'assessment-detail',
    'questions',
    'question-detail',
  ];

  function getScreenFromHash(): ScreenId {
    const hash = window.location.hash.replace(/^#/, '') as ScreenId;
    if (!appStore.session) return 'login';
    if (!VALID_SCREENS.includes(hash) || hash === 'login') {
      return appStore.session.role === 'answerer' ? 'answerer-home' : 'courses';
    }
    if (
      appStore.session.role === 'answerer' &&
      MAKER_SCREENS.includes(hash)
    ) {
      return 'answerer-home';
    }
    return hash;
  }

  let activeScreen = $state<ScreenId>(getScreenFromHash());
  let assessmentCourseFilter = $state<string>('all');
  let detailAssessmentId = $state<string>(appStore.assessments[0]?.id ?? '');
  let questionAssessmentFilter = $state<string>('all');
  let questionSectionFilter = $state<string>('all');
  let detailQuestionId = $state<string>(appStore.questions[0]?.id ?? '');
  let worksheetAssessmentId = $state<string>(
    appStore.getPublishedAssessments()[0]?.id ??
      appStore.assessments[0]?.id ??
      ''
  );
  let worksheetPreviewMode = $state<boolean>(false);
  let worksheetReturnScreen = $state<ScreenId>('answerer-home');

  onMount(() => {
    const onHashChange = () => {
      activeScreen = getScreenFromHash();
    };
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  });

  function navigate(screen: ScreenId) {
    activeScreen = screen;
    window.history.replaceState(null, '', `#${screen}`);
  }

  function handleLoginSuccess(user: SessionUser) {
    appStore.login(user);
    navigate(user.role === 'answerer' ? 'answerer-home' : 'courses');
  }

  function handleSwitchRole(role: UserRole) {
    appStore.switchRole(role);
    navigate(role === 'answerer' ? 'answerer-home' : 'courses');
  }

  function handleLogout() {
    appStore.logout();
    navigate('login');
  }

  function handleOpenAssessmentsForCourse(courseId: string) {
    assessmentCourseFilter = courseId;
    navigate('assessments');
  }

  function handleOpenAssessmentDetail(assessmentId: string) {
    detailAssessmentId = assessmentId;
    navigate('assessment-detail');
  }

  function handleOpenQuestions(assessmentId: string, sectionId = 'all') {
    questionAssessmentFilter = assessmentId;
    questionSectionFilter = sectionId;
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

{#if !appStore.session || activeScreen === 'login'}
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
      role={appStore.session.role}
      onNavigate={navigate}
      onSwitchRole={handleSwitchRole}
      onLogout={handleLogout}
    />
    <main class="app-container page-shell py-6 pb-16">
      {#if activeScreen === 'answerer-home' || appStore.session.role === 'answerer'}
        <AnswererHomeScreen onStartAssessment={handleStartAssessment} />
      {:else if activeScreen === 'courses'}
        <CourseScreen onOpenAssessments={handleOpenAssessmentsForCourse} />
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
