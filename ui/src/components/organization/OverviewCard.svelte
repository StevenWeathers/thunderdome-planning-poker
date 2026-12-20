<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    /** unique on the page, names the section by its heading */
    id: string;
    title: string;
    /** lays out what is in the card */
    class?: string;
    children: Snippet;
  }

  let { id, title, class: klass = '', children }: Props = $props();
</script>

<section class="mb-8" aria-labelledby={id}>
  <h2 {id} class="mb-3 text-xl font-semibold font-rajdhani uppercase dark:text-white">{title}</h2>
  <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm p-4 {klass}">
    {@render children()}
  </div>
</section>
