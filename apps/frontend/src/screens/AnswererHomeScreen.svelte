<script lang="ts">
  import {
    ArrowLeft,
    ArrowRight,
    BookOpen,
    CheckCircle2,
    ClipboardList,
    Clock,
    ListChecks,
    Play,
    RotateCcw,
    Target,
  } from 'lucide-svelte';
  import Badge from '../lib/components/ui/Badge.svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import Card from '../lib/components/ui/Card.svelte';
  import {
    assessmentStore,
    attemptStore,
    courseStore,
    questionStore,
  } from '../stores';
  import { formatNumber, type AssessmentItem } from '../types';

  interface Props {
    selectedCourseId: string | null;
    onSelectCourse: (courseId: string | null) => void;
    onStartAssessment: (assessmentId: string) => void;
  }

  let { selectedCourseId, onSelectCourse, onStartAssessment }: Props = $props();

  const STANDALONE_COURSE_ID = '__standalone__';

  interface CourseGroup {
    id: string;
    code: string;
    name: string;
    description: string;
    assessments: AssessmentItem[];
    total: number;
    completed: number;
    inProgress: number;
  }

  const publishedAssessments = $derived(assessmentStore.getPublishedAssessments());

  function buildGroup(
    id: string,
    code: string,
    name: string,
    description: string,
    assessments: AssessmentItem[]
  ): CourseGroup {
    let completed = 0;
    let inProgress = 0;
    for (const a of assessments) {
      const st = attemptStore.getAttempt(a.id)?.status;
      if (st === 'submitted') completed += 1;
      else if (st === 'in_progress') inProgress += 1;
    }
    return {
      id,
      code,
      name,
      description,
      assessments,
      total: assessments.length,
      completed,
      inProgress,
    };
  }

  const courseGroups = $derived.by(() => {
    const groups: CourseGroup[] = [];
    const knownCourseIds = new Set(courseStore.courses.map((c) => c.id));

    for (const course of courseStore.courses) {
      const list = publishedAssessments.filter((a) => a.courseId === course.id);
      if (list.length > 0) {
        groups.push(
          buildGroup(course.id, course.code, course.name, course.description, list)
        );
      }
    }

    const standalone = publishedAssessments.filter(
      (a) => !a.courseId || !knownCourseIds.has(a.courseId)
    );
    if (standalone.length > 0) {
      groups.push(
        buildGroup(
          STANDALONE_COURSE_ID,
          'GEN',
          'General assessments',
          'Standalone assessments not assigned to a specific course.',
          standalone
        )
      );
    }

    return groups;
  });

  const activeGroup = $derived(
    selectedCourseId
      ? (courseGroups.find((g) => g.id === selectedCourseId) ?? null)
      : null
  );

  async function handleRetake(assessmentId: string) {
    await attemptStore.resetAttempt(assessmentId);
    onStartAssessment(assessmentId);
  }
</script>

<section aria-labelledby="h-ah">
  {#if !activeGroup}
    <div class="mb-6">
      <h1 id="h-ah">Courses</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Choose a course to view its published assessments.
      </p>
    </div>

    {#if courseGroups.length === 0}
      <div class="empty-state">
        <p class="mx-auto max-w-md text-sm text-muted-foreground">
          No published assessments are available right now. Switch to Assessment Maker to publish one.
        </p>
      </div>
    {:else}
      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        {#each courseGroups as group (group.id)}
          <Card class="flex flex-col justify-between gap-4">
            <div class="flex flex-col gap-3">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="badge font-mono text-xs">{group.code}</span>

                {#if group.completed === group.total}
                  <Badge variant="success">
                    <CheckCircle2 class="size-3.5" />
                    <span>Completed</span>
                  </Badge>
                {:else if group.inProgress > 0}
                  <Badge variant="active">
                    <Clock class="size-3.5" />
                    <span class="tabular-nums">
                      {formatNumber(group.inProgress)} in progress
                    </span>
                  </Badge>
                {:else if group.completed > 0}
                  <Badge variant="secondary">
                    <CheckCircle2 class="size-3.5" />
                    <span class="tabular-nums">
                      {formatNumber(group.completed)}/{formatNumber(group.total)} completed
                    </span>
                  </Badge>
                {:else}
                  <Badge variant="secondary">
                    <BookOpen class="size-3.5" />
                    <span>Not started</span>
                  </Badge>
                {/if}
              </div>

              <div>
                <h2 class="text-base font-semibold text-foreground">
                  {group.name}
                </h2>
                {#if group.description}
                  <p class="mt-1 max-w-[65ch] text-sm text-muted-foreground">
                    {group.description}
                  </p>
                {/if}
              </div>

              <div class="flex flex-wrap items-center gap-4 text-xs text-muted-foreground tabular-nums">
                <span class="inline-flex items-center gap-1.5">
                  <ClipboardList class="size-3.5" />
                  {formatNumber(group.total)}
                  {group.total === 1 ? 'assessment' : 'assessments'}
                </span>
                <span class="inline-flex items-center gap-1.5">
                  <CheckCircle2 class="size-3.5" />
                  {formatNumber(group.completed)}/{formatNumber(group.total)} completed
                </span>
              </div>
            </div>

            <div class="flex justify-end border-t border-divider pt-3">
              <Button
                type="button"
                variant="default"
                size="sm"
                onclick={() => onSelectCourse(group.id)}
              >
                View assessments
                <ArrowRight class="size-3.5" />
              </Button>
            </div>
          </Card>
        {/each}
      </div>
    {/if}
  {:else}
    <div class="mb-4">
      <Button
        type="button"
        variant="ghost"
        size="sm"
        onclick={() => onSelectCourse(null)}
      >
        <ArrowLeft class="size-4" />
        Back to courses
      </Button>
    </div>

    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <span class="badge font-mono text-xs">{activeGroup.code}</span>
        <h1 id="h-ah" class="mt-2">{activeGroup.name}</h1>
        {#if activeGroup.description}
          <p class="mt-1 max-w-[65ch] text-sm text-muted-foreground">
            {activeGroup.description}
          </p>
        {/if}
      </div>

      <span class="text-xs text-muted-foreground tabular-nums">
        {formatNumber(activeGroup.completed)} of {formatNumber(activeGroup.total)} completed
      </span>
    </div>

    <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
      {#each activeGroup.assessments as item (item.id)}
        {@const questionCount = questionStore.getQuestionsByAssessment(item.id).length}
        {@const attempt = attemptStore.getAttempt(item.id)}
        {@const isSubmitted = attempt?.status === 'submitted'}
        {@const isInProgress = attempt?.status === 'in_progress'}
        {@const passed =
          isSubmitted &&
          (attempt?.passed ??
            (attempt?.scorePercent ?? 0) >= item.passingScore)}

        <Card class="flex flex-col justify-between gap-4">
          <div class="flex flex-col gap-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="badge font-mono text-xs">{activeGroup.code}</span>

              {#if isSubmitted}
                <Badge variant={passed ? 'success' : 'warning'}>
                  <CheckCircle2 class="size-3.5" />
                  <span class="tabular-nums">
                    {passed ? 'Passed' : 'Submitted'} · {formatNumber(
                      attempt?.scorePercent ?? 0
                    )}%
                  </span>
                </Badge>
              {:else if isInProgress}
                <Badge variant="active">
                  <Clock class="size-3.5" />
                  <span>In progress</span>
                </Badge>
              {:else}
                <Badge variant="secondary">
                  <span>Not started</span>
                </Badge>
              {/if}
            </div>

            <div>
              <h2 class="text-base font-semibold text-foreground">
                {item.title}
              </h2>
              {#if item.description}
                <p class="mt-1 max-w-[65ch] text-sm text-muted-foreground">
                  {item.description}
                </p>
              {/if}
            </div>

            <div class="flex flex-wrap items-center gap-4 text-xs text-muted-foreground tabular-nums">
              <span class="inline-flex items-center gap-1.5">
                <Clock class="size-3.5" />
                {formatNumber(item.durationMinutes)} min
              </span>
              {#if questionCount > 0}
                <span class="inline-flex items-center gap-1.5">
                  <ListChecks class="size-3.5" />
                  {formatNumber(questionCount)} questions
                </span>
              {/if}
              <span class="inline-flex items-center gap-1.5">
                <Target class="size-3.5" />
                Pass {formatNumber(item.passingScore)}%
              </span>
            </div>
          </div>

          <div class="flex flex-wrap items-center justify-end gap-2 border-t border-divider pt-3">
            {#if isSubmitted}
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onclick={() => handleRetake(item.id)}
              >
                <RotateCcw class="size-3.5" />
                Retake
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onclick={() => onStartAssessment(item.id)}
              >
                View result
                <ArrowRight class="size-3.5" />
              </Button>
            {:else if isInProgress}
              <Button
                type="button"
                variant="default"
                size="sm"
                onclick={() => onStartAssessment(item.id)}
              >
                Continue
                <ArrowRight class="size-3.5" />
              </Button>
            {:else}
              <Button
                type="button"
                variant="default"
                size="sm"
                onclick={() => onStartAssessment(item.id)}
              >
                <Play class="size-3.5" />
                Start assessment
              </Button>
            {/if}
          </div>
        </Card>
      {/each}
    </div>
  {/if}
</section>
