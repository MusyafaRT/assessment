<script lang="ts">
  import {
    AlertCircle,
    ArrowRight,
    CheckCircle2,
    Plus,
    Search,
  } from 'lucide-svelte';
  import InlineConfirm from '../components/InlineConfirm.svelte';
  import Badge from '../lib/components/ui/Badge.svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import Card from '../lib/components/ui/Card.svelte';
  import Input from '../lib/components/ui/Input.svelte';
  import Select from '../lib/components/ui/Select.svelte';
  import {
    assessmentStore,
    courseStore,
    ensureAllQuestionsLoaded,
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
</script>

<section aria-labelledby="h-ch">
  <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
    <div>
      <h1 id="h-ch">Questions</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Browse questions across assessments and open any row to edit choices and keys.
      </p>
    </div>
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
              {question.text.trim() || 'Untitled question'}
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
                    {question.text.trim() || 'Untitled question'}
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
