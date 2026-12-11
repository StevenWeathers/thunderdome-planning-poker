<script lang="ts">
  import { readable } from 'svelte/store';
  import { SquareKanban } from '@lucide/svelte';

  import { useIssueLinks } from './issueLinks';
  import LL from '../../i18n/i18n-svelte';

  import type { SessionWorkItem } from '../../types/workitem';

  const session = useIssueLinks();
  const workItems = session?.workItems ?? readable<SessionWorkItem[]>([]);

  // what the person can't open is left out, as its progress isn't known to them, and so is what was closed without
  // being delivered
  const known = $derived($workItems.filter(entry => !entry.item.restricted && !entry.item.status.notDelivered));
  const done = $derived(known.filter(entry => entry.item.status.category === 'done').length);
  const percent = $derived(known.length ? Math.round((done / known.length) * 100) : 0);
</script>

{#if known.length > 0}
  <div
    class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300"
    data-testid="session-work-item-progress"
  >
    <SquareKanban class="h-4 w-4 shrink-0" aria-hidden="true" />
    <span>{$LL.sessionWorkItemProgress({ done, total: known.length })}</span>
    <div
      class="h-2 w-24 overflow-hidden rounded-full bg-gray-300 dark:bg-gray-600"
      role="progressbar"
      aria-label={$LL.sessionWorkItemProgress({ done, total: known.length })}
      aria-valuemin="0"
      aria-valuemax="100"
      aria-valuenow={percent}
    >
      <div class="h-full bg-green-600 dark:bg-lime-400" style="width: {percent}%"></div>
    </div>
  </div>
{/if}
