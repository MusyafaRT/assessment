<script lang="ts">
  import Button from '../lib/components/ui/Button.svelte';

  interface Props {
    label: string;
    confirmLabel?: string;
    cancelLabel?: string;
    prompt?: string;
    small?: boolean;
    disabled?: boolean;
    onConfirm: () => void;
  }

  let {
    label,
    confirmLabel = 'Yes',
    cancelLabel = 'Cancel',
    prompt = 'Sure?',
    small = false,
    disabled = false,
    onConfirm,
  }: Props = $props();

  let confirming = $state(false);
</script>

{#if confirming}
  <span class="inline-flex items-center gap-1.5 text-sm text-foreground" role="group" aria-label={prompt}>
    <span>{prompt}</span>
    <Button
      type="button"
      variant="destructive"
      size="sm"
      onclick={() => {
        confirming = false;
        onConfirm();
      }}
    >
      {confirmLabel}
    </Button>
    <Button
      type="button"
      variant="ghost"
      size="sm"
      onclick={() => (confirming = false)}
    >
      {cancelLabel}
    </Button>
  </span>
{:else}
  <Button
    type="button"
    variant="destructive"
    size={small ? 'sm' : 'default'}
    {disabled}
    onclick={() => (confirming = true)}
  >
    {label}
  </Button>
{/if}
