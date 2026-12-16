<script lang="ts">
  import {
    Archive,
    ArrowRight,
    CheckCircle2,
    FileEdit,
    FileText,
    Plus,
    Search,
    Trash2,
    Users,
  } from 'lucide-svelte';
  import type { ModelCourseUser, ModelUser } from '../api/api';
  import InlineConfirm from '../components/InlineConfirm.svelte';
  import { debounce } from '../lib/debounce';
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
    deleteCourseCascade,
  } from '../stores';
  import { formatNumber, type CourseItem } from '../types';

  interface Props {
    onOpenAssessments: (courseId: string) => void;
    onOpenDocuments: (courseId: string) => void;
  }

  let { onOpenAssessments, onOpenDocuments }: Props = $props();

  type StatusFilter = 'All' | CourseItem['status'];

  let searchQuery = $state('');
  let statusFilter = $state<StatusFilter>('All');
  let modalOpen = $state(false);
  let editingId = $state<string | null>(null);

  let code = $state('');
  let status = $state<CourseItem['status']>('Active');
  let name = $state('');
  let instructor = $state('');
  let description = $state('');

  let codeError = $state('');
  let nameError = $state('');
  let statusMessage = $state('');

  let codeInputEl: HTMLInputElement | undefined = $state();
  let nameInputEl: HTMLInputElement | undefined = $state();

  let usersModalOpen = $state(false);
  let usersCourse = $state<CourseItem | null>(null);
  let courseUsers = $state<ModelCourseUser[]>([]);
  let allUsers = $state<ModelUser[]>([]);
  let usersLoading = $state(false);
  let newUserId = $state('');
  let userSearch = $state('');
  let debouncedUserSearch = $state('');
  let usersError = $state('');

  const updateDebouncedUserSearch = debounce((value: string) => {
    debouncedUserSearch = value;
  }, 200);

  const availableUsers = $derived.by(() => {
    const assigned = new Set(courseUsers.map((u) => u.user_id));
    const q = debouncedUserSearch.trim().toLowerCase();
    return allUsers.filter((u) => {
      if (!u.id || assigned.has(u.id)) return false;
      if (!q) return true;
      return (
        (u.full_name ?? '').toLowerCase().includes(q) ||
        (u.email ?? '').toLowerCase().includes(q)
      );
    });
  });

  async function openUsersModal(course: CourseItem) {
    usersCourse = course;
    usersModalOpen = true;
    newUserId = '';
    userSearch = '';
    debouncedUserSearch = '';
    usersError = '';
    usersLoading = true;
    try {
      const [cuRes, uRes] = await Promise.all([
        api.courses.usersList(course.id),
        api.users.usersList(),
      ]);
      courseUsers = cuRes.data ?? [];
      allUsers = uRes.data ?? [];
    } catch (err) {
      usersError = getApiErrorMessage(err, 'Failed to load course users.');
      courseUsers = [];
    } finally {
      usersLoading = false;
    }
  }

  function closeUsersModal() {
    usersModalOpen = false;
    usersCourse = null;
    courseUsers = [];
    newUserId = '';
    userSearch = '';
    debouncedUserSearch = '';
    usersError = '';
  }

  async function handleAddCourseUser(e: SubmitEvent) {
    e.preventDefault();
    if (!usersCourse) return;
    const trimmed = newUserId.trim();
    if (!trimmed) {
      usersError = 'Enter a user ID.';
      return;
    }
    usersError = '';
    try {
      const res = await api.courses.usersCreate(usersCourse.id, {
        user_id: trimmed,
      });
      if (res.data) {
        courseUsers = [res.data, ...courseUsers];
      }
      newUserId = '';
    } catch (err) {
      usersError = getApiErrorMessage(err, 'Failed to add user.');
    }
  }

  async function handleRemoveCourseUser(userId: string) {
    if (!usersCourse) return;
    usersError = '';
    try {
      await api.courses.usersDelete(usersCourse.id, userId);
      courseUsers = courseUsers.filter((u) => u.user_id !== userId);
    } catch (err) {
      usersError = getApiErrorMessage(err, 'Failed to remove user.');
    }
  }

  const filteredCourses = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    return courseStore.courses.filter((c) => {
      if (statusFilter !== 'All' && c.status !== statusFilter) return false;
      if (!q) return true;
      return (
        c.code.toLowerCase().includes(q) ||
        c.name.toLowerCase().includes(q) ||
        c.instructor.toLowerCase().includes(q)
      );
    });
  });

  function resetForm() {
    editingId = null;
    code = '';
    status = 'Active';
    name = '';
    instructor = '';
    description = '';
    codeError = '';
    nameError = '';
  }

  function closeModal() {
    modalOpen = false;
    resetForm();
  }

  function handleOpenNew() {
    resetForm();
    statusMessage = '';
    modalOpen = true;
  }

  function handleEdit(course: CourseItem) {
    editingId = course.id;
    code = course.code;
    status = course.status;
    name = course.name;
    instructor = course.instructor;
    description = course.description;
    codeError = '';
    nameError = '';
    statusMessage = '';
    modalOpen = true;
  }

  function handleDelete(id: string) {
    void deleteCourseCascade(id);
    if (editingId === id) closeModal();
    statusMessage = 'Course deleted.';
  }

  function handleArchive(id: string) {
    courseStore.archiveCourse(id);
    statusMessage = 'Course archived.';
  }

  function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    let valid = true;

    if (!code.trim()) {
      codeError = 'Enter a course code.';
      codeInputEl?.focus();
      valid = false;
    } else {
      codeError = '';
    }

    if (!name.trim()) {
      nameError = 'Enter a course name.';
      if (valid) nameInputEl?.focus();
      valid = false;
    } else {
      nameError = '';
    }

    if (!valid) return;

    const payload = {
      code: code.trim().toUpperCase(),
      name: name.trim(),
      instructor: instructor.trim() || 'Instructor',
      status,
      description: description.trim(),
    };

    if (editingId) {
      courseStore.updateCourse(editingId, payload);
      statusMessage = 'Course changes saved.';
    } else {
      courseStore.createCourse(payload);
      statusMessage = 'New course created.';
    }
    closeModal();
  }
</script>

<section aria-labelledby="h-c">
  <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
    <div>
      <h1 id="h-c">Courses</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Organize courses and open their assessments.
      </p>
    </div>
    <Button type="button" variant="default" onclick={handleOpenNew}>
      <Plus class="size-4" />
      New course
    </Button>
  </div>

  <div class="flex flex-col gap-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="relative w-full max-w-[340px]">
        <Search
          class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          type="text"
          aria-label="Search courses"
          placeholder="Search code, name, or instructor"
          class="pl-9"
          bind:value={searchQuery}
        />
      </div>

      <div
        class="flex flex-wrap items-center gap-1"
        role="group"
        aria-label="Filter by status"
      >
        {#each ['All', 'Active', 'Draft', 'Archived'] as const as item (item)}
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

    {#if courseStore.courses.length === 0}
      <div class="empty-state">
        <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
          No courses yet. Create your first course so assessments have a home.
        </p>
        <Button type="button" variant="default" onclick={handleOpenNew}>
          <Plus class="size-4" />
          New course
        </Button>
      </div>
    {:else if filteredCourses.length === 0}
      <div class="empty-state">
        <p class="mx-auto mb-4 max-w-md text-sm text-muted-foreground">
          No courses match your current search or filter.
        </p>
        <Button
          type="button"
          variant="outline"
          onclick={() => {
            searchQuery = '';
            statusFilter = 'All';
          }}
        >
          Reset filters
        </Button>
      </div>
    {:else}
      <!-- Mobile cards -->
      <div class="flex flex-col gap-3 sm:hidden">
        {#each filteredCourses as course (course.id)}
          {@const count = assessmentStore.getAssessmentsByCourse(course.id).length}
          <Card class="p-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <span class="font-mono text-xs text-muted-foreground">
                  {course.code}
                </span>
                <h2 class="text-base font-semibold text-foreground">
                  {course.name}
                </h2>
                <p class="text-xs text-muted-foreground">
                  {course.instructor}
                </p>
              </div>
              <Badge
                variant={course.status === 'Active'
                  ? 'success'
                  : course.status === 'Draft'
                    ? 'warning'
                    : 'secondary'}
              >
                {#if course.status === 'Active'}
                  <CheckCircle2 class="size-3" />
                {:else if course.status === 'Draft'}
                  <FileEdit class="size-3" />
                {:else}
                  <Archive class="size-3" />
                {/if}
                <span>{course.status}</span>
              </Badge>
            </div>

            <div
              class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-divider pt-3"
            >
              <Button
                type="button"
                variant="outline"
                size="sm"
                onclick={() => onOpenAssessments(course.id)}
              >
                <span class="tabular-nums">
                  {formatNumber(count)} assessments
                </span>
                <ArrowRight class="size-3.5" />
              </Button>

              <div class="flex items-center gap-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onclick={() => openUsersModal(course)}
                >
                  <Users class="size-3.5" />
                  Users
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onclick={() => onOpenDocuments(course.id)}
                >
                  <FileText class="size-3.5" />
                  Documents
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onclick={() => handleEdit(course)}
                >
                  Edit
                </Button>
                {#if count > 0}
                  <InlineConfirm
                    label="Archive"
                    prompt="Archive?"
                    small
                    disabled={course.status === 'Archived'}
                    onConfirm={() => handleArchive(course.id)}
                  />
                {:else}
                  <InlineConfirm
                    label="Delete"
                    small
                    onConfirm={() => handleDelete(course.id)}
                  />
                {/if}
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
                Code
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Course
              </th>
              <th
                class="px-4 py-3 text-left text-xs font-medium text-muted-foreground"
              >
                Assessments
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
            {#each filteredCourses as course (course.id)}
              {@const count = assessmentStore.getAssessmentsByCourse(course.id).length}
              <tr
                class="border-b border-divider transition-colors duration-150 ease-out last:border-b-0 hover:bg-muted/50"
              >
                <td
                  class="px-4 py-3 align-middle font-mono text-xs text-foreground"
                >
                  {course.code}
                </td>
                <td class="px-4 py-3 align-middle">
                  <div class="font-medium text-foreground">{course.name}</div>
                  <div class="text-xs text-muted-foreground">
                    {course.instructor}
                  </div>
                </td>
                <td class="px-4 py-3 align-middle">
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onclick={() => onOpenAssessments(course.id)}
                  >
                    <span class="tabular-nums">{formatNumber(count)}</span>
                    <ArrowRight class="size-3.5" />
                  </Button>
                </td>
                <td class="px-4 py-3 align-middle">
                  <Badge
                    variant={course.status === 'Active'
                      ? 'success'
                      : course.status === 'Draft'
                        ? 'warning'
                        : 'secondary'}
                  >
                    {#if course.status === 'Active'}
                      <CheckCircle2 class="size-3" />
                    {:else if course.status === 'Draft'}
                      <FileEdit class="size-3" />
                    {:else}
                      <Archive class="size-3" />
                    {/if}
                    <span>{course.status}</span>
                  </Badge>
                </td>
                <td
                  class="px-4 py-3 text-right align-middle whitespace-nowrap"
                >
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onclick={() => openUsersModal(course)}
                  >
                    <Users class="size-3.5" />
                    Users
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onclick={() => onOpenDocuments(course.id)}
                  >
                    <FileText class="size-3.5" />
                    Documents
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onclick={() => handleEdit(course)}
                  >
                    Edit
                  </Button>
                  {#if count > 0}
                    <InlineConfirm
                      label="Archive"
                      prompt="Archive?"
                      small
                      disabled={course.status === 'Archived'}
                      onConfirm={() => handleArchive(course.id)}
                    />
                  {:else}
                    <InlineConfirm
                      label="Delete"
                      small
                      onConfirm={() => handleDelete(course.id)}
                    />
                  {/if}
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
  open={modalOpen}
  title={editingId ? 'Edit course' : 'New course'}
  description={editingId
    ? 'Update the selected course details.'
    : 'Fill in the details to create a course.'}
  onClose={closeModal}
>
  <form onsubmit={handleSubmit} novalidate>
    <div class="flex flex-col gap-4">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <Label for="ck">Code</Label>
          <Input
            bind:ref={codeInputEl}
            type="text"
            id="ck"
            placeholder="e.g. DB101"
            bind:value={code}
            aria-invalid={codeError ? 'true' : undefined}
            oninput={() => {
              if (codeError && code.trim()) codeError = '';
            }}
          />
          {#if codeError}
            <p class="field-error" role="alert">{codeError}</p>
          {/if}
        </div>

        <div>
          <Label for="cst">Status</Label>
          <Select id="cst" bind:value={status}>
            <option value="Active">Active</option>
            <option value="Draft">Draft</option>
            <option value="Archived">Archived</option>
          </Select>
        </div>
      </div>

      <div>
        <Label for="cn">Course name</Label>
        <Input
          bind:ref={nameInputEl}
          type="text"
          id="cn"
          placeholder="e.g. Introduction to Databases"
          bind:value={name}
          aria-invalid={nameError ? 'true' : undefined}
          oninput={() => {
            if (nameError && name.trim()) nameError = '';
          }}
        />
        {#if nameError}
          <p class="field-error" role="alert">{nameError}</p>
        {/if}
      </div>

      <div>
        <Label for="ci">Instructor</Label>
        <Input
          type="text"
          id="ci"
          placeholder="e.g. Dr. Nadia Kusuma"
          bind:value={instructor}
        />
      </div>

      <div>
        <Label for="cd">Description</Label>
        <Textarea
          id="cd"
          placeholder="Brief overview of the course..."
          bind:value={description}
        />
      </div>
    </div>

    <div
      class="mt-6 flex flex-wrap items-center justify-end gap-2 border-t border-divider pt-4"
    >
      <Button type="button" variant="ghost" onclick={closeModal}>
        Cancel
      </Button>
      <Button type="submit" variant="default">
        {editingId ? 'Save changes' : 'Create course'}
      </Button>
    </div>
  </form>
</Modal>

<Modal
  open={usersModalOpen}
  onClose={closeUsersModal}
  title={usersCourse ? `Course Users — ${usersCourse.name}` : 'Course Users'}
  description="Manage which users can access this course."
>
  <form onsubmit={handleAddCourseUser} class="flex flex-col gap-2">
    <div class="relative">
      <Search
        class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        type="text"
        aria-label="Search users"
        placeholder="Search user by name or email..."
        class="pl-9"
        bind:value={userSearch}
        oninput={(e) => updateDebouncedUserSearch(e.currentTarget.value)}
      />
    </div>
    <div class="flex items-end gap-2">
      <div class="flex-1">
        <Label for="cu-user-id">User</Label>
        <Select id="cu-user-id" bind:value={newUserId}>
          <option value="">Select a user...</option>
          {#each availableUsers as u (u.id)}
            <option value={u.id}>
              {u.full_name ? `${u.full_name} (${u.email})` : u.email}
            </option>
          {/each}
        </Select>
      </div>
      <Button type="submit" variant="default" disabled={!newUserId}>
        <Plus class="size-4" />
        Add user
      </Button>
    </div>
  </form>

  {#if usersError}
    <p class="mt-2 text-xs text-destructive" role="alert">{usersError}</p>
  {/if}

  <div class="mt-4 max-h-60 overflow-y-auto border-t border-divider pt-3">
    {#if usersLoading}
      <p class="text-sm text-muted-foreground">Loading users...</p>
    {:else if courseUsers.length === 0}
      <p class="text-sm text-muted-foreground">No users assigned to this course yet.</p>
    {:else}
      <ul class="flex flex-col gap-2">
        {#each courseUsers as item (item.user_id)}
          <li class="flex items-center justify-between gap-2 rounded-md border border-border px-3 py-2 text-sm">
            <span class="font-mono text-xs text-foreground">{item.user_id}</span>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              aria-label={`Remove ${item.user_id}`}
              onclick={() => item.user_id && handleRemoveCourseUser(item.user_id)}
            >
              <Trash2 class="size-3.5 text-destructive" />
            </Button>
          </li>
        {/each}
      </ul>
    {/if}
  </div>

  <div class="mt-6 flex justify-end border-t border-divider pt-4">
    <Button type="button" variant="ghost" onclick={closeUsersModal}>
      Close
    </Button>
  </div>
</Modal>
