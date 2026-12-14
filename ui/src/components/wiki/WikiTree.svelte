<script lang="ts">
  import type { WikiPageSummary } from '../../types/wiki';

  interface Props {
    /** every page, in order among their siblings */
    pages: WikiPageSummary[];
    /** the address of the wiki, a page's is under it */
    basePath: string;
    selected?: string;
  }

  let { pages, basePath, selected }: Props = $props();

  const children = (parentId: string | null) => pages.filter(page => page.parentId === parentId);
</script>

{#snippet level(parentId: string | null)}
  <ul class={parentId ? 'ms-4' : ''}>
    {#each children(parentId) as page (page.id)}
      <li>
        <a
          class="block break-words rounded px-2 py-1 {page.id === selected
            ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
            : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
          href="{basePath}/{page.id}"
          aria-current={page.id === selected ? 'page' : undefined}
        >
          {#if page.icon}<span class="me-1" aria-hidden="true">{page.icon}</span>{/if}{page.title}
        </a>
        {#if children(page.id).length}
          {@render level(page.id)}
        {/if}
      </li>
    {/each}
  </ul>
{/snippet}

{@render level(null)}
