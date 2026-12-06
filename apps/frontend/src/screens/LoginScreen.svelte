<script lang="ts">
  import { Moon, PenLine, SlidersHorizontal, Sun } from 'lucide-svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import Card from '../lib/components/ui/Card.svelte';
  import Input from '../lib/components/ui/Input.svelte';
  import Label from '../lib/components/ui/Label.svelte';
  import { theme } from '../lib/theme.svelte';
  import type { SessionUser, UserRole } from '../types';

  interface Props {
    onLoginSuccess: (user: SessionUser) => void;
  }

  let { onLoginSuccess }: Props = $props();

  let role = $state<UserRole>('answerer');
  let email = $state('');
  let password = $state('');
  let emailError = $state('');
  let passwordError = $state('');

  let emailEl: HTMLInputElement | undefined = $state();
  let passwordEl: HTMLInputElement | undefined = $state();

  function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    let valid = true;

    if (!email.trim() || !email.includes('@')) {
      emailError = 'Enter a valid email address.';
      if (valid) emailEl?.focus();
      valid = false;
    } else {
      emailError = '';
    }

    if (!password.trim()) {
      passwordError = 'Enter your password.';
      if (valid) passwordEl?.focus();
      valid = false;
    } else {
      passwordError = '';
    }

    if (!valid) return;

    const namePart = email.split('@')[0] || 'User';
    onLoginSuccess({
      name: namePart,
      email: email.trim(),
      role,
    });
  }

  function handleDemoLogin(demoRole: UserRole) {
    onLoginSuccess({
      name: demoRole === 'answerer' ? 'Alex Student' : 'Dr. Nadia Kusuma',
      email:
        demoRole === 'answerer'
          ? 'student@institution.edu'
          : 'instructor@institution.edu',
      role: demoRole,
    });
  }
</script>

<div class="flex min-h-screen flex-col bg-background text-foreground">
  <header class="border-b border-border bg-surface">
    <div
      class="app-container page-shell flex h-14 items-center justify-between"
    >
      <span class="font-sans text-lg font-semibold tracking-tight text-foreground">
        assessment
      </span>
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
  </header>

  <main class="flex flex-1 items-center justify-center px-4 py-10">
    <div class="w-full max-w-[420px]">
      <Card>
        <form aria-labelledby="h-login" onsubmit={handleSubmit} novalidate>
          <h1 id="h-login" class="mb-1">Sign in</h1>
          <p class="mb-5 text-sm text-muted-foreground">
            Select your role to enter the workspace.
          </p>

          <div
            class="mb-5 grid grid-cols-2 gap-2"
            role="radiogroup"
            aria-label="Account role"
          >
            <button
              type="button"
              role="radio"
              aria-checked={role === 'answerer'}
              onclick={() => (role = 'answerer')}
              class="flex min-h-14 cursor-pointer flex-col items-start gap-1 rounded-[var(--radius-chip)] border p-3 text-left transition-colors duration-150 ease-out {role ===
              'answerer'
                ? 'border-primary bg-accent text-accent-foreground'
                : 'border-border bg-surface text-foreground hover:bg-muted'}"
            >
              <span class="flex items-center gap-1.5 text-sm font-medium">
                <PenLine class="size-4 shrink-0" />
                Answerer
              </span>
              <span class="text-xs text-muted-foreground">
                Take assessments
              </span>
            </button>

            <button
              type="button"
              role="radio"
              aria-checked={role === 'maker'}
              onclick={() => (role = 'maker')}
              class="flex min-h-14 cursor-pointer flex-col items-start gap-1 rounded-[var(--radius-chip)] border p-3 text-left transition-colors duration-150 ease-out {role ===
              'maker'
                ? 'border-primary bg-accent text-accent-foreground'
                : 'border-border bg-surface text-foreground hover:bg-muted'}"
            >
              <span class="flex items-center gap-1.5 text-sm font-medium">
                <SlidersHorizontal class="size-4 shrink-0" />
                Maker
              </span>
              <span class="text-xs text-muted-foreground">
                Manage &amp; author
              </span>
            </button>
          </div>

          <div class="flex flex-col gap-4">
            <div>
              <Label for="login-email">Email</Label>
              <Input
                bind:ref={emailEl}
                id="login-email"
                type="email"
                autocomplete="email"
                placeholder="name@institution.edu"
                bind:value={email}
                aria-invalid={emailError ? 'true' : undefined}
                oninput={() => {
                  if (emailError) emailError = '';
                }}
              />
              {#if emailError}
                <p class="field-error" role="alert">{emailError}</p>
              {/if}
            </div>

            <div>
              <Label for="login-password">Password</Label>
              <Input
                bind:ref={passwordEl}
                id="login-password"
                type="password"
                autocomplete="current-password"
                placeholder="Enter password"
                bind:value={password}
                aria-invalid={passwordError ? 'true' : undefined}
                oninput={() => {
                  if (passwordError) passwordError = '';
                }}
              />
              {#if passwordError}
                <p class="field-error" role="alert">{passwordError}</p>
              {/if}
            </div>
          </div>

          <Button type="submit" variant="default" class="mt-6 w-full">
            Sign in as {role === 'answerer' ? 'Answerer' : 'Assessment Maker'}
          </Button>

          <div class="mt-5 border-t border-divider pt-4">
            <p class="mb-2.5 text-center text-xs text-muted-foreground">
              Quick demo access
            </p>
            <div class="grid grid-cols-2 gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onclick={() => handleDemoLogin('answerer')}
              >
                <PenLine class="size-3.5" />
                Demo Answerer
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onclick={() => handleDemoLogin('maker')}
              >
                <SlidersHorizontal class="size-3.5" />
                Demo Maker
              </Button>
            </div>
          </div>
        </form>
      </Card>
    </div>
  </main>
</div>
