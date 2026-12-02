<script lang="ts">
  import { readable } from 'svelte/store';
  import { Lock, SquareKanban } from '@lucide/svelte';

  import ItemBadge from '../workitem/ItemBadge.svelte';
  import { itemColorClasses, itemLookupName } from '../workitem/itemLookups';
  import { useIssueLinks } from './issueLinks';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ItemLookup, SessionWorkItem } from '../../types/workitem';

  interface Props {
    /** the action item or story the work item was made from */
    recordId: string;
    /** the key and a dot for the status, for where there isn't room for more */
    compact?: boolean;
  }

  let { recordId, compact = false }: Props = $props();

  const session = useIssueLinks();
  const workItems = session?.workItems ?? readable<SessionWorkItem[]>([]);

  const item = $derived($workItems.find(entry => entry.recordId === recordId)?.item);
  // the status as the lookups show it
  const status = $derived(item ? (item.status as unknown as ItemLookup) : undefined);
</script>

{#if item}
  <span
    class="inline-flex items-center gap-1.5 whitespace-nowrap {compact ? 'text-xs' : 'text-sm'} text-gray-800 dark:text-gray-200"
    data-testid="session-work-item"
  >
    {#if !compact}
      <SquareKanban class="h-4 w-4 shrink-0" aria-hidden="true" />
    {/if}
    {#if item.restricted}
      <!-- the person can't open it, so only the key is known -->
      <span class="font-mono" dir="ltr">{item.itemKey}</span>
      <span title={$LL.sessionWorkItemRestricted()}>
        <Lock class="h-3.5 w-3.5" aria-hidden="true" />
        <span class="sr-only">{$LL.sessionWorkItemRestricted()}</span>
      </span>
    {:else}
      <!-- a new tab, so that the session stays where it is -->
      <a
        class="font-mono font-semibold whitespace-nowrap text-blue-700 hover:underline dark:text-sky-400"
        href="{appRoutes.projects}/{item.projectId}/items/{item.id}"
        target="_blank"
        rel="noopener"
        dir="ltr"
        title={item.title}
        aria-label={$LL.sessionWorkItemOpen({ key: item.itemKey, title: item.title })}
        data-testid="session-work-item-link">{item.itemKey}</a
      >
      {#if compact && status}
        <span
          class="inline-block h-2.5 w-2.5 shrink-0 rounded-full {itemColorClasses[status.color] ?? 'bg-gray-400'}"
          title={itemLookupName(status, 'statuses', $LL)}
          data-testid="session-work-item-status"
        ></span>
        <span class="sr-only">{itemLookupName(status, 'statuses', $LL)}</span>
      {:else}
        <span data-testid="session-work-item-status"><ItemBadge entry={status} kind="statuses" /></span>
      {/if}
    {/if}
  </span>
{/if}
