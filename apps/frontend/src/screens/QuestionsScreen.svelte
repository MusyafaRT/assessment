<script lang="ts">
  import {
    AlertCircle,
    ArrowRight,
    CheckCircle2,
    Plus,
    Search,
    Sparkles,
  } from 'lucide-svelte';
  import InlineConfirm from '../components/InlineConfirm.svelte';
  import MarkdownMath from '../components/MarkdownMath.svelte';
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
    ensureAllQuestionsLoaded,
    ensureAssessmentTree,
    questionStore,
  } from '../stores';
  import { formatNumber } from '../types';

  interface Props {
    assessmentFilterId: string;
    sectionFilterId: string;
    onChangeAssessmentFilter: (assessmentId: string) => void;
    onChangeSectionFilter: (sectionId: string) => void;
    onOpenDetail: (questionId: string) => void;
  }

  let {
    assessmentFilterId,
    sectionFilterId,
    onChangeAssessmentFilter,
    onChangeSectionFilter,
    onOpenDetail,
  }: Props = $props();

  let searchQuery = $state('');
  let statusMessage = $state('');

  const availableSections = $derived(
    assessmentFilterId !== 'all'
      ? assessmentStore.getSectionsByAssessment(assessmentFilterId)
      : []
  );

  const filteredQuestions = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    return questionStore.questions
      .map((question) => {
        const section = assessmentStore.getSection(question.sectionId);
        const assessment = section
          ? assessmentStore.getAssessment(section.assessmentId)
          : undefined;
        const course = assessment
          ? courseStore.getCourse(assessment.courseId)
          : undefined;
        return { question, section, assessment, course };
      })
      .filter(({ question, section, assessment }) => {
        if (
          assessmentFilterId !== 'all' &&
          assessment?.id !== assessmentFilterId
        ) {
          return false;
        }
        if (sectionFilterId !== 'all' && section?.id !== sectionFilterId) {
          return false;
        }
        if (!q) return true;
        return (
          question.text.toLowerCase().includes(q) ||
          (section?.name.toLowerCase().includes(q) ?? false) ||
          (assessment?.title.toLowerCase().includes(q) ?? false)
        );
      });
  });

  $effect(() => {
    void ensureAllQuestionsLoaded();
  });

  async function handleAddQuestion() {
    let targetSectionId: string;
    if (sectionFilterId !== 'all') {
      targetSectionId = sectionFilterId;
    } else if (assessmentFilterId !== 'all') {
      targetSectionId =
        assessmentStore.getSectionsByAssessment(assessmentFilterId)[0]?.id ?? '';
    } else {
      targetSectionId = assessmentStore.sections[0]?.id ?? '';
    }
    if (!targetSectionId) return;
    const created = await questionStore.createQuestion(targetSectionId);
    if (created) {
      onOpenDetail(created.id);
    }
  }

  function handleDelete(id: string) {
    questionStore.deleteQuestion(id);
    statusMessage = 'Question deleted.';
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

  let aiAssessmentId = $state('');
  let aiSectionId = $state('');
  let aiTopic = $state('');
  let aiNumQuestions = $state(5);
  let aiDifficulty = $state('medium');
  let aiLanguage = $state('id');
  let aiPoints = $state(1);
  let aiQuestionTypes = $state<string[]>(['single_choice', 'multiple_choice']);
  let aiSourceText = $state('');
  let aiRagQuery = $state('');
  let aiInstructions = $state('');

  const aiSelectedAssessment = $derived(
    aiAssessmentId ? assessmentStore.getAssessment(aiAssessmentId) : undefined
  );
  const aiSections = $derived(
    aiAssessmentId
      ? assessmentStore.getSectionsByAssessment(aiAssessmentId)
      : []
  );
  const aiSelectedSection = $derived(
    aiSectionId ? assessmentStore.getSection(aiSectionId) : undefined
  );

  function openAiModal() {
    const targetAssessmentId =
      assessmentFilterId !== 'all'
        ? assessmentFilterId
        : (assessmentStore.assessments[0]?.id ?? '');
    aiAssessmentId = targetAssessmentId;
    const secs = targetAssessmentId
      ? assessmentStore.getSectionsByAssessment(targetAssessmentId)
      : [];
    aiSectionId =
      sectionFilterId !== 'all' && secs.some((s) => s.id === sectionFilterId)
        ? sectionFilterId
        : (secs[0]?.id ?? '');
    const selectedSec = secs.find((s) => s.id === aiSectionId);
    aiTopic = selectedSec?.topic || '';
    aiNumQuestions = selectedSec?.targetQuestions || 5;
    aiError = '';
    isAiModalOpen = true;
  }

  function closeAiModal() {
    if (isGenerating) return;
    isAiModalOpen = false;
  }

  function handleAiAssessmentChange(nextAssessmentId: string) {
    aiAssessmentId = nextAssessmentId;
    const secs = nextAssessmentId
      ? assessmentStore.getSectionsByAssessment(nextAssessmentId)
      : [];
    aiSectionId = secs[0]?.id ?? '';
    const selectedSec = secs[0];
    aiTopic = selectedSec?.topic || '';
    aiNumQuestions = selectedSec?.targetQuestions || 5;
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
    if (!aiSelectedAssessment || !aiSelectedSection) {
      aiError = 'Select an assessment and section first.';
      return;
    }
    if (aiQuestionTypes.length === 0) {
      aiError = 'Select at least one question type.';
      return;
    }

    isGenerating = true;
    aiError = '';
    try {
      const res = await api.assessments.generateCreate({
        assessment_id: aiSelectedAssessment.id,
        section_id: aiSelectedSection.id,
        course_id: aiSelectedAssessment.courseId || undefined,
        title: aiSelectedAssessment.title || undefined,
        description: aiSelectedAssessment.description || undefined,
        time_limit_minutes: aiSelectedAssessment.durationMinutes || 30,
        section_title: aiSelectedSection.name || undefined,
        topic: aiTopic.trim() || undefined,
        num_questions: Number(aiNumQuestions) || 5,
        difficulty: aiDifficulty || undefined,
        language: aiLanguage || undefined,
        points: Number(aiPoints) || 1,
        question_types: aiQuestionTypes,
        source_text: aiSourceText.trim() || undefined,
        rag_query: aiRagQuery.trim() || undefined,
        instructions: aiInstructions.trim() || undefined,
      });

      await assessmentStore.loadAssessments();
      const createdId = res.data.assessment?.id ?? aiSelectedAssessment.id;
      if (createdId) {
        await ensureAssessmentTree(createdId);
      }
      await ensureAllQuestionsLoaded();
      isAiModalOpen = false;
      statusMessage = 'Questions generated with AI.';
    } catch (err) {
      aiError = getApiErrorMessage(err, 'Failed to generate questions.');
    } finally {
      isGenerating = false;
    }
  }
</script>

<section aria-labelledby="h-ch">
  <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
    <div>
      <h1 id="h-ch">Questions</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Browse questions across assessments and open any row to edit choices and keys.
      </p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Button
        type="button"
        variant="outline"
        disabled={assessmentStore.sections.length === 0}
        title={assessmentStore.sections.length === 0
          ? 'Create an assessment section first'
          : 'Generate questions with AI'}
        onclick={openAiModal}
      >
        <Sparkles class="size-4" />
        Generate with AI
      </Button>
      <Button
        type="button"
        variant="default"
        disabled={assessmentStore.sections.length === 0}
        onclick={handleAddQuestion}
      >
        <Plus class="size-4" />
        New question
      </Button>
    </div>
  </div>

  <div class="flex flex-col gap-4">
    <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
      <div class="relative">
        <Search
          class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          type="text"
          aria-label="Search questions"
          placeholder="Search question text"
          class="pl-9"
          bind:value={searchQuery}
        />
      </div>

      <Select
        aria-label="Filter by assessment"
        value={assessmentFilterId}
        onchange={(e) => {
          onChangeAssessmentFilter(e.currentTarget.value);
          onChangeSectionFilter('all');
        }}
      >
        <option value="all">All assessments</option>
        {#each assessmentStore.assessments as a (a.id)}
          {@const c = courseStore.getCourse(a.courseId)}
          <option value={a.id}>{c ? `${c.code} · ` : ''}{a.title}</option>
        {/each}
      </Select>

      <Select
        aria-label="Filter by section"
        value={sectionFilterId}
        disabled={assessmentFilterId === 'all' || availableSections.length === 0}
        onchange={(e) => onChangeSectionFilter(e.currentTarget.value)}
      >
        <option value="all">All sections</option>
        {#each availableSections as sec (sec.id)}
          <option value={sec.id}>{sec.name || 'Untitled section'}</option>
        {/each}
      </Select>
    </div>

    {#if questionStore.questions.length === 0}
      <div class="empty-state">
        <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
          No questions yet. Create your first question to start adding choices.
        </p>
        <Button
          type="button"
          variant="default"
          disabled={assessmentStore.sections.length === 0}
          onclick={handleAddQuestion}
        >
          <Plus class="size-4" />
          New question
        </Button>
      </div>
    {:else if filteredQuestions.length === 0}
      <div class="empty-state">
        <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
          No questions match your current filters.
        </p>
        <Button
          type="button"
          variant="outline"
          onclick={() => {
            searchQuery = '';
            onChangeAssessmentFilter('all');
            onChangeSectionFilter('all');
          }}
        >
          Reset filters
        </Button>
      </div>
    {:else}
      <!-- Mobile cards -->
      <div class="flex flex-col gap-3 sm:hidden">
        {#each filteredQuestions as { question, section, assessment, course }, idx (question.id)}
          {@const hasKey = question.choices.some((c) => c.isKey)}
          <Card class="p-4">
            <div class="flex items-start justify-between gap-2">
              <span class="text-xs font-medium text-muted-foreground tabular-nums">
                Q{formatNumber(idx + 1)} · {course ? `${course.code} ` : ''}{assessment?.title ?? ''}
              </span>
              <Badge variant={hasKey ? 'success' : 'danger'}>
                {#if hasKey}
                  <CheckCircle2 class="size-3" />
                  <span>Key set</span>
                {:else}
                  <AlertCircle class="size-3" />
                  <span>No key</span>
                {/if}
              </Badge>
            </div>

            <p class="mt-2 line-clamp-2 text-sm font-medium text-foreground">
              <MarkdownMath
                text={question.text.trim() || 'Untitled question'}
                inline
              />
            </p>
            <p class="mt-1 text-xs text-muted-foreground tabular-nums">
              {section?.name || 'Untitled section'} · {formatNumber(question.choices.length)} choices · {formatNumber(question.weight)} pts
            </p>

            <div
              class="mt-4 flex items-center justify-between gap-2 border-t border-divider pt-3"
            >
              <Button
                type="button"
                variant="outline"
                size="sm"
                onclick={() => onOpenDetail(question.id)}
              >
                Edit
                <ArrowRight class="size-3.5" />
              </Button>
              <InlineConfirm
                label="Delete"
                small
                onConfirm={() => handleDelete(question.id)}
              />
            </div>
          </Card>
        {/each}
      </div>

      <!-- Desktop table -->
      <div class="table-shell hidden sm:block">
        <table class="w-full border-collapse text-sm">
          <thead>
            <tr class="border-b border-border bg-muted/40">
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                #
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Question
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Type
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Choices
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Weight
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Key
              </th>
              <th
                class="px-4 py-3 text-right text-xs font-medium text-muted-foreground"
              >
                <span class="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {#each filteredQuestions as { question, section, assessment, course }, idx (question.id)}
              {@const hasKey = question.choices.some((c) => c.isKey)}
              <tr
                class="border-b border-divider transition-colors duration-150 ease-out last:border-b-0 hover:bg-muted/50"
              >
                <td class="px-4 py-3 align-middle text-xs text-muted-foreground tabular-nums">
                  {formatNumber(idx + 1)}
                </td>
                <td class="max-w-[380px] px-4 py-3 align-middle">
                  <div class="truncate font-medium text-foreground">
                    <MarkdownMath
                text={question.text.trim() || 'Untitled question'}
                inline
              />
                  </div>
                  <div class="mt-0.5 truncate text-xs text-muted-foreground">
                    {course ? `${course.code} · ` : ''}{assessment?.title ?? ''} · {section?.name || 'Untitled section'}
                  </div>
                </td>
                <td class="px-4 py-3 align-middle">
                  <Badge variant="secondary">
                    {question.type === 'single' ? 'Single' : 'Multiple'}
                  </Badge>
                </td>
                <td class="px-4 py-3 align-middle tabular-nums text-foreground">
                  {formatNumber(question.choices.length)}
                </td>
                <td class="px-4 py-3 align-middle tabular-nums text-muted-foreground">
                  {formatNumber(question.weight)} pts
                </td>
                <td class="px-4 py-3 align-middle">
                  <Badge variant={hasKey ? 'success' : 'danger'}>
                    {#if hasKey}
                      <CheckCircle2 class="size-3" />
                      <span>Key set</span>
                    {:else}
                      <AlertCircle class="size-3" />
                      <span>No key</span>
                    {/if}
                  </Badge>
                </td>
                <td
                  class="px-4 py-3 text-right align-middle whitespace-nowrap"
                >
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onclick={() => onOpenDetail(question.id)}
                  >
                    Edit
                  </Button>
                  <InlineConfirm
                    label="Delete"
                    small
                    onConfirm={() => handleDelete(question.id)}
                  />
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}

    {#if statusMessage}
      <p
        class="inline-flex items-center gap-1.5 text-sm text-success"
        role="status"
      >
        <CheckCircle2 class="size-4" />
        {statusMessage}
      </p>
    {/if}
  </div>
</section>

<Modal
  open={isAiModalOpen}
  title="Generate Questions with AI"
  description="Generate questions automatically using assessment & section details."
  onClose={closeAiModal}
>
  <form class="flex flex-col gap-4" onsubmit={handleGenerateAi}>
    <div class="grid gap-3 sm:grid-cols-2">
      <div>
        <Label for="ai-assessment">Assessment</Label>
        <Select
          id="ai-assessment"
          value={aiAssessmentId}
          onchange={(e) => handleAiAssessmentChange(e.currentTarget.value)}
          disabled={isGenerating}
        >
          {#each assessmentStore.assessments as a (a.id)}
            <option value={a.id}>{a.title}</option>
          {/each}
        </Select>
      </div>
      <div>
        <Label for="ai-section">Section</Label>
        <Select
          id="ai-section"
          bind:value={aiSectionId}
          disabled={isGenerating || aiSections.length === 0}
        >
          {#each aiSections as s (s.id)}
            <option value={s.id}>{s.name}</option>
          {/each}
        </Select>
      </div>
    </div>

    {#if aiSelectedAssessment}
      <div
        class="rounded-[var(--radius-chip)] border border-border bg-muted/40 px-3 py-2 text-xs text-muted-foreground"
      >
        <div>
          <span class="font-medium text-foreground">Course:</span>
          {courseStore.getCourse(aiSelectedAssessment.courseId)?.code ?? '-'} ·
          {courseStore.getCourse(aiSelectedAssessment.courseId)?.name ?? '-'}
        </div>
        <div>
          <span class="font-medium text-foreground">Duration:</span>
          {aiSelectedAssessment.durationMinutes} min
        </div>
      </div>
    {/if}

    <div>
      <Label for="ai-topic">Topic</Label>
      <Input
        id="ai-topic"
        type="text"
        placeholder="e.g. Tes Wawasan Kebangsaan (Pancasila, UUD 1945)"
        bind:value={aiTopic}
        disabled={isGenerating}
      />
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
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
        placeholder="e.g. kisi-kisi SKD CPNS TWK Pancasila"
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
      <Button
        type="submit"
        variant="default"
        disabled={isGenerating || !aiSelectedAssessment || !aiSelectedSection}
      >
        <Sparkles class="size-4" />
        {isGenerating ? 'Generating...' : 'Generate'}
      </Button>
    </div>
  </form>
</Modal>
