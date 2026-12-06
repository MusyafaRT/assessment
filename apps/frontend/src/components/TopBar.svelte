<script lang="ts">
  import {
    ArrowLeftRight,
    BookOpen,
    ClipboardList,
    HelpCircle,
    LogOut,
    Moon,
    PenLine,
    Sun,
  } from 'lucide-svelte';
  import Badge from '../lib/components/ui/Badge.svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import { theme } from '../lib/theme.svelte';
  import type { ScreenId, UserRole } from '../types';

  interface Props {
    activeScreen: ScreenId;
    role: UserRole;
    onNavigate: (screen: ScreenId) => void;
    onSwitchRole: (role: UserRole) => void;
    onLogout: () => void;
  }

  let { activeScreen, role, onNavigate, onSwitchRole, onLogout }: Props =
    $props();

  const MAKER_NAV_ITEMS = [
    { id: 'courses' as const, label: 'Courses', icon: BookOpen },
    { id: 'assessments' as const, label: 'Assessments', icon: ClipboardList },
    { id: 'questions' as const, label: 'Questions', icon: HelpCircle },
  ];
</script>

<header class="sticky top-0 z-10 border-b border-border bg-surface">
  <div
    class="app-container page-shell flex h-14 items-center justify-between gap-4 overflow-x-auto"
  >
    <div class="flex items-center gap-4 sm:gap-6">
      <button
        type="button"
        onclick={() =>
          onNavigate(role === 'maker' ? 'courses' : 'answerer-home')}
        class="cursor-pointer font-sans text-lg font-semibold tracking-tight whitespace-nowrap text-foreground"
      >
        assessment
      </button>

      {#if role === 'maker'}
        <nav aria-label="Main menu" class="flex items-center gap-1">
          {#each MAKER_NAV_ITEMS as item (item.id)}
            {@const isCurrent =
              activeScreen === item.id ||
              (item.id === 'assessments' && activeScreen === 'assessment-detail') ||
              (item.id === 'questions' && activeScreen === 'question-detail')}
            {@const Icon = item.icon}
            <a
              href="#{item.id}"
              aria-current={isCurrent ? 'page' : undefined}
              onclick={(e) => {
                e.preventDefault();
                onNavigate(item.id);
              }}
              class="nav-tab inline-flex min-h-9 items-center gap-1.5 whitespace-nowrap {isCurrent
                ? 'nav-tab-active'
                : ''}"
            >
              <Icon class="size-4 shrink-0" />
              <span>{item.label}</span>
            </a>
          {/each}
        </nav>
      {:else}
        <Badge variant="active">
          <PenLine class="size-3.5" />
          <span>Answerer</span>
        </Badge>
      {/if}
    </div>

    <div class="flex shrink-0 items-center gap-1.5 sm:gap-2">
      <Button
        type="button"
        variant="outline"
        size="sm"
        onclick={() => onSwitchRole(role === 'maker' ? 'answerer' : 'maker')}
      >
        <ArrowLeftRight class="size-3.5" />
        <span class="hidden sm:inline">
          {role === 'maker' ? 'Switch to Answerer' : 'Switch to Maker'}
        </span>
        <span class="sm:hidden">
          {role === 'maker' ? 'Answerer' : 'Maker'}
        </span>
      </Button>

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

      <Button
        type="button"
        variant="ghost"
        size="sm"
        onclick={onLogout}
        aria-label="Sign out"
      >
        <LogOut class="size-4" />
        <span class="hidden sm:inline">Sign out</span>
      </Button>
    </div>
  </div>
</header>
