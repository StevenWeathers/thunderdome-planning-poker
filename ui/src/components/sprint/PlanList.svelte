<script lang="ts">
  import { dndzone } from 'svelte-dnd-action';
  import { GripVertical } from '@lucide/svelte';
  import ItemBadge from '../workitem/ItemBadge.svelte';
  import ScoreBadge from '../workitem/ScoreBadge.svelte';
  import ItemAssignees from '../workitem/ItemAssignees.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import ItemDragBadge from '../workitem/ItemDragBadge.svelte';
  import { endItemDrag, itemDrags, startItemDrag } from '../workitem/itemDrags';
  import { claimColor } from '../../claims.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import type { ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    items: WorkItem[];
    lookups: ItemLookups;
    projectId: string;
    /** the accessible name of the list */
    label: string;
    emptyText: string;
    /** where an item can be moved to from here, an empty ID is the backlog */
    destinations: { id: string; name: string }[];
    /** an item was dragged here, or to another place in the list, between these neighbors */
    onDrop: (itemId: string, afterId: string, beforeId: string) => void;
    onMove: (item: WorkItem, destinationId: string) => void;
    /** the IDs of the items chosen, a checkbox is on each row when given */
    selected?: string[];
    onSelect?: (item: WorkItem, checked: boolean) => void;
  }

  let {
    items,
    lookups,
    projectId,
    label,
    emptyText,
    destinations,
    onDrop,
    onMove,
    selected,
    onSelect = () => {},
  }: Props = $props();

  const viewOnly = useViewOnly();

  // dragging shows its own arrangement until the saved one is loaded
  let rows = $derived(items);

  const find = (kind: keyof ItemLookups, id: string | null) => lookups[kind].find(entry => entry.id === id);

  function handleConsider(event: CustomEvent) {
    rows = event.detail.items;
    startItemDrag(event.detail.info.id);
  }

  // both the list left and the one entered finish a drag, only the latter holds the item
  function handleFinalize(event: CustomEvent) {
    endItemDrag();
    const dropped: WorkItem[] = event.detail.items;
    rows = dropped;
    const index = dropped.findIndex(item => item.id === event.detail.info.id);
    if (index < 0 || (dropped.length === items.length && dropped.every((item, at) => item.id === items[at]?.id))) {
      return;
    }
    onDrop(dropped[index].id, dropped[index - 1]?.id ?? '', dropped[index + 1]?.id ?? '');
  }

  function handleChoose(item: WorkItem, event: Event) {
    const select = event.target as HTMLSelectElement;
    const destination = select.value;
    // back to the prompt, the item shows where it is by the list it is in
    select.value = 'stay';
    onMove(item, destination);
  }
</script>

<div class="relative">
  {#if rows.length === 0}
    <p class="pointer-events-none absolute inset-0 flex items-center justify-center text-sm text-gray-500">
      {emptyText}
    </p>
  {/if}
  <ul
    class="min-h-14 divide-y divide-gray-200 rounded dark:divide-gray-700"
    aria-label={label}
    use:dndzone={{
      items: rows,
      type: 'plan-item',
      dragDisabled: viewOnly(),
      dropTargetStyle: {},
      dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500'],
    }}
    onconsider={handleConsider}
    onfinalize={handleFinalize}
  >
    {#each rows as item (item.id)}
      {@const holder = itemDrags.otherHolder(item.id, $user.id)}
      <li
        class="relative flex flex-wrap items-center gap-3 px-3 py-2 focus-within:bg-indigo-50 dark:focus-within:bg-indigo-900/30"
        data-nav-item
        class:cursor-grab={!viewOnly() && !holder}
        class:opacity-60={holder}
        style:outline={holder ? `2px solid ${claimColor(holder.userId)}` : undefined}
        inert={holder ? true : undefined}
        data-dragged-by={holder?.userId}
        data-testid="plan-row"
      >
        {#if holder}
          <ItemDragBadge {holder} />
        {/if}
        {#if !viewOnly()}
          <GripVertical class="h-4 w-4 shrink-0 text-gray-400" aria-hidden="true" />
        {/if}
        {#if selected && !viewOnly()}
          <input
            type="checkbox"
            class="h-4 w-4 shrink-0 cursor-pointer"
            aria-label={$LL.workItemSelect({ key: item.itemKey })}
            checked={selected.includes(item.id)}
            onchange={event => onSelect(item, event.currentTarget.checked)}
          />
        {/if}
        <div class="min-w-0 flex-1">
          <a
            data-nav-link
            class="break-words font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href="{appRoutes.projects}/{projectId}/items/{item.id}"
            draggable="false"
          >
            <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
            {item.title}
          </a>
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
            <ItemBadge entry={find('types', item.typeId)} kind="types" />
            <ItemBadge entry={find('statuses', item.statusId)} kind="statuses" />
            <ScoreBadge score={item.score} />
            {#if item.storyPoints}
              <span>{$LL.workItemStoryPoints()}: {item.storyPoints}</span>
            {/if}
            {#if item.parentId}
              <span>{$LL.workItemParent()}: <span dir="ltr">{item.parentKey}</span></span>
            {/if}
          </div>
        </div>
        <ItemAssignees assignees={item.assignees} />
        {#if !viewOnly()}
        <div class="w-36 shrink-0 text-sm">
          <SelectInput
            value="stay"
            aria-label={$LL.sprintMoveItem({ key: item.itemKey })}
            onchange={(event: Event) => handleChoose(item, event)}
          >
            <option value="stay" disabled>{$LL.sprintMoveTo()}</option>
            {#each destinations as destination (destination.id)}
              <option value={destination.id}>{destination.name}</option>
            {/each}
          </SelectInput>
        </div>
        {/if}
      </li>
    {/each}
  </ul>
</div>
