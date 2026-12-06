<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLLabelAttributes } from 'svelte/elements';
  import { cn } from '../../utils';

  interface Props extends HTMLLabelAttributes {
    children?: Snippet;
  }

  let { class: className, children, ...restProps }: Props = $props();
</script>

<label class={cn('mb-1 block text-sm font-medium text-foreground', className)} {...restProps}>
  {@render children?.()}
</label>
