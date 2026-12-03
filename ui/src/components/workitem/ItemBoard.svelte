<script module lang="ts">
  /** where a card was put, empty values are left as they are */
  export type ItemMove = { statusId: string; afterId: string; beforeId: string };
</script>

<script lang="ts">
  import { dndzone } from 'svelte-dnd-action';
  import { ChevronDown, ChevronRight, Plus, Rocket } from '@lucide/svelte';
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
  import type {
    BoardLimits,
    BoardSwimlane,
    ItemCategory,
    ItemLookups,
    ItemWorkflow,
    WorkItem,
  } from '../../types/workitem';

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
    /** the most cards each column should hold, a warning only */
    limits?: BoardLimits;
    /** what the rows are, none for a single set of columns */
    swimlane?: BoardSwimlane;
  }

  let {
    items,
    lookups,
    workflows = [],
    projectId,
    blocked = new Set(),
    onMove,
    onCreate,
    limits = {},
    swimlane = '',
  }: Props = $props();

  const viewOnly = useViewOnly();

  /** a row of the board: the cards of one assignee or epic, or all of them */
  type Lane = { key: string; name: string; items: WorkItem[] };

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

  // a card with more than one assignee is in the row of the first, the rest that of nobody or of no epic
  const lanes = $derived.by((): Lane[] => {
    if (!swimlane) {
      return [{ key: '', name: '', items }];
    }
    const groups = new Map<string, Lane>();
    const none: Lane = { key: 'none', name: '', items: [] };
    for (const item of items) {
      const owner = swimlane === 'assignee' ? item.assignees[0] : null;
      const key = swimlane === 'assignee' ? owner?.id : item.parentId;
      if (!key) {
        none.items.push(item);
        continue;
      }
      if (!groups.has(key)) {
        const name = owner ? owner.name : `${item.parentKey}${item.parentTitle ? ` ${item.parentTitle}` : ''}`;
        groups.set(key, { key, name, items: [] });
      }
      groups.get(key)?.items.push(item);
    }
    const named = [...groups.values()].sort((a, b) => a.name.localeCompare(b.name));
    none.name = swimlane === 'assignee' ? $LL.workItemBoardLaneUnassigned() : $LL.workItemBoardLaneNoEpic();

    return none.items.length ? [...named, none] : named;
  });

  // dragging shows its own arrangement until the saved one is loaded
  let columns = $derived(
    Object.fromEntries(
      lanes.flatMap(lane =>
        itemCategories.map(category => [
          `${lane.key}|${category}`,
          lane.items.filter(item => categoryOf(item) === category),
        ]),
      ),
    ) as Record<string, WorkItem[]>,
  );

  // a column's cards in every row
  const total = (category: ItemCategory) =>
    lanes.reduce((sum, lane) => sum + (columns[`${lane.key}|${category}`]?.length ?? 0), 0);

  const limitState = (category: ItemCategory): '' | 'at' | 'over' => {
    const limit = limits[category];
    if (!limit) {
      return '';
    }
    const count = total(category);

    return count > limit ? 'over' : count === limit ? 'at' : '';
  };

  let collapsed = $state(new Set<string>());

  function toggleLane(key: string) {
    const next = new Set(collapsed);
    if (!next.delete(key)) {
      next.add(key);
    }
    collapsed = next;
  }

  function handleConsider(lane: Lane, category: ItemCategory, event: CustomEvent) {
    columns = { ...columns, [`${lane.key}|${category}`]: event.detail.items };
  }

  // both the column left and the one entered finish a drag, only the latter holds the card
  function handleFinalize(lane: Lane, category: ItemCategory, event: CustomEvent) {
    const dropped: WorkItem[] = event.detail.items;
    columns = { ...columns, [`${lane.key}|${category}`]: dropped };

    const index = dropped.findIndex(item => item.id === event.detail.info.id);
    const item = lane.items.find(other => other.id === event.detail.info.id);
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
      const before = lane.items.filter(other => categoryOf(other) === category);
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

{#snippet columnHeader(category: ItemCategory)}
  {@const limit = limits[category]}
  {@const state = limitState(category)}
  <div class="flex items-center justify-between gap-2">
    <h2 id="board-{category}" class="px-2 py-1 font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {itemCategoryName(category, $LL)}
      <span
        class="text-gray-500 dark:text-gray-400"
        class:text-amber-700={state === 'at'}
        class:dark:text-amber-300={state === 'at'}
        class:text-red-700={state === 'over'}
        class:dark:text-red-300={state === 'over'}
        data-testid="board-count-{category}"
        data-limit-state={state}
      >
        {total(category)}{#if limit}/{limit}{/if}
      </span>
      {#if state}
        <span class="sr-only" role="status">
          {state === 'over' ? $LL.workItemBoardLimitOver({ limit: limit ?? 0 }) : $LL.workItemBoardLimitAt({ limit: limit ?? 0 })}
        </span>
      {/if}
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
{/snippet}

{#snippet card(item: WorkItem)}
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
{/snippet}

{#snippet cards(lane: Lane, category: ItemCategory)}
  <!-- a card can only be dropped in its own row, as moving it between rows would change who or what it belongs to -->
  <ul
    class="flex min-h-24 flex-1 flex-col gap-2 rounded p-1"
    aria-label={swimlane ? `${lane.name}: ${itemCategoryName(category, $LL)}` : itemCategoryName(category, $LL)}
    use:dndzone={{
      items: columns[`${lane.key}|${category}`] ?? [],
      type: `board-item-${lane.key}`,
      dragDisabled: viewOnly(),
      dropFromOthersDisabled: !statusFor(category),
      dropTargetStyle: {},
      dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500'],
    }}
    onconsider={event => handleConsider(lane, category, event)}
    onfinalize={event => handleFinalize(lane, category, event)}
  >
    {#each columns[`${lane.key}|${category}`] ?? [] as item (item.id)}
      {@render card(item)}
    {/each}
  </ul>
{/snippet}

{#if !swimlane}
  <div class="grid flex-1 gap-4 md:grid-cols-3">
    {#each itemCategories as category (category)}
      <section
        class="flex flex-col rounded-lg bg-gray-200/60 p-2 dark:bg-gray-800"
        aria-labelledby="board-{category}"
        data-testid="board-column-{category}"
      >
        {@render columnHeader(category)}
        {@render cards(lanes[0], category)}
      </section>
    {/each}
  </div>
{:else}
  <div class="flex-1 space-y-4" data-testid="board-swimlanes">
    <div class="grid gap-4 md:grid-cols-3">
      {#each itemCategories as category (category)}
        <div class="rounded-lg bg-gray-200/60 p-2 dark:bg-gray-800" data-testid="board-column-{category}-header">
          {@render columnHeader(category)}
        </div>
      {/each}
    </div>
    {#each lanes as lane (lane.key)}
      {@const open = !collapsed.has(lane.key)}
      <section aria-label={lane.name} data-testid="board-lane">
        <h3 class="mb-2">
          <button
            type="button"
            class="flex items-center gap-1 rounded px-1 font-semibold text-gray-800 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:text-gray-200"
            aria-expanded={open}
            onclick={() => toggleLane(lane.key)}
          >
            {#if open}
              <ChevronDown class="h-5 w-5" aria-hidden="true" />
            {:else}
              <ChevronRight class="h-5 w-5 rtl:rotate-180" aria-hidden="true" />
            {/if}
            {lane.name}
            <span class="font-normal text-gray-500 dark:text-gray-400">{lane.items.length}</span>
          </button>
        </h3>
        {#if open}
          <div class="grid gap-4 md:grid-cols-3">
            {#each itemCategories as category (category)}
              <div class="flex flex-col rounded-lg bg-gray-200/60 p-2 dark:bg-gray-800" data-testid="board-lane-{category}">
                {@render cards(lane, category)}
              </div>
            {/each}
          </div>
        {/if}
      </section>
    {/each}
  </div>
{/if}
