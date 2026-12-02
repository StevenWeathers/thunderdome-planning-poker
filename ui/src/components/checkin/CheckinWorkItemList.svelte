<script lang="ts">
  import { Lock, SquareKanban } from '@lucide/svelte';

  import ItemBadge from '../workitem/ItemBadge.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { CheckinWorkItem } from '../../types/team';

  interface Props {
    workItems: CheckinWorkItem[] | undefined;
    /** which of the check-in's fields to show those named under */
    field: CheckinWorkItem['field'];
  }

  let { workItems, field }: Props = $props();

  const named = $derived((workItems ?? []).filter(entry => entry.field === field));
</script>

{#if named.length > 0}
  <ul class="mt-2 flex flex-wrap gap-2" data-testid="checkin-work-items-{field}">
    {#each named as entry (entry.item.id || entry.item.itemKey)}
      <li
        class="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2 py-1 text-sm text-slate-800 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200"
        data-testid="checkin-work-item"
      >
        <SquareKanban class="h-4 w-4 shrink-0" aria-hidden="true" />
        {#if entry.item.restricted}
          <!-- the person can't open it, so only the key is known -->
          <span class="font-mono" dir="ltr">{entry.item.itemKey}</span>
          <span title={$LL.sessionWorkItemRestricted()}>
            <Lock class="h-3.5 w-3.5" aria-hidden="true" />
            <span class="sr-only">{$LL.sessionWorkItemRestricted()}</span>
          </span>
        {:else}
          <!-- a new tab, so that the check-in stays where it is -->
          <a
            class="min-w-0 truncate text-blue-700 hover:underline dark:text-sky-400"
            href="{appRoutes.projects}/{entry.item.projectId}/items/{entry.item.id}"
            target="_blank"
            rel="noopener"
            dir="auto"
            title={entry.item.title}
            aria-label={$LL.sessionWorkItemOpen({ key: entry.item.itemKey, title: entry.item.title })}
            data-testid="checkin-work-item-link"
          >
            <span class="me-1 font-mono font-semibold" dir="ltr">{entry.item.itemKey}</span>{entry.item.title}
          </a>
          <span class="shrink-0 text-xs text-slate-600 dark:text-slate-300">
            <ItemBadge entry={entry.item.status as any} kind="statuses" />
          </span>
        {/if}
      </li>
    {/each}
  </ul>
{/if}
