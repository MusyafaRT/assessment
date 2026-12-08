<script lang="ts">
  import {
    AlertCircle,
    ArrowLeft,
    CheckCircle2,
    Clock,
    FileText,
    Loader2,
    Plus,
    RefreshCw,
    Search,
    Upload,
  } from 'lucide-svelte';
  import InlineConfirm from '../components/InlineConfirm.svelte';
  import Badge from '../lib/components/ui/Badge.svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import Card from '../lib/components/ui/Card.svelte';
  import Input from '../lib/components/ui/Input.svelte';
  import Label from '../lib/components/ui/Label.svelte';
  import Modal from '../lib/components/ui/Modal.svelte';
  import Textarea from '../lib/components/ui/Textarea.svelte';
  import { getApiErrorMessage } from '../lib/api';
  import {
    createRagTextDocument,
    deleteRagDocument,
    listRagDocuments,
    reindexRagDocument,
    searchRag,
    uploadRagDocuments,
    type RagDocument,
    type RagSearchResult,
  } from '../lib/ragApi';
  import { courseStore } from '../stores';
  import { formatNumber } from '../types';

  interface Props {
    courseId: string;
    onBack: () => void;
  }

  let { courseId, onBack }: Props = $props();

  const course = $derived(courseStore.getCourse(courseId));

  let documents = $state<RagDocument[]>([]);
  let loading = $state(false);
  let errorMessage = $state('');
  let statusMessage = $state('');
  let busyId = $state<string | null>(null);

  // Upload
  let uploading = $state(false);
  let fileInputEl: HTMLInputElement | undefined = $state();

  // Text modal
  let textOpen = $state(false);
  let textTitle = $state('');
  let textContent = $state('');
  let textTitleError = $state('');
  let textContentError = $state('');
  let savingText = $state(false);

  // Search
  let query = $state('');
  let searching = $state(false);
  let searched = $state(false);
  let results = $state<RagSearchResult[]>([]);

  const hasActive = $derived(
    documents.some((d) => d.status === 'pending' || d.status === 'processing')
  );

  function statusVariant(s: RagDocument['status']) {
    if (s === 'ready') return 'success';
    if (s === 'failed') return 'danger';
    return 'warning';
  }

  function formatDate(iso: string): string {
    const d = new Date(iso);
    return Number.isNaN(d.getTime())
      ? ''
      : d.toLocaleDateString(undefined, {
          year: 'numeric',
          month: 'short',
          day: 'numeric',
        });
  }

  async function load(silent = false) {
    if (!courseId) return;
    if (!silent) loading = true;
    try {
      documents = await listRagDocuments(courseId);
      errorMessage = '';
    } catch (err) {
      errorMessage = getApiErrorMessage(err, 'Could not load documents.');
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    // reload when the course changes
    void courseId;
    results = [];
    searched = false;
    void load();
  });

  $effect(() => {
    if (!hasActive) return;
    const t = setInterval(() => void load(true), 4000);
    return () => clearInterval(t);
  });

  async function handleFiles(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const files = Array.from(input.files ?? []);
    if (files.length === 0) return;
    uploading = true;
    statusMessage = '';
    errorMessage = '';
    try {
      const res = await uploadRagDocuments(courseId, files);
      if (res.failed.length > 0) {
        errorMessage = res.failed
          .map((f) => `${f.file_name}: ${f.error}`)
          .join(' · ');
      }
      if (res.succeeded > 0) {
        statusMessage = `${formatNumber(res.succeeded)} of ${formatNumber(res.total)} document(s) uploaded and indexed.`;
      }
      await load(true);
    } catch (err) {
      errorMessage = getApiErrorMessage(err, 'Upload failed.');
    } finally {
      uploading = false;
      input.value = '';
    }
  }

  function openText() {
    textTitle = '';
    textContent = '';
    textTitleError = '';
    textContentError = '';
    textOpen = true;
  }

  function closeText() {
    textOpen = false;
  }

  async function handleTextSubmit(e: SubmitEvent) {
    e.preventDefault();
    textTitleError = textTitle.trim() ? '' : 'Enter a document title.';
    textContentError = textContent.trim() ? '' : 'Enter some content.';
    if (textTitleError || textContentError) return;
    savingText = true;
    try {
      await createRagTextDocument({
        courseId,
        title: textTitle.trim(),
        content: textContent,
      });
      statusMessage = 'Document added and indexed.';
      errorMessage = '';
      closeText();
      await load(true);
    } catch (err) {
      textContentError = getApiErrorMessage(err, 'Could not add document.');
    } finally {
      savingText = false;
    }
  }

  async function handleReindex(id: string) {
    busyId = id;
    statusMessage = '';
    try {
      await reindexRagDocument(id);
      statusMessage = 'Document reindexed.';
      errorMessage = '';
      await load(true);
    } catch (err) {
      errorMessage = getApiErrorMessage(err, 'Reindex failed.');
    } finally {
      busyId = null;
    }
  }

  async function handleDelete(id: string) {
    busyId = id;
    statusMessage = '';
    try {
      await deleteRagDocument(id);
      documents = documents.filter((d) => d.id !== id);
      results = results.filter((r) => r.document_id !== id);
      statusMessage = 'Document deleted.';
      errorMessage = '';
    } catch (err) {
      errorMessage = getApiErrorMessage(err, 'Delete failed.');
    } finally {
      busyId = null;
    }
  }

  async function handleSearch(e: SubmitEvent) {
    e.preventDefault();
    const q = query.trim();
    if (!q) return;
    searching = true;
    try {
      results = await searchRag({ courseId, query: q });
      searched = true;
      errorMessage = '';
    } catch (err) {
      errorMessage = getApiErrorMessage(err, 'Search failed.');
    } finally {
      searching = false;
    }
  }
</script>

<section aria-labelledby="h-rag">
  <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
    <div>
      <Button type="button" variant="ghost" size="sm" onclick={onBack}>
        <ArrowLeft class="size-4" />
        Courses
      </Button>
      <h1 id="h-rag" class="mt-2">Documents</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        {#if course}
          Knowledge base for
          <span class="font-medium text-foreground">{course.name}</span>
          <span class="font-mono text-xs">({course.code})</span>.
        {:else}
          Knowledge base for this course.
        {/if}
        Supports .txt, .md and .pdf up to 10 MB.
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <input
        bind:this={fileInputEl}
        type="file"
        multiple
        accept=".txt,.md,.markdown,.pdf"
        class="sr-only"
        aria-label="Upload documents"
        tabindex="-1"
        onchange={handleFiles}
      />
      <Button type="button" variant="outline" onclick={openText}>
        <Plus class="size-4" />
        Paste text
      </Button>
      <Button
        type="button"
        variant="default"
        disabled={uploading}
        onclick={() => fileInputEl?.click()}
      >
        {#if uploading}
          <Loader2 class="size-4 animate-spin" />
          Uploading…
        {:else}
          <Upload class="size-4" />
          Upload files
        {/if}
      </Button>
    </div>
  </div>

  <div class="flex flex-col gap-6">
    {#if errorMessage}
      <div
        class="flex items-start gap-2 rounded-[var(--radius-chip)] border border-destructive/40 bg-destructive/10 px-4 py-2.5 text-sm text-destructive"
        role="alert"
      >
        <AlertCircle class="mt-0.5 size-4 shrink-0" />
        <span>{errorMessage}</span>
      </div>
    {/if}

    {#if loading && documents.length === 0}
      <p class="text-sm text-muted-foreground" role="status">
        Loading documents…
      </p>
    {:else if documents.length === 0}
      <div class="empty-state">
        <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
          No documents yet. Upload course material so it can be searched and
          used to ground assessment content.
        </p>
        <Button
          type="button"
          variant="default"
          onclick={() => fileInputEl?.click()}
        >
          <Upload class="size-4" />
          Upload files
        </Button>
      </div>
    {:else}
      <!-- Mobile cards -->
      <div class="flex flex-col gap-3 sm:hidden">
        {#each documents as doc (doc.id)}
          <Card class="p-4">
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <h2
                  class="text-base font-semibold break-words text-foreground"
                >
                  {doc.title}
                </h2>
                <p class="text-xs text-muted-foreground">
                  {doc.file_name ?? doc.source_type} · {formatDate(
                    doc.created_at
                  )}
                </p>
              </div>
              <Badge variant={statusVariant(doc.status)}>
                {#if doc.status === 'ready'}
                  <CheckCircle2 class="size-3" />
                {:else if doc.status === 'failed'}
                  <AlertCircle class="size-3" />
                {:else}
                  <Clock class="size-3" />
                {/if}
                <span class="capitalize">{doc.status}</span>
              </Badge>
            </div>
            {#if doc.status === 'failed' && doc.error_message}
              <p class="field-error mt-2">{doc.error_message}</p>
            {/if}
            <div
              class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-divider pt-3"
            >
              <span class="text-xs text-muted-foreground tabular-nums">
                {formatNumber(doc.chunk_count)} chunks
              </span>
              <div class="flex items-center gap-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  disabled={busyId === doc.id}
                  onclick={() => handleReindex(doc.id)}
                >
                  <RefreshCw class="size-3.5" />
                  Reindex
                </Button>
                <InlineConfirm
                  label="Delete"
                  small
                  onConfirm={() => handleDelete(doc.id)}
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
                >Document</th
              >
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
                >Type</th
              >
              <th
                class="px-4 py-3 text-right text-xs font-medium text-muted-foreground"
                >Chunks</th
              >
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
                >Status</th
              >
              <th
                class="px-4 py-3 text-right text-xs font-medium text-muted-foreground"
              >
                <span class="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {#each documents as doc (doc.id)}
              <tr
                class="border-b border-divider transition-colors duration-150 ease-out last:border-b-0 hover:bg-muted/50"
              >
                <td class="px-4 py-3 align-middle">
                  <div class="flex items-center gap-2">
                    <FileText
                      class="size-4 shrink-0 text-muted-foreground"
                    />
                    <div class="min-w-0">
                      <div class="font-medium text-foreground">
                        {doc.title}
                      </div>
                      <div class="text-xs text-muted-foreground">
                        {doc.file_name ?? 'Pasted text'} · {formatDate(
                          doc.created_at
                        )}
                      </div>
                      {#if doc.status === 'failed' && doc.error_message}
                        <div class="field-error">{doc.error_message}</div>
                      {/if}
                    </div>
                  </div>
                </td>
                <td
                  class="px-4 py-3 align-middle font-mono text-xs text-foreground uppercase"
                >
                  {doc.source_type}
                </td>
                <td
                  class="px-4 py-3 text-right align-middle tabular-nums text-foreground"
                >
                  {formatNumber(doc.chunk_count)}
                </td>
                <td class="px-4 py-3 align-middle">
                  <Badge variant={statusVariant(doc.status)}>
                    {#if doc.status === 'ready'}
                      <CheckCircle2 class="size-3" />
                    {:else if doc.status === 'failed'}
                      <AlertCircle class="size-3" />
                    {:else}
                      <Clock class="size-3" />
                    {/if}
                    <span class="capitalize">{doc.status}</span>
                  </Badge>
                </td>
                <td
                  class="px-4 py-3 text-right align-middle whitespace-nowrap"
                >
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    disabled={busyId === doc.id}
                    onclick={() => handleReindex(doc.id)}
                  >
                    <RefreshCw
                      class="size-3.5 {busyId === doc.id
                        ? 'animate-spin'
                        : ''}"
                    />
                    Reindex
                  </Button>
                  <InlineConfirm
                    label="Delete"
                    small
                    onConfirm={() => handleDelete(doc.id)}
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

    <!-- Semantic search -->
    <div class="flex flex-col gap-3 border-t border-divider pt-6">
      <h2 class="text-base font-semibold text-foreground">Test search</h2>
      <form class="flex flex-wrap items-center gap-2" onsubmit={handleSearch}>
        <div class="relative w-full max-w-[420px]">
          <Search
            class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            type="text"
            aria-label="Search this course's documents"
            placeholder="Ask something about this course"
            class="pl-9"
            bind:value={query}
          />
        </div>
        <Button
          type="submit"
          variant="outline"
          disabled={searching || !query.trim()}
        >
          {#if searching}
            <Loader2 class="size-4 animate-spin" />
          {/if}
          Search
        </Button>
      </form>

      {#if searched && results.length === 0}
        <p class="text-sm text-muted-foreground" role="status">
          No matching passages found.
        </p>
      {:else if results.length > 0}
        <ul class="flex flex-col gap-3">
          {#each results as r (r.chunk_id)}
            <li>
              <Card class="p-4">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <span class="text-sm font-medium text-foreground">
                    {r.document_title}
                    <span class="font-mono text-xs text-muted-foreground">
                      #{r.chunk_index + 1}
                    </span>
                  </span>
                  <Badge variant="secondary">
                    <span class="tabular-nums">
                      {(r.similarity * 100).toFixed(0)}% match
                    </span>
                  </Badge>
                </div>
                <p
                  class="mt-2 text-sm whitespace-pre-wrap text-muted-foreground"
                >
                  {r.content}
                </p>
              </Card>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </div>
</section>

<Modal
  open={textOpen}
  title="Paste text"
  description="Add plain text or markdown as a course document."
  onClose={closeText}
>
  <form onsubmit={handleTextSubmit} novalidate>
    <div class="flex flex-col gap-4">
      <div>
        <Label for="rt">Title</Label>
        <Input
          type="text"
          id="rt"
          placeholder="e.g. Module 1: Linear Algebra"
          bind:value={textTitle}
          aria-invalid={textTitleError ? 'true' : undefined}
        />
        {#if textTitleError}
          <p class="field-error" role="alert">{textTitleError}</p>
        {/if}
      </div>
      <div>
        <Label for="rc">Content</Label>
        <Textarea
          id="rc"
          rows={8}
          placeholder="Paste the material here..."
          bind:value={textContent}
          aria-invalid={textContentError ? 'true' : undefined}
        />
        {#if textContentError}
          <p class="field-error" role="alert">{textContentError}</p>
        {/if}
      </div>
    </div>
    <div
      class="mt-6 flex flex-wrap items-center justify-end gap-2 border-t border-divider pt-4"
    >
      <Button type="button" variant="ghost" onclick={closeText}>Cancel</Button>
      <Button type="submit" variant="default" disabled={savingText}>
        {savingText ? 'Indexing…' : 'Add document'}
      </Button>
    </div>
  </form>
</Modal>
