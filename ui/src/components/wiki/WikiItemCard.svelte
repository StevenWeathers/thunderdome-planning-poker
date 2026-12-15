<script lang="ts">
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { embedItemName } from './workItemEmbeds';
  import type { WikiLinkedItem } from '../../types/wiki';

  // a work item shown in a page, read when the page was opened
  interface Props {
    item: WikiLinkedItem;
  }

  let { item }: Props = $props();

  const category = $derived(
    item.statusCategory === 'done'
      ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200'
      : item.statusCategory === 'in_progress'
        ? 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200'
        : 'bg-gray-200 text-gray-800 dark:bg-gray-700 dark:text-gray-200',
  );
</script>

<a
  class="not-prose my-2 flex flex-wrap items-center gap-x-3 gap-y-1 rounded border border-gray-300 bg-white px-3 py-2 no-underline hover:bg-gray-50 dark:border-gray-600 dark:bg-gray-800 dark:hover:bg-gray-700"
  href="{appRoutes.projects}/{item.projectId}/items/{item.id}"
  data-testid="wiki-item-card"
>
  <span class="font-semibold text-indigo-700 dark:text-indigo-300" dir="ltr">{item.key}</span>
  <span class="min-w-0 flex-1 break-words text-gray-900 dark:text-gray-100">{item.title}</span>
  <span class="rounded px-2 py-0.5 text-sm {category}" data-testid="wiki-item-card-status"
    >{embedItemName(item, 'status', $LL)}</span
  >
  {#if item.priority}
    <span class="text-sm text-gray-600 dark:text-gray-400"
      >{$LL.workItemPriority()}: {embedItemName(item, 'priority', $LL)}</span
    >
  {/if}
  {#if item.assignees?.length}
    <span class="text-sm text-gray-600 dark:text-gray-400">{item.assignees.join(', ')}</span>
  {/if}
</a>
