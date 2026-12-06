<script lang="ts">
  import { X } from 'lucide-svelte';
  import type { Snippet } from 'svelte';
  import Button from './Button.svelte';

  interface Props {
    open: boolean;
    title: string;
    description?: string;
    onClose: () => void;
    children?: Snippet;
  }

  let { open, title, description, onClose, children }: Props = $props();

  const titleId = 'modal-dialog-title';

  function handleKeydown(e: KeyboardEvent) {
    if (open && e.key === 'Escape') {
      e.preventDefault();
      onClose();
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-foreground/40 p-4"
    role="presentation"
    onclick={(e) => {
      if (e.target === e.currentTarget) onClose();
    }}
  >
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
      class="max-h-[85dvh] w-full max-w-[480px] overflow-y-auto rounded-[var(--radius-card)] border border-border bg-card p-5 text-card-foreground sm:p-6"
    >
      <div
        class="mb-4 flex items-start justify-between gap-3 border-b border-divider pb-3"
      >
        <div>
          <h2 id={titleId}>{title}</h2>
          {#if description}
            <p class="mt-0.5 text-xs text-muted-foreground">{description}</p>
          {/if}
        </div>
        <Button
          type="button"
          variant="ghost"
          size="iconSm"
          aria-label="Close dialog"
          onclick={onClose}
        >
          <X class="size-4" />
        </Button>
      </div>

      {@render children?.()}
    </div>
  </div>
{/if}
