<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLAttributes } from 'svelte/elements';
  import { cn } from '../../utils';

  interface Props extends HTMLAttributes<HTMLDivElement> {
    children?: Snippet;
  }

  let { class: className, children, ...restProps }: Props = $props();
</script>

<div
  class={cn('rounded-[var(--radius-card)] border border-border bg-card p-4 sm:p-6 text-card-foreground', className)}
  {...restProps}
>
  {@render children?.()}
</div>
