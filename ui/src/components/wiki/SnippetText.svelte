<script lang="ts">
  import { snippetParts } from './snippet';

  // text around the words a search found, with those words marked. It is only ever text, never HTML.
  interface Props {
    text: string;
    class?: string;
  }

  let { text, class: klass = '' }: Props = $props();

  const parts = $derived(snippetParts(text));
</script>

<span class={klass}>{#each parts as part}{#if part.mark}<mark
        class="rounded bg-yellow-200 px-0.5 text-inherit dark:bg-yellow-700">{part.text}</mark
      >{:else}{part.text}{/if}{/each}</span
>
