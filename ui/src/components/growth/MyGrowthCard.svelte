<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    title: string;
    href: string;
    icon: any;
    testid: string;
    /** what is new or needs attention there */
    children?: Snippet;
  }

  let { title, href, icon: Icon, testid, children }: Props = $props();
</script>

<!-- the whole card follows the link in its heading -->
<div
  class="relative rounded-lg bg-white p-4 shadow hover:shadow-md focus-within:ring-2 focus-within:ring-indigo-600 dark:bg-gray-800"
  data-testid="my-growth-{testid}"
>
  <h3 class="flex items-center gap-2 text-lg font-semibold">
    <Icon class="h-5 w-5 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
    <a class="text-blue-600 after:absolute after:inset-0 focus:outline-none dark:text-sky-400" {href}>{title}</a>
  </h3>
  {@render children?.()}
</div>
