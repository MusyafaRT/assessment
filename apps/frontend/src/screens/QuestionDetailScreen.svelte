<script lang="ts">
  import {
    AlertCircle,
    ArrowLeft,
    Check,
    CheckCircle2,
    Plus,
  } from 'lucide-svelte';
  import InlineConfirm from '../components/InlineConfirm.svelte';
  import MarkdownMath from '../components/MarkdownMath.svelte';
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
    questionStore,
  } from '../stores';
  import type { QuestionItem } from '../types';

  interface Props {
    questionId: string;
    onBack: () => void;
  }

  let { questionId, onBack }: Props = $props();

  let validationError = $state('');
  let statusMessage = $state('');

  const question = $derived(questionStore.getQuestion(questionId));
  const currentSection = $derived(
    question ? assessmentStore.getSection(question.sectionId) : undefined
  );
  const currentAssessmentId = $derived(currentSection?.assessmentId ?? '');
  const assessmentSections = $derived(
    currentAssessmentId
      ? assessmentStore.getSectionsByAssessment(currentAssessmentId)
      : []
  );
  const hasKey = $derived(
    question ? question.choices.some((c) => c.isKey) : false
  );

  function handleAssessmentChange(assessmentId: string) {
    if (!question) return;
    const firstSec = assessmentStore.getSectionsByAssessment(assessmentId)[0];
    if (firstSec) {
      questionStore.updateQuestion(question.id, { sectionId: firstSec.id });
    }
    statusMessage = '';
  }

  function handleDelete() {
    if (!question) return;
    questionStore.deleteQuestion(question.id);
    onBack();
  }

  function handleSave() {
    if (!question) return;
    if (!question.text.trim()) {
      validationError = 'Enter question text before saving.';
      statusMessage = '';
      return;
    }
    if (question.choices.some((c) => !c.text.trim())) {
      validationError = 'Fill in text for every answer choice.';
      statusMessage = '';
      return;
    }
    if (!question.choices.some((c) => c.isKey)) {
      validationError = 'Mark at least one answer key before saving.';
      statusMessage = '';
      return;
    }
    validationError = '';
    statusMessage = 'Question and answer key saved.';
  }
</script>

<section aria-labelledby="h-qd" class="mx-auto max-w-[840px]">
  <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
    <Button type="button" variant="ghost" size="sm" onclick={onBack}>
      <ArrowLeft class="size-4" />
      Back to questions
    </Button>

    {#if question}
      <InlineConfirm
        label="Delete question"
        small
        onConfirm={handleDelete}
      />
    {/if}
  </div>

  {#if !question}
    <div class="empty-state">
      <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
        Question not found.
      </p>
      <Button type="button" variant="outline" onclick={onBack}>
        Back to questions
      </Button>
    </div>
  {:else}
    <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
      <h1 id="h-qd">Question details</h1>
      <Badge variant={hasKey ? 'success' : 'danger'}>
        {#if hasKey}
          <CheckCircle2 class="size-3.5" />
          <span>Key set</span>
        {:else}
          <AlertCircle class="size-3.5" />
          <span>No key</span>
        {/if}
      </Badge>
    </div>

    <Card>
      <div class="flex flex-col gap-4">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <Label for="qd-a">Assessment</Label>
            <Select
              id="qd-a"
              value={currentAssessmentId}
              onchange={(e) => handleAssessmentChange(e.currentTarget.value)}
            >
              {#each assessmentStore.assessments as a (a.id)}
                {@const c = courseStore.getCourse(a.courseId)}
                <option value={a.id}>{c ? `${c.code} · ` : ''}{a.title}</option>
              {/each}
            </Select>
          </div>
          <div>
            <Label for="qd-s">Section</Label>
            <Select
              id="qd-s"
              value={question.sectionId}
              onchange={(e) =>
                questionStore.updateQuestion(question.id, {
                  sectionId: e.currentTarget.value,
                })}
            >
              {#each assessmentSections as sec (sec.id)}
                <option value={sec.id}>{sec.name || 'Untitled section'}</option>
              {/each}
            </Select>
          </div>
        </div>

        <div>
          <Label for="qd-t">Question text</Label>
          <Textarea
            id="qd-t"
            placeholder="Enter the question prompt..."
            value={question.text}
            oninput={(e) => {
              validationError = '';
              statusMessage = '';
              questionStore.updateQuestion(question.id, {
                text: e.currentTarget.value,
              });
            }}
          />
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <Label for="qd-w">Weight (points)</Label>
            <Input
              type="number"
              id="qd-w"
              class="tabular-nums"
              value={question.weight}
              oninput={(e) =>
                questionStore.updateQuestion(question.id, {
                  weight: Math.max(1, Number(e.currentTarget.value) || 0),
                })}
            />
          </div>
          <div>
            <Label for="qd-ty">Answer type</Label>
            <Select
              id="qd-ty"
              value={question.type}
              onchange={(e) =>
                questionStore.updateQuestion(question.id, {
                  type: e.currentTarget.value as QuestionItem['type'],
                })}
            >
              <option value="single">Single choice (1 key)</option>
              <option value="multiple">Multiple choice (1+ keys)</option>
            </Select>
          </div>
        </div>

        <div class="border-t border-divider pt-4">
          <h2 class="mb-1">Answer choices</h2>
          <p class="mb-3 text-xs text-muted-foreground">
            {question.type === 'single'
              ? 'Select one choice as the correct answer key.'
              : 'Select all choices that are correct answer keys.'}
          </p>

          <div
            class="flex flex-col gap-2"
            role={question.type === 'single' ? 'radiogroup' : 'group'}
            aria-label="Answer choices and keys"
          >
            {#each question.choices as choice, idx (choice.id)}
              {@const letter = String.fromCharCode(65 + idx)}
              <div
                class="flex items-center gap-2 rounded-[var(--radius-chip)] border p-2 transition-colors duration-150 ease-out {choice.isKey
                  ? 'border-primary bg-accent/50'
                  : 'border-border bg-background'}"
              >
                <button
                  type="button"
                  role={question.type === 'single' ? 'radio' : 'checkbox'}
                  aria-checked={choice.isKey}
                  aria-label="Mark choice {letter} as answer key"
                  onclick={() => {
                    validationError = '';
                    statusMessage = '';
                    questionStore.toggleChoiceKey(question.id, choice.id);
                  }}
                  class="grid size-11 shrink-0 cursor-pointer place-items-center text-xs font-medium"
                >
                  <span
                    class="grid size-6 place-items-center border {question.type ===
                    'single'
                      ? 'rounded-full'
                      : 'rounded-[var(--radius-chip)]'} {choice.isKey
                      ? 'border-primary bg-primary text-primary-foreground'
                      : 'border-border bg-surface text-foreground'}"
                  >
                    {#if choice.isKey}
                      <Check class="size-3.5" />
                    {:else}
                      {letter}
                    {/if}
                  </span>
                </button>

                <Input
                  type="text"
                  aria-label="Choice {letter} text"
                  placeholder="Enter choice {letter}"
                  value={choice.text}
                  oninput={(e) => {
                    validationError = '';
                    statusMessage = '';
                    questionStore.updateChoiceText(
                      question.id,
                      choice.id,
                      e.currentTarget.value
                    );
                  }}
                />

                {#if choice.isKey}
                  <Badge variant="success" class="hidden sm:inline-flex">
                    <Check class="size-3" />
                    <span>Key</span>
                  </Badge>
                {/if}

                <InlineConfirm
                  label="Delete"
                  small
                  disabled={question.choices.length <= 2}
                  onConfirm={() => questionStore.deleteChoice(question.id, choice.id)}
                />
              </div>
            {/each}
          </div>

          <Button
            type="button"
            variant="outline"
            size="sm"
            class="mt-3"
            onclick={() => questionStore.addChoice(question.id)}
          >
            <Plus class="size-3.5" />
            Add choice
          </Button>
        </div>

        <div>
          <Label for="qd-e">Explanation (optional)</Label>
          <Textarea
            id="qd-e"
            placeholder="Shown to answerers after submission..."
            value={question.explanation}
            oninput={(e) =>
              questionStore.updateQuestion(question.id, {
                explanation: e.currentTarget.value,
              })}
          />
          {#if question.explanation.trim()}
            <div
              class="mt-2 rounded-[var(--radius-chip)] border border-border bg-muted/40 px-3 py-2 text-sm text-foreground"
            >
              <div class="mb-1 text-[11px] font-medium text-muted-foreground">
                Preview
              </div>
              <MarkdownMath text={question.explanation} />
            </div>
          {/if}
        </div>
      </div>

      {#if validationError}
        <p class="field-error mt-4" role="alert">{validationError}</p>
      {/if}
      {#if statusMessage}
        <p
          class="mt-4 inline-flex items-center gap-1.5 text-sm text-success"
          role="status"
        >
          <CheckCircle2 class="size-4" />
          {statusMessage}
        </p>
      {/if}

      <div
        class="mt-6 flex flex-wrap items-center justify-end gap-2 border-t border-divider pt-4"
      >
        <Button type="button" variant="outline" onclick={onBack}>
          Back to questions
        </Button>
        <Button type="button" variant="default" onclick={handleSave}>
          Save question
        </Button>
      </div>
    </Card>
  {/if}
</section>
