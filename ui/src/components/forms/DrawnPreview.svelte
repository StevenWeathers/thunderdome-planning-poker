<script lang="ts">
  // What a diagram or an equation being written looks like, drawn after a pause in typing
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    language: string;
    source: string;
  }

  let { language, source }: Props = $props();

  let target = $state<HTMLDivElement>();
  let drawing = $state(false);

  $effect(() => {
    const text = source;
    const kind = language;
    const element = target;
    if (!element) {
      return;
    }
    const labels = {
      diagram: $LL.wikiDiagram(),
      equation: $LL.wikiEquation(),
      failed: (message: string) => $LL.wikiDrawFailed({ message }),
    };
    // a drawing that is out of date by the time it is done is thrown away
    let current = true;
    drawing = true;
    const timer = setTimeout(() => {
      const scratch = document.createElement('div');
      import('./drawn')
        .then(({ drawSource }) => drawSource(scratch, kind, text, labels))
        .then(() => {
          if (current) {
            element.replaceChildren(...scratch.childNodes);
          }
        })
        .catch(() => {})
        .finally(() => {
          if (current) {
            drawing = false;
          }
        });
    }, 400);

    return () => {
      current = false;
      clearTimeout(timer);
    };
  });
</script>

<div
  class="mt-1 overflow-x-auto rounded border border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-900"
  data-testid="drawn-preview"
>
  <div class="mb-1 text-xs font-semibold uppercase text-gray-500 dark:text-gray-400">
    {$LL.richTextDrawnPreview()}
    {#if drawing}<span class="ms-2 font-normal normal-case" role="status">…</span>{/if}
  </div>
  <div bind:this={target} class="rich-content unreset"></div>
</div>
