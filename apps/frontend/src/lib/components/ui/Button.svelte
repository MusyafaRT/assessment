<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLButtonAttributes } from 'svelte/elements';
  import { tv, type VariantProps } from 'tailwind-variants';
  import { cn } from '../../utils';

  const buttonVariants = tv({
    base: 'inline-flex items-center justify-center gap-2 rounded-full text-sm font-medium whitespace-nowrap cursor-pointer transition-colors duration-150 ease-out disabled:pointer-events-none disabled:opacity-50',
    variants: {
      variant: {
        default:
          'border border-transparent bg-primary text-primary-foreground hover:bg-primary-hover active:bg-primary-hover',
        secondary:
          'border border-transparent bg-accent text-accent-foreground hover:bg-accent/80',
        outline:
          'border border-border bg-surface text-foreground hover:bg-muted active:bg-accent',
        ghost:
          'border border-transparent bg-transparent text-muted-foreground hover:bg-muted hover:text-foreground',
        destructive:
          'border border-transparent bg-transparent text-destructive hover:bg-expense-muted',
      },
      size: {
        default: 'min-h-11 px-5 text-sm',
        sm: 'min-h-9 px-3.5 text-xs',
        icon: 'size-11 p-0',
        iconSm: 'size-9 p-0',
      },
    },
    defaultVariants: {
      variant: 'outline',
      size: 'default',
    },
  });

  type Variant = VariantProps<typeof buttonVariants>['variant'];
  type Size = VariantProps<typeof buttonVariants>['size'];

  interface Props extends HTMLButtonAttributes {
    variant?: Variant;
    size?: Size;
    ref?: HTMLButtonElement;
    children?: Snippet;
  }

  let {
    variant = 'outline',
    size = 'default',
    class: className,
    ref = $bindable(),
    children,
    ...restProps
  }: Props = $props();
</script>

<button
  bind:this={ref}
  class={cn(buttonVariants({ variant, size }), className)}
  {...restProps}
>
  {@render children?.()}
</button>
