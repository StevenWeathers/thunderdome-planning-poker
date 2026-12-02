<script module lang="ts">
  /** where a card was put, empty values are left as they are */
  export type ItemMove = { statusId: string; afterId: string; beforeId: string };
</script>

<script lang="ts">
  import { dndzone } from 'svelte-dnd-action';
  import { Plus, Rocket } from '@lucide/svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import ItemBadge from './ItemBadge.svelte';
  import ItemAssignees from './ItemAssignees.svelte';
  import ItemLabels from './ItemLabels.svelte';
  import BlockedBadge from './BlockedBadge.svelte';
  import ItemFlagBadge from './ItemFlagBadge.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { canMoveStatus, itemCategories, itemCategoryName, itemLookupName } from './itemLookups';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import type { ItemCategory, ItemLookups, ItemWorkflow, WorkItem } from '../../types/workitem';

  interface Props {
    items: WorkItem[];
    lookups: ItemLookups;
    /** the rules for moving items between statuses */
    workflows?: ItemWorkflow[];
    projectId: string;
    /** the IDs of the items something is blocking */
    blocked?: Set<string>;
    onMove: (itemId: string, move: ItemMove) => void;
    /** asks for a new item with the status a column gives */
    onCreate: (statusId: string) => void;
  }

  let { items, lookups, workflows = [], projectId, blocked = new Set(), onMove, onCreate }: Props = $props();

  const viewOnly = useViewOnly();

  type Columns = Record<ItemCategory, WorkItem[]>;

  const find = (kind: keyof ItemLookups, id: string | null) => lookups[kind].find(entry => entry.id === id);
  const categoryOf = (item: WorkItem): ItemCategory => find('statuses', item.statusId)?.category || 'todo';
  // a card dropped in another column takes the first status offered there
  // and one the item's workflow lets it move to, when it is dropped
  const statusFor = (category: ItemCategory, item?: WorkItem) =>
    lookups.statuses.find(
      status =>
        status.category === category &&
        !status.hidden &&
        (!item || canMoveStatus(workflows, item.typeId, item.statusId, status.id)),
    );

  // dragging shows its own arrangement until the saved one is loaded
  let columns = $derived(
    Object.fromEntries(
      itemCategories.map(category => [category, items.filter(item => categoryOf(item) === category)]),
    ) as Columns,
  );

  function handleConsider(category: ItemCategory, event: CustomEvent) {
    columns = { ...columns, [category]: event.detail.items };
  }

  // both the column left and the one entered finish a drag, only the latter holds the card
  function handleFinalize(category: ItemCategory, event: CustomEvent) {
    const dropped: WorkItem[] = event.detail.items;
    columns = { ...columns, [category]: dropped };

    const index = dropped.findIndex(item => item.id === event.detail.info.id);
    const item = items.find(other => other.id === event.detail.info.id);
    if (index < 0 || !item) {
      return;
    }

    const move = {
      statusId: '',
      afterId: dropped[index - 1]?.id ?? '',
      beforeId: dropped[index + 1]?.id ?? '',
    };
    if (categoryOf(item) !== category) {
      move.statusId = statusFor(category, item)?.id ?? '';
    } else {
      const before = items.filter(other => categoryOf(other) === category);
      if (dropped.every((other, position) => other.id === before[position]?.id)) {
        return;
      }
    }
    if (move.statusId || move.afterId || move.beforeId) {
      onMove(item.id, move);
    }
  }

  // hidden statuses are only listed for the card already using one
  const statusOptions = (item: WorkItem) =>
    lookups.statuses.filter(
      status =>
        (!status.hidden || status.id === item.statusId) &&
        canMoveStatus(workflows, item.typeId, item.statusId, status.id),
    );
</script>

<div class="grid flex-1 gap-4 md:grid-cols-3">
  {#each itemCategories as category (category)}
    <section
      class="flex flex-col rounded-lg bg-gray-200/60 p-2 dark:bg-gray-800"
      aria-labelledby="board-{category}"
      data-testid="board-column-{category}"
    >
      <div class="flex items-center justify-between gap-2">
        <h2 id="board-{category}" class="px-2 py-1 font-rajdhani text-xl font-semibold uppercase dark:text-white">
          {itemCategoryName(category, $LL)}
          <span class="text-gray-500 dark:text-gray-400">{columns[category].length}</span>
        </h2>
        {#if statusFor(category) && !viewOnly()}
          {@const label = $LL.workItemCreateIn({ column: itemCategoryName(category, $LL) })}
          <button
            type="button"
            class="rounded p-1 text-gray-600 hover:bg-gray-300 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:text-gray-300 dark:hover:bg-gray-700"
            aria-label={label}
            title={label}
            onclick={() => onCreate(statusFor(category)?.id ?? '')}
          >
            <Plus class="h-5 w-5" aria-hidden="true" />
          </button>
        {/if}
      </div>
      {#if !statusFor(category)}
        <p class="px-2 text-sm text-gray-500 dark:text-gray-400">{$LL.workItemBoardNoStatus()}</p>
      {/if}
      <ul
        class="flex min-h-24 flex-1 flex-col gap-2 rounded p-1"
        aria-label={itemCategoryName(category, $LL)}
        use:dndzone={{
          items: columns[category],
          type: 'board-item',
          dragDisabled: viewOnly(),
          dropFromOthersDisabled: !statusFor(category),
          dropTargetStyle: {},
          dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500'],
        }}
        onconsider={event => handleConsider(category, event)}
        onfinalize={event => handleFinalize(category, event)}
      >
        {#each columns[category] as item (item.id)}
          <li
            class="rounded-lg bg-white p-3 text-gray-800 shadow dark:bg-gray-700 dark:text-gray-200"
            class:cursor-grab={!viewOnly()}
            data-testid="board-card"
          >
            <a
              class="block break-words font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
              href="{appRoutes.projects}/{projectId}/items/{item.id}"
              draggable="false"
            >
              <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
              {item.title}
            </a>
            <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-300">
              {#if blocked.has(item.id)}
                <BlockedBadge />
              {/if}
              {#if item.flag}
                <ItemFlagBadge reason={item.flag.reason} />
              {/if}
              <ItemBadge entry={find('types', item.typeId)} kind="types" />
              <ItemBadge entry={find('priorities', item.priorityId)} kind="priorities" />
              {#if item.releaseName}
                <span class="inline-flex items-center gap-1" data-testid="item-release">
                  <Rocket class="h-3.5 w-3.5" aria-hidden="true" />
                  {item.releaseName}
                </span>
              {/if}
              {#if item.assignees.length}
                <div class="ms-auto"><ItemAssignees assignees={item.assignees} /></div>
              {/if}
            </div>
            {#if item.labels?.length}
              <div class="mt-2"><ItemLabels labels={item.labels} /></div>
            {/if}
            <div class="mt-2 text-sm">
              <SelectInput
                disabled={viewOnly()}
                value={item.statusId}
                aria-label={$LL.workItemBoardStatusOf({ key: item.itemKey })}
                onchange={(event: Event) =>
                  onMove(item.id, {
                    statusId: (event.target as HTMLSelectElement).value,
                    afterId: '',
                    beforeId: '',
                  })}
              >
                {#each statusOptions(item) as status (status.id)}
                  <option value={status.id}>{itemLookupName(status, 'statuses', $LL)}</option>
                {/each}
              </SelectInput>
            </div>
          </li>
        {/each}
      </ul>
    </section>
  {/each}
</div>
