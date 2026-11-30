<script lang="ts">
  import ItemBadge from './ItemBadge.svelte';
  import { formatReleaseDate } from '../release/releases';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import type { FoundItem } from '../../types/workitem';

  interface Props {
    item: FoundItem;
    /** why a search found it, when not by its key or title */
    note?: string;
    snippet?: string;
    onOpen?: () => void;
  }

  let { item, note = '', snippet = '', onOpen = () => {} }: Props = $props();
</script>

<div class="min-w-0" data-testid="found-item">
  <a
    class="break-words font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
    href="{appRoutes.projects}/{item.projectId}/items/{item.id}"
    onclick={onOpen}
  >
    <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
    {item.title}
  </a>
  <div class="mt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
    <span class="font-semibold">{item.projectName}</span>
    <ItemBadge entry={item.type as any} kind="types" />
    <ItemBadge entry={item.status as any} kind="statuses" />
    {#if item.priority}
      <ItemBadge entry={item.priority as any} kind="priorities" />
    {/if}
    {#if item.sprintName}
      <span>{item.sprintName}</span>
    {/if}
    {#if item.endDate}
      <span>{$LL.itemDue({ date: formatReleaseDate(item.endDate) })}</span>
    {/if}
    {#if item.archived}
      <span class="text-amber-700 dark:text-amber-300">{$LL.workItemLinkArchived()}</span>
    {/if}
  </div>
  {#if snippet}
    <p class="mt-1 break-words text-sm text-gray-600 dark:text-gray-400">
      <span class="font-semibold">{note}:</span>
      <bdi>{snippet}</bdi>
    </p>
  {/if}
</div>
