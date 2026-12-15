<script lang="ts">
  // a short list of pages above the page tree, such as those pinned or lately opened
  interface Props {
    title: string;
    testid: string;
    items: { id: string; title: string; icon?: string }[];
    /** the address of the wiki, a page's is under it */
    basePath: string;
    selected?: string;
  }

  let { title, testid, items, basePath, selected }: Props = $props();
</script>

{#if items.length}
  <section class="mb-2 border-b border-gray-300 pb-2 dark:border-gray-600" data-testid={testid}>
    <h3 class="px-2 text-sm font-semibold text-gray-500 dark:text-gray-400">{title}</h3>
    <ul>
      {#each items as item (item.id)}
        <li>
          <a
            class="block break-words rounded px-2 py-1 {item.id === selected
              ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
              : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
            href="{basePath}/{item.id}"
            aria-current={item.id === selected ? 'page' : undefined}
          >
            {#if item.icon}<span class="me-1" aria-hidden="true">{item.icon}</span>{/if}{item.title}
          </a>
        </li>
      {/each}
    </ul>
  </section>
{/if}
