<script lang="ts">
  import { untrack } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import { Flag } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import type { ChosenItem } from './CheckinWorkItemPicker.svelte';
  import { loadFlagState, type FlagState } from './flagBlockers';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    /** the work items named under blockers */
    items: ChosenItem[];
    xfetch: ApiClient;
    /** the IDs of those ticked to be flagged */
    ticked: string[];
  }

  let { items, xfetch, ticked = $bindable([]) }: Props = $props();

  const states = new SvelteMap<string, FlagState>();

  $effect(() => {
    const named = items;
    untrack(() => {
      for (const item of named) {
        if (!states.has(item.id)) {
          states.set(item.id, 'unavailable');
          loadFlagState(xfetch, item).then(state => states.set(item.id, state));
        }
      }
    });
  });

  const shown = $derived(items.filter(item => (states.get(item.id) ?? 'unavailable') !== 'unavailable'));
</script>

{#if shown.length > 0}
  <div class="mt-4 space-y-2 text-sm text-slate-700 dark:text-slate-300" data-testid="checkin-blocker-flags">
    {#each shown as item (item.id)}
      {#if states.get(item.id) === 'flagged'}
        <p class="flex items-center gap-2" data-testid="checkin-blocker-flagged">
          <Flag class="h-4 w-4 shrink-0 text-red-600 dark:text-red-400" aria-hidden="true" />
          {$LL.checkinFlagAlready({ key: item.itemKey })}
        </p>
      {:else}
        <label class="flex items-center gap-2">
          <input type="checkbox" class="h-4 w-4 shrink-0" value={item.id} bind:group={ticked} />
          {$LL.checkinFlagItem({ key: item.itemKey })}
        </label>
      {/if}
    {/each}
    {#if shown.some(item => states.get(item.id) === 'offered')}
      <p class="text-slate-600 dark:text-slate-400" data-testid="checkin-flag-note">{$LL.checkinFlagNote()}</p>
    {/if}
  </div>
{/if}
