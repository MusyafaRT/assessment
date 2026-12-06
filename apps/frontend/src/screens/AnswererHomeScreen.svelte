<script lang="ts">
  import {
    ArrowRight,
    CheckCircle2,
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
  import { formatNumber } from '../types';

  interface Props {
    onStartAssessment: (assessmentId: string) => void;
  }

  let { onStartAssessment }: Props = $props();

  let selectedCourseId = $state<string>('all');

  const publishedAssessments = $derived(assessmentStore.getPublishedAssessments());

  const coursesWithPublished = $derived.by(() => {
    const ids = new Set(publishedAssessments.map((a) => a.courseId));
    return courseStore.courses.filter((c) => ids.has(c.id));
  });

  const filteredAssessments = $derived(
    selectedCourseId === 'all'
      ? publishedAssessments
      : publishedAssessments.filter((a) => a.courseId === selectedCourseId)
  );

  async function handleRetake(assessmentId: string) {
    await attemptStore.resetAttempt(assessmentId);
    onStartAssessment(assessmentId);
  }
</script>

<section aria-labelledby="h-ah">
  <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
    <div>
      <h1 id="h-ah">Available assessments</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Choose a published assessment to begin, continue, or review your result.
      </p>
    </div>

    {#if coursesWithPublished.length > 1}
      <div
        class="flex flex-wrap items-center gap-1.5"
        role="group"
        aria-label="Filter by course"
      >
        <button
          type="button"
          onclick={() => (selectedCourseId = 'all')}
          class="nav-tab min-h-9 cursor-pointer {selectedCourseId === 'all'
            ? 'nav-tab-active'
            : ''}"
        >
          All
        </button>
        {#each coursesWithPublished as course (course.id)}
          <button
            type="button"
            onclick={() => (selectedCourseId = course.id)}
            class="nav-tab min-h-9 cursor-pointer {selectedCourseId === course.id
              ? 'nav-tab-active'
              : ''}"
          >
            {course.code}
          </button>
        {/each}
      </div>
    {/if}
  </div>

  {#if filteredAssessments.length === 0}
    <div class="empty-state">
      <p class="mx-auto max-w-md text-sm text-muted-foreground">
        No published assessments are available right now. Switch to Assessment Maker to publish one.
      </p>
    </div>
  {:else}
    <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
      {#each filteredAssessments as item (item.id)}
        {@const course = courseStore.getCourse(item.courseId)}
        {@const questionCount = questionStore.getQuestionsByAssessment(item.id).length}
        {@const attempt = attemptStore.getAttempt(item.id)}
        {@const isSubmitted = attempt?.status === 'submitted'}
        {@const isInProgress = attempt?.status === 'in_progress'}
        {@const passed =
          isSubmitted && (attempt?.scorePercent ?? 0) >= item.passingScore}

        <Card class="flex flex-col justify-between gap-4">
          <div class="flex flex-col gap-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                {#if course}
                  <span class="badge font-mono text-xs">{course.code}</span>
                  <span class="text-xs text-muted-foreground">
                    {course.name}
                  </span>
                {/if}
              </div>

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
              <span class="inline-flex items-center gap-1.5">
                <ListChecks class="size-3.5" />
                {formatNumber(questionCount)} questions
              </span>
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
