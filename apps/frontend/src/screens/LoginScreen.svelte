<script lang="ts">
  import { Moon, PenLine, SlidersHorizontal, Sun } from 'lucide-svelte';
  import Button from '../lib/components/ui/Button.svelte';
  import Card from '../lib/components/ui/Card.svelte';
  import Input from '../lib/components/ui/Input.svelte';
  import Label from '../lib/components/ui/Label.svelte';
  import { authStore } from '../stores';
  import { theme } from '../lib/theme.svelte';
  import type { SessionUser, UserRole } from '../types';

  interface Props {
    onLoginSuccess: (user: SessionUser) => void;
  }

  let { onLoginSuccess }: Props = $props();

  let mode = $state<'login' | 'register'>('login');
  let role = $state<UserRole>('answerer');
  let fullName = $state('');
  let email = $state('');
  let password = $state('');
  let fullNameError = $state('');
  let emailError = $state('');
  let passwordError = $state('');
  let authError = $state('');
  let submitting = $state(false);

  let fullNameEl: HTMLInputElement | undefined = $state();
  let emailEl: HTMLInputElement | undefined = $state();
  let passwordEl: HTMLInputElement | undefined = $state();

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    let valid = true;
    authError = '';

    if (mode === 'register' && !fullName.trim()) {
      fullNameError = 'Enter your full name.';
      fullNameEl?.focus();
      valid = false;
    } else {
      fullNameError = '';
    }

    if (!email.trim() || !email.includes('@')) {
      emailError = 'Enter a valid email address.';
      if (valid) emailEl?.focus();
      valid = false;
    } else {
      emailError = '';
    }

    if (!password.trim() || (mode === 'register' && password.trim().length < 8)) {
      passwordError =
        mode === 'register'
          ? 'Password must be at least 8 characters.'
          : 'Enter your password.';
      if (valid) passwordEl?.focus();
      valid = false;
    } else {
      passwordError = '';
    }

    if (!valid) return;

    submitting = true;
    try {
      const user =
        mode === 'register'
          ? await authStore.registerAndLogin(
              email.trim(),
              fullName.trim(),
              password,
              role
            )
          : await authStore.loginWithCredentials(email.trim(), password, role);
      onLoginSuccess(user);
    } catch (err) {
      authError = err instanceof Error ? err.message : 'Authentication failed.';
    } finally {
      submitting = false;
    }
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
          <div class="mb-4 flex items-center justify-between gap-2">
            <h1 id="h-login">{mode === 'login' ? 'Sign in' : 'Create account'}</h1>
            <button
              type="button"
              class="cursor-pointer text-xs font-medium text-primary hover:underline"
              onclick={() => {
                mode = mode === 'login' ? 'register' : 'login';
                authError = '';
              }}
            >
              {mode === 'login' ? 'Need an account?' : 'Back to sign in'}
            </button>
          </div>
          <p class="mb-5 text-sm text-muted-foreground">
            Select your workspace view and enter your credentials.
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
            {#if mode === 'register'}
              <div>
                <Label for="login-fullname">Full name</Label>
                <Input
                  bind:ref={fullNameEl}
                  id="login-fullname"
                  type="text"
                  autocomplete="name"
                  placeholder="John Doe"
                  bind:value={fullName}
                  aria-invalid={fullNameError ? 'true' : undefined}
                  oninput={() => {
                    if (fullNameError) fullNameError = '';
                  }}
                />
                {#if fullNameError}
                  <p class="field-error" role="alert">{fullNameError}</p>
                {/if}
              </div>
            {/if}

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

          {#if authError}
            <p class="mt-4 rounded-[var(--radius-chip)] border border-destructive/40 bg-destructive/10 px-3 py-2 text-xs text-destructive" role="alert">
              {authError}
            </p>
          {/if}

          <Button type="submit" variant="default" class="mt-6 w-full" disabled={submitting}>
            {#if submitting}
              Connecting...
            {:else if mode === 'register'}
              Create account &amp; enter as {role === 'answerer' ? 'Answerer' : 'Assessment Maker'}
            {:else}
              Sign in as {role === 'answerer' ? 'Answerer' : 'Assessment Maker'}
            {/if}
          </Button>
        </form>
      </Card>
    </div>
  </main>
</div>
