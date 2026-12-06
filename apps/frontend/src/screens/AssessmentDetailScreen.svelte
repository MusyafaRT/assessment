<script lang="ts">
  import {
    AlertTriangle,
    ArrowLeft,
    ArrowRight,
    CheckCircle2,
    ChevronDown,
    ChevronUp,
    Eye,
    FileEdit,
    Plus,
  } from 'lucide-svelte';
  import InlineConfirm from '../components/InlineConfirm.svelte';
  import Badge from '../lib/components/ui/Badge.svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import Card from '../lib/components/ui/Card.svelte';
  import Input from '../lib/components/ui/Input.svelte';
  import Label from '../lib/components/ui/Label.svelte';
  import Select from '../lib/components/ui/Select.svelte';
  import Textarea from '../lib/components/ui/Textarea.svelte';
  import {
    assessmentStore,
    courseStore,
    deleteAssessmentCascade,
    deleteSectionCascade,
    ensureAssessmentTree,
    questionStore,
  } from '../stores';
  import { formatNumber } from '../types';

  interface Props {
    assessmentId: string;
    onBack: () => void;
    onOpenQuestions: (assessmentId: string, sectionId: string) => void;
    onPreviewWorksheet: (assessmentId: string) => void;
  }

  let { assessmentId, onBack, onOpenQuestions, onPreviewWorksheet }: Props =
    $props();

  let statusMessage = $state('');
  let publishError = $state('');

  const assessment = $derived(assessmentStore.getAssessment(assessmentId));

  $effect(() => {
    if (assessmentId) {
      void ensureAssessmentTree(assessmentId);
    }
  });
  const sections = $derived(
    assessment ? assessmentStore.getSectionsByAssessment(assessment.id) : []
  );

  const totalWeight = $derived(
    sections.reduce((sum, s) => sum + (Number(s.weight) || 0), 0)
  );
  const remainingWeight = $derived(100 - totalWeight);
  const isWeightValid = $derived(totalWeight === 100);

  function handleDelete() {
    if (!assessment) return;
    void deleteAssessmentCascade(assessment.id);
    onBack();
  }

  async function handleTogglePublish() {
    if (!assessment) return;
    const res = await assessmentStore.togglePublishAssessment(assessment.id);
    if (!res.ok) {
      publishError = res.error ?? 'Unable to publish assessment.';
      statusMessage = '';
    } else {
      publishError = '';
      statusMessage =
        assessment.status === 'Published'
          ? 'Created new draft version.'
          : 'Assessment published.';
    }
  }
</script>

<section aria-labelledby="h-ad" class="mx-auto max-w-[840px]">
  <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
    <Button type="button" variant="ghost" size="sm" onclick={onBack}>
      <ArrowLeft class="size-4" />
      Back to assessments
    </Button>

    {#if assessment}
      <div class="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="outline"
          size="sm"
          onclick={() => onPreviewWorksheet(assessment.id)}
        >
          <Eye class="size-3.5" />
          Preview
        </Button>
        <Button
          type="button"
          variant={assessment.status === 'Published' ? 'outline' : 'default'}
          size="sm"
          onclick={handleTogglePublish}
        >
          {assessment.status === 'Published' ? 'Move to draft' : 'Publish'}
        </Button>
      </div>
    {/if}
  </div>

  {#if !assessment}
    <div class="empty-state">
      <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
        Assessment not found.
      </p>
      <Button type="button" variant="outline" onclick={onBack}>
        Back to assessments
      </Button>
    </div>
  {:else}
    <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
      <h1 id="h-ad">{assessment.title || 'Untitled assessment'}</h1>
      <Badge variant={assessment.status === 'Published' ? 'success' : 'warning'}>
        {#if assessment.status === 'Published'}
          <CheckCircle2 class="size-3.5" />
        {:else}
          <FileEdit class="size-3.5" />
        {/if}
        <span>{assessment.status}</span>
      </Badge>
    </div>

    {#if publishError}
      <div
        class="mb-5 flex items-center gap-2 rounded-[var(--radius-chip)] border border-destructive/40 bg-expense-muted px-3 py-2.5 text-sm text-destructive"
        role="alert"
      >
        <AlertTriangle class="size-4 shrink-0" />
        <span>{publishError}</span>
      </div>
    {/if}

    <div class="flex flex-col gap-6">
      <Card>
        <h2 class="mb-4">Settings</h2>
        <div class="flex flex-col gap-4">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <Label for="ad-course">Course</Label>
              <Select
                id="ad-course"
                value={assessment.courseId}
                onchange={(e) =>
                  assessmentStore.updateAssessment(assessment.id, {
                    courseId: e.currentTarget.value,
                  })}
              >
                {#each courseStore.courses as c (c.id)}
                  <option value={c.id}>{c.code} · {c.name}</option>
                {/each}
              </Select>
            </div>
            <div>
              <Label for="ad-title">Title</Label>
              <Input
                type="text"
                id="ad-title"
                value={assessment.title}
                oninput={(e) => {
                  publishError = '';
                  assessmentStore.updateAssessment(assessment.id, {
                    title: e.currentTarget.value,
                  });
                }}
              />
            </div>
          </div>

          <div>
            <Label for="ad-desc">Description</Label>
            <Textarea
              id="ad-desc"
              placeholder="Brief instructions or topics covered..."
              value={assessment.description}
              oninput={(e) =>
                assessmentStore.updateAssessment(assessment.id, {
                  description: e.currentTarget.value,
                })}
            />
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <Label for="ad-dur">Duration (minutes)</Label>
              <Input
                type="number"
                id="ad-dur"
                class="tabular-nums"
                value={assessment.durationMinutes}
                oninput={(e) =>
                  assessmentStore.updateAssessment(assessment.id, {
                    durationMinutes: Math.max(
                      1,
                      Number(e.currentTarget.value) || 0
                    ),
                  })}
              />
            </div>
            <div>
              <Label for="ad-pass">Passing score (%)</Label>
              <Input
                type="number"
                id="ad-pass"
                class="tabular-nums"
                value={assessment.passingScore}
                oninput={(e) =>
                  assessmentStore.updateAssessment(assessment.id, {
                    passingScore: Math.min(
                      100,
                      Math.max(0, Number(e.currentTarget.value) || 0)
                    ),
                  })}
              />
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <Label for="ad-open">Opens at</Label>
              <Input
                type="datetime-local"
                id="ad-open"
                value={assessment.openAt}
                oninput={(e) =>
                  assessmentStore.updateAssessment(assessment.id, {
                    openAt: e.currentTarget.value,
                  })}
              />
            </div>
            <div>
              <Label for="ad-close">Closes at</Label>
              <Input
                type="datetime-local"
                id="ad-close"
                value={assessment.closeAt}
                oninput={(e) =>
                  assessmentStore.updateAssessment(assessment.id, {
                    closeAt: e.currentTarget.value,
                  })}
              />
            </div>
          </div>
        </div>
      </Card>

      <Card>
        <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
          <h2>Sections</h2>
          <Badge variant={isWeightValid ? 'success' : 'danger'}>
            {#if isWeightValid}
              <CheckCircle2 class="size-3.5" />
            {:else}
              <AlertTriangle class="size-3.5" />
            {/if}
            <span class="tabular-nums">
              Total weight: {formatNumber(totalWeight)}%
              {#if !isWeightValid}
                {remainingWeight > 0
                  ? `(${formatNumber(remainingWeight)}% left)`
                  : `(${formatNumber(Math.abs(remainingWeight))}% over)`}
              {/if}
            </span>
          </Badge>
        </div>

        {#if sections.length === 0}
          <div class="empty-state py-6">
            <p class="text-sm text-muted-foreground">
              No sections yet. Add a section to organize questions.
            </p>
          </div>
        {:else}
          <div class="flex flex-col gap-2">
            {#each sections as sec, idx (sec.id)}
              {@const secQCount = questionStore.getQuestionsBySection(sec.id).length}
              <div
                class="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-2.5 rounded-[var(--radius-chip)] border border-border bg-background p-3 sm:grid-cols-[auto_minmax(0,1fr)_88px_auto_auto]"
              >
                <span
                  class="grid size-7 place-items-center rounded-full bg-muted text-xs font-medium text-foreground tabular-nums"
                >
                  {formatNumber(idx + 1)}
                </span>

                <Input
                  type="text"
                  aria-label="Section name"
                  placeholder="Section name"
                  value={sec.name}
                  oninput={(e) =>
                    assessmentStore.updateSection(sec.id, {
                      name: e.currentTarget.value,
                    })}
                />

                <Input
                  type="number"
                  aria-label="Weight percentage"
                  placeholder="%"
                  class="tabular-nums"
                  value={sec.weight}
                  oninput={(e) =>
                    assessmentStore.updateSection(sec.id, {
                      weight: Number(e.currentTarget.value) || 0,
                    })}
                />

                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onclick={() => onOpenQuestions(assessment.id, sec.id)}
                >
                  <span class="tabular-nums">{formatNumber(secQCount)} Qs</span>
                  <ArrowRight class="size-3.5" />
                </Button>

                <div class="flex items-center justify-end gap-1">
                  <Button
                    type="button"
                    variant="ghost"
                    size="iconSm"
                    disabled={idx === 0}
                    aria-label="Move section up"
                    onclick={() =>
                      assessmentStore.moveSection(assessment.id, sec.id, 'up')}
                  >
                    <ChevronUp class="size-4" />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="iconSm"
                    disabled={idx === sections.length - 1}
                    aria-label="Move section down"
                    onclick={() =>
                      assessmentStore.moveSection(assessment.id, sec.id, 'down')}
                  >
                    <ChevronDown class="size-4" />
                  </Button>
                  <InlineConfirm
                    label="Delete"
                    small
                    onConfirm={() => void deleteSectionCascade(sec.id)}
                  />
                </div>
              </div>
            {/each}
          </div>
        {/if}

        <Button
          type="button"
          variant="outline"
          size="sm"
          class="mt-3"
          onclick={() => assessmentStore.createSection(assessment.id)}
        >
          <Plus class="size-3.5" />
          Add section
        </Button>
      </Card>

      {#if statusMessage}
        <p
          class="inline-flex items-center gap-1.5 text-sm text-success"
          role="status"
        >
          <CheckCircle2 class="size-4" />
          {statusMessage}
        </p>
      {/if}

      <div class="flex flex-wrap items-center justify-between gap-3">
        <InlineConfirm label="Delete assessment" onConfirm={handleDelete} />
        <Button
          type="button"
          variant="default"
          disabled={!isWeightValid}
          onclick={() =>
            (statusMessage = 'Assessment settings and sections saved.')}
        >
          Save changes
        </Button>
      </div>
    </div>
  {/if}
</section>
