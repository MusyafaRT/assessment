<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLSelectAttributes } from 'svelte/elements';
  import { cn } from '../../utils';

  interface Props extends HTMLSelectAttributes {
    ref?: HTMLSelectElement;
    value?: string | number;
    children?: Snippet;
  }

  let {
    class: className,
    ref = $bindable(),
    value = $bindable(),
    children,
    ...restProps
  }: Props = $props();
</script>

<select
  bind:this={ref}
  bind:value
  class={cn(
    'min-h-11 w-full rounded-[var(--radius-chip)] border border-input bg-surface px-3 py-2 text-base text-foreground transition-colors duration-150 ease-out hover:border-primary aria-[invalid=true]:border-destructive',
    className
  )}
  {...restProps}
>
  {@render children?.()}
</select>
