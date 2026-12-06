<script lang="ts">
  import type { HTMLInputAttributes } from 'svelte/elements';
  import { cn } from '../../utils';

  interface Props extends HTMLInputAttributes {
    ref?: HTMLInputElement;
    value?: string | number;
  }

  let {
    class: className,
    ref = $bindable(),
    value = $bindable(),
    ...restProps
  }: Props = $props();
</script>

<input
  bind:this={ref}
  bind:value
  class={cn(
    'min-h-11 w-full rounded-[var(--radius-chip)] border border-input bg-surface px-3 py-2 text-base text-foreground placeholder:text-muted-foreground transition-colors duration-150 ease-out hover:border-primary aria-[invalid=true]:border-destructive',
    className
  )}
  {...restProps}
/>
