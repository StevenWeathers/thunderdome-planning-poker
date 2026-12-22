<script lang="ts">
  import { onMount } from 'svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import { embedItemName, type EmbedColumn, type EmbedTable } from './workItemEmbeds';
  import type { WikiEmbeddedItem } from '../../types/wiki';

  // a table of a project's work items in a page, read when the page is opened
  interface Props {
    table: EmbedTable;
    apiPrefix: string;
    xfetch: (path: string, options?: any) => Promise<any>;
    /** called once the items have been read, or couldn't be */
    onSettled?: () => void;
  }

  let { table, apiPrefix, xfetch, onSettled }: Props = $props();

  let items = $state.raw<WikiEmbeddedItem[] | null>(null);
  let failed = $state(false);

  const headings = $derived<Record<EmbedColumn, string>>({
    key: $LL.wikiItemsKey(),
    title: $LL.workItemTitle(),
    status: $LL.workItemStatus(),
    type: $LL.workItemType(),
    priority: $LL.workItemPriority(),
    assignee: $LL.assignees(),
    sprint: $PL.workItemSprint(),
    release: $LL.workItemRelease(),
  });

  function cell(item: WikiEmbeddedItem, column: EmbedColumn) {
    if (column === 'status' || column === 'type' || column === 'priority') {
      return embedItemName(item, column, $LL);
    }

    return column === 'assignee' ? item.assignees.join(', ') : item[column as 'key' | 'title' | 'sprint' | 'release'];
  }

  onMount(() => {
    const query = new URLSearchParams(table.query).toString();
    xfetch(`${apiPrefix}/wiki/items?${query}`)
      .then((response: Response) => response.json())
      .then((result: { data: WikiEmbeddedItem[] }) => (items = result.data))
      // whatever the reason, the reader is told no more than that
      .catch(() => (failed = true))
      .finally(() => onSettled?.());

    // one taken away before its items came has nothing more to wait for
    return () => onSettled?.();
  });
</script>

<div class="not-prose my-3 overflow-x-auto" data-testid="wiki-item-table">
  {#if failed}
    <p class="text-gray-500 dark:text-gray-400" data-testid="wiki-item-table-unavailable">
      {$LL.wikiItemsUnavailable()}
    </p>
  {:else if !items}
    <p class="text-gray-500 dark:text-gray-400">{$LL.wikiItemsLoading()}</p>
  {:else if !items.length}
    <p class="text-gray-500 dark:text-gray-400">{$LL.wikiItemsNone()}</p>
  {:else}
    <table class="w-full border-collapse text-start text-sm" aria-label={$LL.wikiItemsTable()}>
      <thead>
        <tr class="border-b border-gray-300 dark:border-gray-600">
          {#each table.columns as column (column)}
            <th class="px-2 py-1 text-start font-semibold">{headings[column]}</th>
          {/each}
        </tr>
      </thead>
      <tbody>
        {#each items as item (item.id)}
          <tr class="border-b border-gray-200 dark:border-gray-700" data-testid="wiki-item-row">
            {#each table.columns as column (column)}
              <td class="px-2 py-1 align-top">
                {#if column === 'key'}
                  <a
                    class="font-semibold text-indigo-700 dark:text-indigo-300"
                    href="{appRoutes.projects}/{item.projectId}/items/{item.id}"
                    dir="ltr">{item.key}</a
                  >
                {:else}
                  {cell(item, column)}
                {/if}
              </td>
            {/each}
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>
