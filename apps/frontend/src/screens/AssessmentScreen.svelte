<script lang="ts">
  import {
    ArrowRight,
    CheckCircle2,
    Clock,
    Eye,
    FileEdit,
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
    deleteAssessmentCascade,
    questionStore,
  } from '../stores';
  import { formatNumber, type AssessmentItem } from '../types';

  interface Props {
    courseFilterId: string;
    onChangeCourseFilter: (courseId: string) => void;
    onOpenDetail: (assessmentId: string) => void;
    onOpenQuestions: (assessmentId: string) => void;
    onPreviewWorksheet: (assessmentId: string) => void;
  }

  let {
    courseFilterId,
    onChangeCourseFilter,
    onOpenDetail,
    onOpenQuestions,
    onPreviewWorksheet,
  }: Props = $props();

  type StatusFilter = 'All' | AssessmentItem['status'];

  let searchQuery = $state('');
  let statusFilter = $state<StatusFilter>('All');
  let statusMessage = $state('');

  const filteredAssessments = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    return assessmentStore.assessments.filter((item) => {
      if (courseFilterId !== 'all' && item.courseId !== courseFilterId) {
        return false;
      }
      if (statusFilter !== 'All' && item.status !== statusFilter) {
        return false;
      }
      if (!q) return true;
      const course = courseStore.getCourse(item.courseId);
      return (
        item.title.toLowerCase().includes(q) ||
        (course?.code.toLowerCase().includes(q) ?? false) ||
        (course?.name.toLowerCase().includes(q) ?? false)
      );
    });
  });

  async function handleAddAssessment() {
    const targetCourseId =
      courseFilterId !== 'all'
        ? courseFilterId
        : (courseStore.courses[0]?.id ?? '');
    if (!targetCourseId) return;
    const created = await assessmentStore.createAssessment(targetCourseId);
    if (created) {
      onOpenDetail(created.id);
    }
  }

  function handleDelete(id: string) {
    void deleteAssessmentCascade(id);
    statusMessage = 'Assessment deleted.';
  }
</script>

<section aria-labelledby="h-a">
  <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
    <div>
      <h1 id="h-a">Assessments</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Select an assessment to configure its settings, sections, or preview.
      </p>
    </div>
    <Button
      type="button"
      variant="default"
      disabled={courseStore.courses.length === 0}
      onclick={handleAddAssessment}
    >
      <Plus class="size-4" />
      New assessment
    </Button>
  </div>

  <div class="flex flex-col gap-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-3">
        <div class="relative w-full min-w-[220px] sm:w-[260px]">
          <Search
            class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            type="text"
            aria-label="Search assessments"
            placeholder="Search title or course"
            class="pl-9"
            bind:value={searchQuery}
          />
        </div>

        <div class="w-full sm:w-[220px]">
          <Select
            aria-label="Filter by course"
            value={courseFilterId}
            onchange={(e) => onChangeCourseFilter(e.currentTarget.value)}
          >
            <option value="all">All courses</option>
            {#each courseStore.courses as c (c.id)}
              <option value={c.id}>{c.code} · {c.name}</option>
            {/each}
          </Select>
        </div>
      </div>

      <div
        class="flex flex-wrap items-center gap-1"
        role="group"
        aria-label="Filter by status"
      >
        {#each ['All', 'Published', 'Draft'] as const as item (item)}
          <button
            type="button"
            onclick={() => (statusFilter = item)}
            aria-pressed={statusFilter === item}
            class="nav-tab min-h-9 cursor-pointer {statusFilter === item
              ? 'nav-tab-active'
              : ''}"
          >
            {item}
          </button>
        {/each}
      </div>
    </div>

    {#if assessmentStore.assessments.length === 0}
      <div class="empty-state">
        <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
          No assessments yet. Create your first assessment to get started.
        </p>
        <Button
          type="button"
          variant="default"
          disabled={courseStore.courses.length === 0}
          onclick={handleAddAssessment}
        >
          <Plus class="size-4" />
          New assessment
        </Button>
      </div>
    {:else if filteredAssessments.length === 0}
      <div class="empty-state">
        <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
          No assessments match your current filters.
        </p>
        <Button
          type="button"
          variant="outline"
          onclick={() => {
            searchQuery = '';
            statusFilter = 'All';
            onChangeCourseFilter('all');
          }}
        >
          Reset filters
        </Button>
      </div>
    {:else}
      <!-- Mobile cards -->
      <div class="flex flex-col gap-3 sm:hidden">
        {#each filteredAssessments as item (item.id)}
          {@const course = courseStore.getCourse(item.courseId)}
          {@const secCount = assessmentStore.getSectionsByAssessment(item.id).length}
          {@const qCount = questionStore.getQuestionsByAssessment(item.id).length}
          <Card class="p-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                {#if course}
                  <span class="font-mono text-xs text-muted-foreground">
                    {course.code} · {course.name}
                  </span>
                {/if}
                <h2 class="text-base font-semibold text-foreground">
                  {item.title}
                </h2>
              </div>
              <Badge
                variant={item.status === 'Published' ? 'success' : 'warning'}
              >
                {#if item.status === 'Published'}
                  <CheckCircle2 class="size-3" />
                {:else}
                  <FileEdit class="size-3" />
                {/if}
                <span>{item.status}</span>
              </Badge>
            </div>

            <div
              class="mt-3 flex flex-wrap items-center gap-3 text-xs text-muted-foreground tabular-nums"
            >
              <span class="inline-flex items-center gap-1">
                <Clock class="size-3.5" />
                {formatNumber(item.durationMinutes)} min
              </span>
              <span>{formatNumber(secCount)} sections</span>
              <span>{formatNumber(qCount)} questions</span>
            </div>

            <div
              class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-divider pt-3"
            >
              <Button
                type="button"
                variant="outline"
                size="sm"
                onclick={() => onOpenDetail(item.id)}
              >
                Edit
                <ArrowRight class="size-3.5" />
              </Button>
              <div class="flex items-center gap-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onclick={() => onPreviewWorksheet(item.id)}
                >
                  <Eye class="size-3.5" />
                  Preview
                </Button>
                <InlineConfirm
                  label="Delete"
                  small
                  onConfirm={() => handleDelete(item.id)}
                />
              </div>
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
                Assessment
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Sections
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Questions
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Duration
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Status
              </th>
              <th
                class="px-4 py-3 text-right text-xs font-medium text-muted-foreground"
              >
                <span class="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {#each filteredAssessments as item (item.id)}
              {@const course = courseStore.getCourse(item.courseId)}
              {@const secCount = assessmentStore.getSectionsByAssessment(item.id).length}
              {@const qCount = questionStore.getQuestionsByAssessment(item.id).length}
              <tr
                class="border-b border-divider transition-colors duration-150 ease-out last:border-b-0 hover:bg-muted/50"
              >
                <td class="px-4 py-3 align-middle">
                  <div class="font-medium text-foreground">{item.title}</div>
                  {#if course}
                    <div class="mt-0.5 flex items-center gap-1.5 text-xs text-muted-foreground">
                      <span class="font-mono">{course.code}</span>
                      <span>·</span>
                      <span>{course.name}</span>
                    </div>
                  {/if}
                </td>
                <td class="px-4 py-3 align-middle tabular-nums text-foreground">
                  {formatNumber(secCount)}
                </td>
                <td class="px-4 py-3 align-middle">
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onclick={() => onOpenQuestions(item.id)}
                  >
                    <span class="tabular-nums">{formatNumber(qCount)} Qs</span>
                    <ArrowRight class="size-3.5" />
                  </Button>
                </td>
                <td class="px-4 py-3 align-middle tabular-nums text-muted-foreground">
                  {formatNumber(item.durationMinutes)} min
                </td>
                <td class="px-4 py-3 align-middle">
                  <Badge
                    variant={item.status === 'Published' ? 'success' : 'warning'}
                  >
                    {#if item.status === 'Published'}
                      <CheckCircle2 class="size-3" />
                    {:else}
                      <FileEdit class="size-3" />
                    {/if}
                    <span>{item.status}</span>
                  </Badge>
                </td>
                <td
                  class="px-4 py-3 text-right align-middle whitespace-nowrap"
                >
                  <Button
                    type="button"
                    variant="ghost"
                    size="iconSm"
                    aria-label="Preview {item.title}"
                    onclick={() => onPreviewWorksheet(item.id)}
                  >
                    <Eye class="size-4" />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onclick={() => onOpenDetail(item.id)}
                  >
                    Edit
                  </Button>
                  <InlineConfirm
                    label="Delete"
                    small
                    onConfirm={() => handleDelete(item.id)}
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
