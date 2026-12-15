<script lang="ts">
  import { sortedChildren } from './treeOrder';
  import LL from '../../i18n/i18n-svelte';

  import type { WikiPageSummary } from '../../types/wiki';

  // the pages under a page, listed below its text when the page asks for it, in the order it chose
  interface Props {
    pages: WikiPageSummary[];
    pageId: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
  }

  let { pages, pageId, basePath }: Props = $props();

  const subpages = $derived(sortedChildren(pages, pageId));
</script>

{#if subpages.length}
  <section class="mt-8 border-t border-gray-300 pt-3 dark:border-gray-600" data-testid="wiki-subpages">
    <h3 class="mb-1 font-semibold dark:text-white">{$LL.wikiSubpages()}</h3>
    <ul>
      {#each subpages as subpage (subpage.id)}
        <li>
          <a class="break-words text-blue-600 hover:underline dark:text-sky-400" href="{basePath}/{subpage.id}">
            {#if subpage.icon}<span class="me-1" aria-hidden="true">{subpage.icon}</span>{/if}{subpage.title}
          </a>
        </li>
      {/each}
    </ul>
  </section>
{/if}
