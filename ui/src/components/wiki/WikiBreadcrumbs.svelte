<script lang="ts">
  import { ChevronRight } from '@lucide/svelte';
  import { ancestry } from './treeOrder';
  import LL from '../../i18n/i18n-svelte';

  import type { WikiPageSummary } from '../../types/wiki';

  // the pages above the one open, each a way back to it, as a trail from the top of the wiki
  interface Props {
    pages: WikiPageSummary[];
    pageId: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
  }

  let { pages, pageId, basePath }: Props = $props();

  const trail = $derived(ancestry(pages, pageId));
</script>

{#if trail.length > 1}
  <nav class="mb-2 text-sm text-gray-600 dark:text-gray-400" aria-label={$LL.wikiBreadcrumb()} data-testid="wiki-breadcrumbs">
    <ol class="flex flex-wrap items-center gap-x-1">
      {#each trail as page, at (page.id)}
        <li class="flex min-w-0 items-center gap-1">
          {#if at < trail.length - 1}
            <a class="break-words text-blue-600 hover:underline dark:text-sky-400" href="{basePath}/{page.id}">
              {#if page.icon}<span class="me-1" aria-hidden="true">{page.icon}</span>{/if}{page.title}
            </a>
            <ChevronRight class="h-4 w-4 shrink-0 rtl:rotate-180" aria-hidden="true" />
          {:else}
            <span class="break-words" aria-current="page">{page.title}</span>
          {/if}
        </li>
      {/each}
    </ol>
  </nav>
{/if}
