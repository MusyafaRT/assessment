<script lang="ts">
  import katex from 'katex';
  import 'katex/dist/katex.min.css';
  import { marked } from 'marked';

  interface Props {
    text: string;
    inline?: boolean;
    class?: string;
  }

  let { text, inline = false, class: className = '' }: Props = $props();

  function renderMarkdownMath(input: string, isInline: boolean): string {
    if (!input) return '';

    const mathBlocks: string[] = [];
    const stash = (rendered: string) => {
      const idx = mathBlocks.length;
      mathBlocks.push(rendered);
      return `@@MATH_${idx}@@`;
    };

    // 1. Render block math $$...$$
    let processed = input.replace(/\$\$([\s\S]+?)\$\$/g, (_, expr: string) => {
      try {
        return stash(
          katex.renderToString(expr.trim(), {
            displayMode: !isInline,
            throwOnError: false,
          })
        );
      } catch {
        return expr;
      }
    });

    // 2. Render inline math $...$
    processed = processed.replace(
      /(?<!\\)\$([^$\n]+?)(?<!\\)\$/g,
      (_, expr: string) => {
        try {
          return stash(
            katex.renderToString(expr.trim(), {
              displayMode: false,
              throwOnError: false,
            })
          );
        } catch {
          return expr;
        }
      }
    );

    // 3. Parse Markdown
    const html = isInline
      ? (marked.parseInline(processed) as string)
      : (marked.parse(processed, { breaks: true }) as string);

    // 4. Restore KaTeX HTML
    return html.replace(/@@MATH_(\d+)@@/g, (_, idx: string) => {
      return mathBlocks[Number(idx)] ?? '';
    });
  }

  const renderedHtml = $derived(renderMarkdownMath(text, inline));
</script>

{#if inline}
  <span class={className}>{@html renderedHtml}</span>
{:else}
  <div class="markdown-math {className}">{@html renderedHtml}</div>
{/if}

<style>
  .markdown-math :global(p) {
    margin: 0;
  }
  .markdown-math :global(p + p) {
    margin-top: 0.5rem;
  }
  .markdown-math :global(ul),
  .markdown-math :global(ol) {
    margin: 0.25rem 0 0.25rem 1.25rem;
  }
</style>
