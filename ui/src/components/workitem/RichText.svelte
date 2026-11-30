<script lang="ts">
  interface Props {
    /** HTML the server has sanitized, never anything else */
    html: string;
    class?: string;
    testid?: string;
  }

  let { html, class: klass = '', testid = undefined }: Props = $props();
</script>

<div class="rich-content unreset overflow-x-auto break-words {klass}" data-testid={testid}>{@html html}</div>

<style>
  .rich-content :global([data-mention]) {
    font-weight: 600;
    color: #4f46e5;
  }
  :global(.dark) .rich-content :global([data-mention]) {
    color: #a5b4fc;
  }
  .rich-content :global(img) {
    max-width: 100%;
    height: auto;
  }
  .rich-content :global(table) {
    border-collapse: collapse;
    width: 100%;
  }
  /* cell text is wrapped in paragraphs */
  .rich-content :global(th p),
  .rich-content :global(td p) {
    margin: 0;
  }
  .rich-content :global(th),
  .rich-content :global(td) {
    border: 1px solid #9ca3af;
    padding: 0.25rem 0.5rem;
    text-align: start;
    vertical-align: top;
  }
  .rich-content :global(th) {
    background: rgb(107 114 128 / 0.15);
  }
</style>
