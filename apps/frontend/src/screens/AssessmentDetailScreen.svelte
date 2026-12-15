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
    Sparkles,
  } from 'lucide-svelte';
  import InlineConfirm from '../components/InlineConfirm.svelte';
  import { api, getApiErrorMessage } from '../lib/api';
  import Badge from '../lib/components/ui/Badge.svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import Card from '../lib/components/ui/Card.svelte';
  import Input from '../lib/components/ui/Input.svelte';
  import Label from '../lib/components/ui/Label.svelte';
  import Modal from '../lib/components/ui/Modal.svelte';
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

  let isSectionModalOpen = $state(false);
  let newSectionName = $state('');
  let newSectionWeight = $state(0);
  let newSectionTopic = $state('');
  let newSectionTargetQuestions = $state(10);
  let isCreatingSection = $state(false);

  function openSectionModal() {
    newSectionName = `Section ${sections.length + 1}`;
    newSectionWeight = remainingWeight > 0 ? remainingWeight : 0;
    newSectionTopic = '';
    newSectionTargetQuestions = 10;
    isSectionModalOpen = true;
  }

  function closeSectionModal() {
    if (isCreatingSection) return;
    isSectionModalOpen = false;
  }

  async function handleCreateSection(e: SubmitEvent) {
    e.preventDefault();
    if (!assessment || isCreatingSection) return;
    isCreatingSection = true;
    try {
      await assessmentStore.createSection(assessment.id, {
        name: newSectionName.trim() || `Section ${sections.length + 1}`,
        weight: Number(newSectionWeight) || 0,
        topic: newSectionTopic.trim() || undefined,
        targetQuestions: Number(newSectionTargetQuestions) || 10,
      });
      isSectionModalOpen = false;
      statusMessage = 'Section added.';
    } finally {
      isCreatingSection = false;
    }
  }

  const QUESTION_TYPE_OPTIONS = [
    { value: 'single_choice', label: 'Single choice' },
    { value: 'multiple_choice', label: 'Multiple choice' },
    { value: 'short_answer', label: 'Short answer' },
    { value: 'essay', label: 'Essay' },
  ] as const;

  let isAiModalOpen = $state(false);
  let isGenerating = $state(false);
  let aiError = $state('');

  let aiCourseId = $state('');
  let aiTitle = $state('');
  let aiTopic = $state('');
  let aiDescription = $state('');
  let aiSectionTitle = $state('Bagian A');
  let aiNumQuestions = $state(5);
  let aiDifficulty = $state('medium');
  let aiLanguage = $state('id');
  let aiPoints = $state(1);
  let aiTimeLimitMinutes = $state(30);
  let aiQuestionTypes = $state<string[]>(['single_choice', 'multiple_choice']);
  let aiSourceText = $state('');
  let aiRagQuery = $state('');
  let aiInstructions = $state('');

  function openAiModal(sec?: {
    name: string;
    topic?: string;
    targetQuestions?: number;
  }) {
    if (!assessment || sections.length === 0) return;
    const targetSec = sec ?? sections[0];
    aiCourseId = assessment.courseId || (courseStore.courses[0]?.id ?? '');
    aiTitle = assessment.title || '';
    aiDescription = assessment.description || '';
    aiTimeLimitMinutes = assessment.durationMinutes || 30;
    aiSectionTitle = targetSec?.name || 'Bagian A';
    aiTopic = targetSec?.topic || '';
    aiNumQuestions = targetSec?.targetQuestions || 5;
    aiError = '';
    isAiModalOpen = true;
  }

  function closeAiModal() {
    if (isGenerating) return;
    isAiModalOpen = false;
  }

  function toggleQuestionType(type: string) {
    if (aiQuestionTypes.includes(type)) {
      aiQuestionTypes = aiQuestionTypes.filter((t) => t !== type);
    } else {
      aiQuestionTypes = [...aiQuestionTypes, type];
    }
  }

  async function handleGenerateAi(e: SubmitEvent) {
    e.preventDefault();
    if (isGenerating) return;
    if (aiQuestionTypes.length === 0) {
      aiError = 'Select at least one question type.';
      return;
    }

    isGenerating = true;
    aiError = '';
    try {
      const res = await api.assessments.generateCreate({
        course_id: aiCourseId || undefined,
        title: aiTitle.trim() || undefined,
        topic: aiTopic.trim() || undefined,
        description: aiDescription.trim() || undefined,
        section_title: aiSectionTitle.trim() || undefined,
        num_questions: Number(aiNumQuestions) || 5,
        difficulty: aiDifficulty || undefined,
        language: aiLanguage || undefined,
        points: Number(aiPoints) || 1,
        time_limit_minutes: Number(aiTimeLimitMinutes) || 30,
        question_types: aiQuestionTypes,
        source_text: aiSourceText.trim() || undefined,
        rag_query: aiRagQuery.trim() || undefined,
        instructions: aiInstructions.trim() || undefined,
      });

      await assessmentStore.loadAssessments();
      const createdId = res.data.assessment?.id;
      if (createdId) {
        await ensureAssessmentTree(createdId);
      }
      isAiModalOpen = false;
      statusMessage = 'Assessment & questions generated with AI.';
    } catch (err) {
      aiError = getApiErrorMessage(err, 'Failed to generate assessment.');
    } finally {
      isGenerating = false;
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
          disabled={sections.length === 0}
          title={sections.length === 0
            ? 'Create a section first to generate questions with AI'
            : 'Generate questions with AI'}
          onclick={() => openAiModal()}
        >
          <Sparkles class="size-3.5" />
          Generate with AI
        </Button>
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
                  const nextTitle = e.currentTarget.value;
                  if (nextTitle.trim().length > 0) {
                    void assessmentStore.updateAssessment(assessment.id, {
                      title: nextTitle,
                    });
                  }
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

                <div class="min-w-0">
                  <div class="truncate text-sm font-medium text-foreground">
                    {sec.name}
                  </div>
                </div>

                <div class="text-right text-sm font-medium text-muted-foreground tabular-nums">
                  {formatNumber(sec.weight)}%
                </div>

                <div class="flex items-center gap-1.5">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    title="Generate questions with AI for this section"
                    onclick={() => openAiModal(sec)}
                  >
                    <Sparkles class="size-3.5" />
                    AI
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onclick={() => onOpenQuestions(assessment.id, sec.id)}
                  >
                    <span class="tabular-nums">{formatNumber(secQCount)} Qs</span>
                    <ArrowRight class="size-3.5" />
                  </Button>
                </div>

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
          onclick={openSectionModal}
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

<Modal
  open={isSectionModalOpen}
  title="Add Section"
  description="Create a new section for this assessment."
  onClose={closeSectionModal}
>
  <form class="flex flex-col gap-4" onsubmit={handleCreateSection}>
    <div>
      <Label for="new-sec-name">Section name</Label>
      <Input
        id="new-sec-name"
        type="text"
        placeholder="e.g. TWK – Tes Wawasan Kebangsaan"
        bind:value={newSectionName}
        disabled={isCreatingSection}
      />
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
      <div>
        <Label for="new-sec-weight">Weight (%)</Label>
        <Input
          id="new-sec-weight"
          type="number"
          min={0}
          max={100}
          class="tabular-nums"
          bind:value={newSectionWeight}
          disabled={isCreatingSection}
        />
      </div>
      <div>
        <Label for="new-sec-questions">Target questions</Label>
        <Input
          id="new-sec-questions"
          type="number"
          min={1}
          max={100}
          class="tabular-nums"
          bind:value={newSectionTargetQuestions}
          disabled={isCreatingSection}
        />
      </div>
    </div>

    <div>
      <Label for="new-sec-topic">Topic (optional)</Label>
      <Input
        id="new-sec-topic"
        type="text"
        placeholder="e.g. Pancasila, UUD 1945, NKRI, Integritas"
        bind:value={newSectionTopic}
        disabled={isCreatingSection}
      />
    </div>

    <div class="flex justify-end gap-2 border-t border-divider pt-3">
      <Button
        type="button"
        variant="ghost"
        onclick={closeSectionModal}
        disabled={isCreatingSection}
      >
        Cancel
      </Button>
      <Button type="submit" variant="default" disabled={isCreatingSection}>
        <Plus class="size-4" />
        {isCreatingSection ? 'Adding...' : 'Add section'}
      </Button>
    </div>
  </form>
</Modal>

<Modal
  open={isAiModalOpen}
  title="Generate Assessment with AI"
  description="Create an assessment and generate questions automatically using AI."
  onClose={closeAiModal}
>
  <form class="flex flex-col gap-4" onsubmit={handleGenerateAi}>
    <div>
      <Label for="ai-course">Course</Label>
      <Select id="ai-course" bind:value={aiCourseId} disabled={isGenerating}>
        {#each courseStore.courses as c (c.id)}
          <option value={c.id}>{c.code} · {c.name}</option>
        {/each}
      </Select>
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
      <div>
        <Label for="ai-title">Title</Label>
        <Input
          id="ai-title"
          type="text"
          placeholder="e.g. Kuis Aljabar Linear"
          bind:value={aiTitle}
          disabled={isGenerating}
        />
      </div>
      <div>
        <Label for="ai-topic">Topic</Label>
        <Input
          id="ai-topic"
          type="text"
          placeholder="e.g. Operasi matriks dan determinan"
          bind:value={aiTopic}
          disabled={isGenerating}
        />
      </div>
    </div>

    <div>
      <Label for="ai-description">Description</Label>
      <Textarea
        id="ai-description"
        rows={2}
        placeholder="e.g. Kuis otomatis dari Modul 1"
        bind:value={aiDescription}
        disabled={isGenerating}
      />
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
      <div>
        <Label for="ai-section-title">Section title</Label>
        <Input
          id="ai-section-title"
          type="text"
          placeholder="Bagian A"
          bind:value={aiSectionTitle}
          disabled={isGenerating}
        />
      </div>
      <div>
        <Label for="ai-num-questions">Number of questions</Label>
        <Input
          id="ai-num-questions"
          type="number"
          min={1}
          max={50}
          bind:value={aiNumQuestions}
          disabled={isGenerating}
        />
      </div>
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
      <div>
        <Label for="ai-difficulty">Difficulty</Label>
        <Select
          id="ai-difficulty"
          bind:value={aiDifficulty}
          disabled={isGenerating}
        >
          <option value="easy">Easy</option>
          <option value="medium">Medium</option>
          <option value="hard">Hard</option>
        </Select>
      </div>
      <div>
        <Label for="ai-language">Language</Label>
        <Select
          id="ai-language"
          bind:value={aiLanguage}
          disabled={isGenerating}
        >
          <option value="id">Indonesian (id)</option>
          <option value="en">English (en)</option>
        </Select>
      </div>
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
      <div>
        <Label for="ai-points">Points per question</Label>
        <Input
          id="ai-points"
          type="number"
          min={1}
          bind:value={aiPoints}
          disabled={isGenerating}
        />
      </div>
      <div>
        <Label for="ai-time-limit">Time limit (minutes)</Label>
        <Input
          id="ai-time-limit"
          type="number"
          min={1}
          bind:value={aiTimeLimitMinutes}
          disabled={isGenerating}
        />
      </div>
    </div>

    <div>
      <Label>Question types</Label>
      <div class="mt-1.5 grid grid-cols-2 gap-2">
        {#each QUESTION_TYPE_OPTIONS as opt (opt.value)}
          <label
            class="flex cursor-pointer items-center gap-2 rounded-[var(--radius-input)] border border-border px-3 py-2 text-sm"
          >
            <input
              type="checkbox"
              checked={aiQuestionTypes.includes(opt.value)}
              onchange={() => toggleQuestionType(opt.value)}
              disabled={isGenerating}
            />
            <span>{opt.label}</span>
          </label>
        {/each}
      </div>
    </div>

    <div>
      <Label for="ai-rag-query">RAG query (optional)</Label>
      <Input
        id="ai-rag-query"
        type="text"
        placeholder="e.g. matriks identitas dan determinan"
        bind:value={aiRagQuery}
        disabled={isGenerating}
      />
    </div>

    <div>
      <Label for="ai-source-text">Source text (optional)</Label>
      <Textarea
        id="ai-source-text"
        rows={3}
        placeholder="Paste reference material here..."
        bind:value={aiSourceText}
        disabled={isGenerating}
      />
    </div>

    <div>
      <Label for="ai-instructions">Instructions (optional)</Label>
      <Textarea
        id="ai-instructions"
        rows={2}
        placeholder="Additional instructions for AI..."
        bind:value={aiInstructions}
        disabled={isGenerating}
      />
    </div>

    {#if aiError}
      <p class="text-sm text-destructive" role="alert">{aiError}</p>
    {/if}

    <div class="flex justify-end gap-2 border-t border-divider pt-3">
      <Button
        type="button"
        variant="ghost"
        onclick={closeAiModal}
        disabled={isGenerating}
      >
        Cancel
      </Button>
      <Button type="submit" variant="default" disabled={isGenerating}>
        <Sparkles class="size-4" />
        {isGenerating ? 'Generating...' : 'Generate'}
      </Button>
    </div>
  </form>
</Modal>
