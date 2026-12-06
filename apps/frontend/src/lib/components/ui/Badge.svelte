<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLAttributes } from 'svelte/elements';
  import { tv, type VariantProps } from 'tailwind-variants';
  import { cn } from '../../utils';

  const badgeVariants = tv({
    base: 'inline-flex items-center gap-1.5 rounded-full px-3 py-0.5 text-xs font-medium whitespace-nowrap',
    variants: {
      variant: {
        secondary: 'bg-muted text-foreground',
        active: 'bg-accent text-accent-foreground',
        success: 'bg-success-muted text-success',
        warning: 'bg-warning-muted text-warning',
        danger: 'bg-expense-muted text-destructive',
      },
    },
    defaultVariants: {
      variant: 'secondary',
    },
  });

  type Variant = VariantProps<typeof badgeVariants>['variant'];

  interface Props extends HTMLAttributes<HTMLSpanElement> {
    variant?: Variant;
    children?: Snippet;
  }

  let {
    variant = 'secondary',
    class: className,
    children,
    ...restProps
  }: Props = $props();
</script>

<span class={cn(badgeVariants({ variant }), className)} {...restProps}>
  {@render children?.()}
</span>
