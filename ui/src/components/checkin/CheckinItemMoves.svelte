<script lang="ts">
  import { untrack } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';

  import LL from '../../i18n/i18n-svelte';
  import { itemLookupName } from '../workitem/itemLookups';
  import type { ChosenItem } from './CheckinWorkItemPicker.svelte';
  import { loadMove, type Move, type MoveTarget } from './moveItems';
  import type { ApiClient } from '../../types/apiclient';
  import type { ItemLookup } from '../../types/workitem';

  interface Props {
    items: ChosenItem[];
    target: MoveTarget;
    xfetch: ApiClient;
    /** the moves ticked */
    moves: Move[];
  }

  let { items, target, xfetch, moves = $bindable([]) }: Props = $props();

  const statuses = new SvelteMap<string, ItemLookup | null>();
  let ticked = $state<string[]>([]);

  $effect(() => {
    const named = items;
    untrack(() => {
      for (const item of named) {
        if (!statuses.has(item.id)) {
          statuses.set(item.id, null);
          loadMove(xfetch, item, target).then(status => statuses.set(item.id, status));
        }
      }
    });
  });

  const shown = $derived(items.filter(item => statuses.get(item.id)));

  $effect(() => {
    moves = shown
      .filter(item => ticked.includes(item.id))
      .map(item => ({ item, statusId: statuses.get(item.id)!.id }));
  });
</script>

{#if shown.length > 0}
  <div class="mt-4 space-y-2 text-sm text-slate-700 dark:text-slate-300" data-testid="checkin-moves-{target}">
    {#each shown as item (item.id)}
      <label class="flex items-center gap-2">
        <input type="checkbox" class="h-4 w-4 shrink-0" value={item.id} bind:group={ticked} />
        {$LL.checkinMoveTo({ key: item.itemKey, status: itemLookupName(statuses.get(item.id)!, 'statuses', $LL) })}
      </label>
    {/each}
  </div>
{/if}
