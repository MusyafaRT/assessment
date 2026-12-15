<script lang="ts">
  import {
    AlertTriangle,
    ArrowLeft,
    ArrowRight,
    Check,
    CheckCircle2,
    Clock,
    Eye,
    Flag,
    Moon,
    RotateCcw,
    Sun,
    XCircle,
  } from 'lucide-svelte';
  import { onMount, untrack } from 'svelte';
  import MarkdownMath from '../components/MarkdownMath.svelte';
  import Badge from '../lib/components/ui/Badge.svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import Card from '../lib/components/ui/Card.svelte';
  import {
    assessmentStore,
    attemptStore,
    courseStore,
    ensureAssessmentTree,
    questionStore,
    useAttemptStore,
  } from '../stores';
  import { theme } from '../lib/theme.svelte';
  import { formatNumber, type AttemptItem } from '../types';

  interface Props {
    assessmentId: string;
    previewMode?: boolean;
    onExit: () => void;
  }

  let { assessmentId, previewMode = false, onExit }: Props = $props();

  const assessment = $derived(assessmentStore.getAssessment(assessmentId));
  const course = $derived(
    assessment ? courseStore.getCourse(assessment.courseId) : undefined
  );
  const items = $derived.by(() => {
    void assessmentStore.sections;
    return questionStore.getQuestionsByAssessment(assessmentId);
  });

  let currentIndex = $state(0);
  let confirmSubmit = $state(false);
  let statusText = $state('Saved automatically');

  let previewAttempt = $state<AttemptItem>({
    assessmentId: '',
    answers: {},
    flagged: {},
    secondsLeft: 45 * 60,
    status: 'in_progress',
  });

  $effect(() => {
    const id = assessmentId;
    const isPreview = previewMode;
    untrack(() => {
      currentIndex = 0;
      confirmSubmit = false;
      if (!id) return;
      if (isPreview) {
        void ensureAssessmentTree(id);
        previewAttempt = {
          assessmentId: id,
          answers: {},
          flagged: {},
          secondsLeft: (assessment?.durationMinutes ?? 30) * 60,
          status: 'in_progress',
        };
      } else {
        void useAttemptStore.getState().startOrResumeAttempt(id);
      }
    });
  });

  const attempt = $derived(
    previewMode ? previewAttempt : attemptStore.getAttempt(assessmentId)
  );

  onMount(() => {
    const id = window.setInterval(() => {
      if (previewMode) {
        if (previewAttempt.status === 'in_progress' && previewAttempt.secondsLeft > 0) {
          previewAttempt = {
            ...previewAttempt,
            secondsLeft: previewAttempt.secondsLeft - 1,
          };
        }
      } else {
        attemptStore.decrementTimer(assessmentId);
      }
    }, 1000);
    return () => window.clearInterval(id);
  });

  function formatTimer(seconds: number): string {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
  }

  const currentItem = $derived(items[currentIndex]);
  const answeredCount = $derived(
    attempt
      ? Object.values(attempt.answers).filter((ids) => ids.length > 0).length
      : 0
  );
  const flaggedCount = $derived(
    attempt
      ? Object.values(attempt.flagged).filter(Boolean).length
      : 0
  );
  const progressPercent = $derived(
    items.length > 0 ? Math.round((answeredCount / items.length) * 100) : 0
  );
  const isSubmitted = $derived(attempt?.status === 'submitted');
  const secondsLeft = $derived(attempt?.secondsLeft ?? 0);

  function selectChoice(choiceId: string) {
    if (!currentItem || !attempt || isSubmitted) return;
    const q = currentItem.question;
    if (previewMode) {
      const current = previewAttempt.answers[q.id] ?? [];
      const next =
        q.type === 'single'
          ? [choiceId]
          : current.includes(choiceId)
            ? current.filter((id) => id !== choiceId)
            : [...current, choiceId];
      const nextAnswers = { ...previewAttempt.answers };
      if (next.length === 0) delete nextAnswers[q.id];
      else nextAnswers[q.id] = next;
      previewAttempt = { ...previewAttempt, answers: nextAnswers };
    } else {
      attemptStore.toggleAnswer(assessmentId, q.id, choiceId, q.type);
    }
    statusText = 'Saved automatically';
  }

  function toggleFlag() {
    if (!currentItem || !attempt || isSubmitted) return;
    const qId = currentItem.question.id;
    if (previewMode) {
      previewAttempt = {
        ...previewAttempt,
        flagged: {
          ...previewAttempt.flagged,
          [qId]: !previewAttempt.flagged[qId],
        },
      };
    } else {
      attemptStore.toggleFlag(assessmentId, qId);
    }
  }

  function handleSubmit() {
    if (previewMode) {
      let totalPoints = 0;
      let earnedPoints = 0;
      for (const { question } of items) {
        totalPoints += question.weight;
        const keyIds = question.choices
          .filter((c) => c.isKey)
          .map((c) => c.id)
          .sort();
        const selectedIds = [
          ...(previewAttempt.answers[question.id] ?? []),
        ].sort();
        const ok =
          keyIds.length > 0 &&
          keyIds.length === selectedIds.length &&
          keyIds.every((id, i) => id === selectedIds[i]);
        if (ok) earnedPoints += question.weight;
      }
      const scorePercent =
        totalPoints > 0 ? Math.round((earnedPoints / totalPoints) * 100) : 0;
      previewAttempt = {
        ...previewAttempt,
        status: 'submitted',
        earnedPoints,
        totalPoints,
        scorePercent,
      };
    } else {
      attemptStore.submitAttempt(assessmentId);
    }
    confirmSubmit = false;
    statusText = 'Answers submitted';
  }

  function handleRetake() {
    if (previewMode) {
      previewAttempt = {
        assessmentId,
        answers: {},
        flagged: {},
        secondsLeft: (assessment?.durationMinutes ?? 30) * 60,
        status: 'in_progress',
      };
    } else {
      void attemptStore.resetAttempt(assessmentId);
    }
    currentIndex = 0;
    confirmSubmit = false;
  }
</script>

<div class="min-h-screen bg-background text-foreground">
  <header class="sticky top-0 z-10 border-b border-border bg-surface">
    <div
      class="app-container page-shell flex min-h-14 items-center justify-between gap-3 py-2"
    >
      <div class="flex min-w-0 items-center gap-3">
        <Button type="button" variant="ghost" size="sm" onclick={onExit}>
          <ArrowLeft class="size-4" />
          <span>Back</span>
        </Button>
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            {#if course}
              <span class="hidden font-mono text-xs text-muted-foreground sm:inline">
                {course.code}
              </span>
            {/if}
            <span class="truncate text-sm font-medium text-foreground">
              {assessment?.title ?? 'Assessment'}
            </span>
          </div>
        </div>
      </div>

      <div class="flex shrink-0 items-center gap-2 sm:gap-3">
        {#if !isSubmitted}
          <div
            class="inline-flex items-center gap-1.5 rounded-full border border-border bg-muted px-3 py-1 font-mono text-sm tabular-nums {secondsLeft <=
            60
              ? 'border-destructive/40 bg-expense-muted text-destructive'
              : secondsLeft <= 300
                ? 'bg-warning-muted text-warning'
                : 'text-foreground'}"
            role="timer"
            aria-label="Time remaining"
          >
            <Clock class="size-3.5" />
            <span>{formatTimer(secondsLeft)}</span>
          </div>
        {/if}

        <Button
          type="button"
          variant="ghost"
          size="iconSm"
          aria-pressed={theme.isDark}
          aria-label={theme.isDark ? 'Switch to light mode' : 'Switch to dark mode'}
          onclick={() => theme.toggle()}
        >
          {#if theme.isDark}
            <Sun class="size-4" />
          {:else}
            <Moon class="size-4" />
          {/if}
        </Button>
      </div>
    </div>

    <div class="h-1 w-full bg-muted" aria-hidden="true">
      <div
        class="h-full bg-primary transition-all duration-150 ease-out"
        style="width: {progressPercent}%"
      ></div>
    </div>
  </header>

  <main class="app-container page-shell py-6 pb-16">
    {#if previewMode}
      <div
        class="mb-4 flex items-center justify-between gap-3 rounded-[var(--radius-chip)] border border-border bg-accent px-4 py-2.5 text-sm text-accent-foreground"
      >
        <span class="inline-flex items-center gap-2">
          <Eye class="size-4 shrink-0" />
          Preview mode — answers are temporary and will not affect student attempts.
        </span>
      </div>
    {/if}

    {#if items.length === 0}
      <div class="empty-state">
        <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
          This assessment has no questions yet.
        </p>
        <Button type="button" variant="outline" onclick={onExit}>
          Back
        </Button>
      </div>
    {:else if isSubmitted && attempt}
      {@const passed =
        attempt.passed ??
        (attempt.scorePercent ?? 0) >= (assessment?.passingScore ?? 70)}
      <div class="mx-auto flex max-w-[680px] flex-col gap-6">
        <Card>
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div>
              <Badge variant={passed ? 'success' : 'warning'}>
                {#if passed}
                  <CheckCircle2 class="size-3.5" />
                  <span>Passed</span>
                {:else}
                  <AlertTriangle class="size-3.5" />
                  <span>Below passing score</span>
                {/if}
              </Badge>
              <h1 class="mt-3">{assessment?.title}</h1>
              <p class="mt-1 text-sm text-muted-foreground">
                Passing threshold: {formatNumber(assessment?.passingScore ?? 70)}%
              </p>
            </div>

            <div class="text-right tabular-nums">
              <div class="text-3xl font-semibold text-foreground">
                {formatNumber(attempt.scorePercent ?? 0)}%
              </div>
              <div class="text-xs text-muted-foreground">
                {formatNumber(attempt.earnedPoints ?? 0)} / {formatNumber(
                  attempt.totalPoints ?? 0
                )} pts
              </div>
            </div>
          </div>

          <div class="mt-6 flex flex-wrap items-center justify-end gap-2 border-t border-divider pt-4">
            <Button type="button" variant="outline" onclick={handleRetake}>
              <RotateCcw class="size-4" />
              Retake
            </Button>
            <Button type="button" variant="default" onclick={onExit}>
              Back to assessments
            </Button>
          </div>
        </Card>

        <div class="flex flex-col gap-3">
          <h2>Answer review</h2>
          {#each items as item (item.question.id)}
            {@const q = item.question}
            {@const selectedIds = attempt.answers[q.id] ?? []}
            {@const keyIds = q.choices.filter((c) => c.isKey).map((c) => c.id)}
            {@const isCorrect =
              keyIds.length > 0 &&
              keyIds.length === selectedIds.length &&
              keyIds.every((id) => selectedIds.includes(id))}
            <Card class="p-4 sm:p-5">
              <div class="mb-2 flex items-center justify-between gap-2">
                <span class="text-xs font-medium text-muted-foreground tabular-nums">
                  Question {formatNumber(item.globalNumber)} · {item.sectionName}
                </span>
                <Badge variant={isCorrect ? 'success' : 'danger'}>
                  {#if isCorrect}
                    <CheckCircle2 class="size-3.5" />
                    <span>Correct</span>
                  {:else}
                    <XCircle class="size-3.5" />
                    <span>Incorrect</span>
                  {/if}
                </Badge>
              </div>

              <div class="mb-3 max-w-[65ch] text-sm font-medium text-foreground">
                <MarkdownMath text={q.text} />
              </div>

              <div class="flex flex-col gap-1.5 text-sm">
                {#each q.choices as ch, idx (ch.id)}
                  {@const letter = String.fromCharCode(65 + idx)}
                  {@const picked = selectedIds.includes(ch.id)}
                  <div
                    class="flex items-center justify-between gap-2 rounded-[var(--radius-chip)] border px-3 py-2 {ch.isKey
                      ? 'border-success/40 bg-success-muted text-foreground'
                      : picked
                        ? 'border-destructive/40 bg-expense-muted text-foreground'
                        : 'border-border bg-surface text-muted-foreground'}"
                  >
                    <span>
                      <strong class="font-medium">{letter}.</strong>
                      <MarkdownMath text={ch.text} inline />
                    </span>
                    <span class="shrink-0 text-xs font-medium">
                      {#if ch.isKey && picked}
                        Your answer (Key)
                      {:else if ch.isKey}
                        Correct key
                      {:else if picked}
                        Your answer
                      {/if}
                    </span>
                  </div>
                {/each}
              </div>

              {#if q.explanation.trim()}
                <div
                  class="mt-3 rounded-[var(--radius-chip)] border border-border bg-muted/60 px-3 py-2.5 text-sm"
                >
                  <div class="mb-1 text-xs font-medium text-muted-foreground">
                    Explanation
                  </div>
                  <div class="text-foreground">
                    <MarkdownMath text={q.explanation} />
                  </div>
                </div>
              {/if}
            </Card>
          {/each}
        </div>
      </div>
    {:else if currentItem && attempt}
      {@const q = currentItem.question}
      {@const selectedIds = attempt.answers[q.id] ?? []}
      {@const isFlagged = Boolean(attempt.flagged[q.id])}

      <div
        class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[260px_minmax(0,1fr)]"
      >
        <Card class="p-4 sm:p-5">
          <div class="mb-3 flex items-baseline justify-between gap-2">
            <h2>Questions</h2>
            <span class="text-xs text-muted-foreground tabular-nums">
              {formatNumber(answeredCount)} of {formatNumber(items.length)}
            </span>
          </div>

          <div class="grid grid-cols-5 gap-2">
            {#each items as item, idx (item.question.id)}
              {@const isCurrent = idx === currentIndex}
              {@const isAnswered =
                (attempt.answers[item.question.id]?.length ?? 0) > 0}
              {@const isItemFlagged = Boolean(attempt.flagged[item.question.id])}
              <button
                type="button"
                onclick={() => (currentIndex = idx)}
                aria-current={isCurrent ? 'step' : undefined}
                aria-label="Question {item.globalNumber}{isAnswered ? ', answered' : ''}{isItemFlagged ? ', flagged' : ''}"
                class="q-pill relative {isCurrent
                  ? 'q-pill-current'
                  : isAnswered
                    ? 'q-pill-answered'
                    : 'q-pill-unanswered'}"
              >
                {formatNumber(item.globalNumber)}
                {#if isItemFlagged}
                  <Flag
                    class="absolute top-1 right-1 size-2.5 fill-current"
                    aria-hidden="true"
                  />
                {/if}
              </button>
            {/each}
          </div>

          <div class="mt-4 flex flex-wrap gap-3 text-xs text-muted-foreground">
            <span class="inline-flex items-center gap-1.5">
              <span class="size-2.5 rounded-full bg-primary"></span>
              Current
            </span>
            <span class="inline-flex items-center gap-1.5">
              <span class="size-2.5 rounded-full bg-accent"></span>
              Answered
            </span>
            <span class="inline-flex items-center gap-1.5">
              <Flag class="size-3" />
              Flagged
            </span>
          </div>

          <div class="mt-5 border-t border-divider pt-4">
            {#if confirmSubmit}
              <div
                class="flex flex-col gap-3 rounded-[var(--radius-chip)] border border-border bg-muted p-3 text-sm"
              >
                <div class="flex flex-col gap-1 text-xs text-muted-foreground tabular-nums">
                  <span class="font-medium text-foreground">
                    Ready to submit?
                  </span>
                  <span>
                    {formatNumber(answeredCount)}/{formatNumber(items.length)} answered
                    {#if flaggedCount > 0}
                      · {formatNumber(flaggedCount)} flagged
                    {/if}
                  </span>
                </div>
                <div class="flex gap-2">
                  <Button
                    type="button"
                    variant="default"
                    size="sm"
                    class="flex-1"
                    onclick={handleSubmit}
                  >
                    Submit
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onclick={() => (confirmSubmit = false)}
                  >
                    Cancel
                  </Button>
                </div>
              </div>
            {:else}
              <Button
                type="button"
                variant="outline"
                class="w-full"
                onclick={() => (confirmSubmit = true)}
              >
                Review &amp; submit
              </Button>
            {/if}
          </div>
        </Card>

        <Card>
          <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-2">
              <Badge variant="secondary">{currentItem.sectionName}</Badge>
              <span class="text-xs text-muted-foreground tabular-nums">
                Question {formatNumber(currentItem.globalNumber)} of {formatNumber(
                  items.length
                )} · {formatNumber(q.weight)} pts
              </span>
            </div>

            <Button
              type="button"
              variant={isFlagged ? 'secondary' : 'ghost'}
              size="sm"
              aria-pressed={isFlagged}
              onclick={toggleFlag}
            >
              <Flag class="size-3.5" />
              <span>{isFlagged ? 'Flagged' : 'Flag'}</span>
            </Button>
          </div>

          <div class="mb-2 max-w-[65ch] text-lg leading-relaxed text-foreground">
            <MarkdownMath text={q.text} />
          </div>
          {#if q.type === 'multiple'}
            <p class="mb-5 text-xs text-muted-foreground">
              Select all that apply.
            </p>
          {:else}
            <div class="mb-5"></div>
          {/if}

          <div
            class="flex flex-col gap-2"
            role="group"
            aria-label="Answer choices"
          >
            {#each q.choices as opt, idx (opt.id)}
              {@const letter = String.fromCharCode(65 + idx)}
              {@const isSelected = selectedIds.includes(opt.id)}
              <button
                type="button"
                class="option-row {isSelected ? 'option-row-selected' : ''}"
                aria-pressed={isSelected}
                onclick={() => selectChoice(opt.id)}
              >
                <span
                  class="grid size-7 shrink-0 place-items-center border text-xs font-medium {q.type ===
                  'single'
                    ? 'rounded-full'
                    : 'rounded-[var(--radius-chip)]'} {isSelected
                    ? 'border-primary bg-primary text-primary-foreground'
                    : 'border-border bg-surface text-foreground'}"
                >
                  {#if q.type === 'multiple' && isSelected}
                    <Check class="size-3.5" />
                  {:else}
                    {letter}
                  {/if}
                </span>
                <span class="flex-1"><MarkdownMath text={opt.text} inline /></span>
              </button>
            {/each}
          </div>

          <div
            class="mt-6 flex flex-wrap items-center justify-between gap-3 border-t border-divider pt-4"
          >
            <Button
              type="button"
              variant="outline"
              disabled={currentIndex <= 0}
              onclick={() => (currentIndex = Math.max(0, currentIndex - 1))}
            >
              <ArrowLeft class="size-4" />
              Previous
            </Button>

            <span
              class="inline-flex items-center gap-1.5 text-xs text-muted-foreground"
              role="status"
            >
              <Check class="size-3.5 text-success" />
              {statusText}
            </span>

            {#if currentIndex < items.length - 1}
              <Button
                type="button"
                variant="default"
                onclick={() =>
                  (currentIndex = Math.min(items.length - 1, currentIndex + 1))}
              >
                Next
                <ArrowRight class="size-4" />
              </Button>
            {:else}
              <Button
                type="button"
                variant="default"
                onclick={() => (confirmSubmit = true)}
              >
                Review &amp; submit
              </Button>
            {/if}
          </div>
        </Card>
      </div>
    {/if}
  </main>
</div>
