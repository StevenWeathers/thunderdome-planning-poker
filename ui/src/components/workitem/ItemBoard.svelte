<script module lang="ts">
  /** where a card was put, empty values are left as they are */
  export type ItemMove = { statusId: string; afterId: string; beforeId: string };
</script>

<script lang="ts">
  import { useProjectFeatures } from '../project/projectFeatures';
  import { dndzone } from 'svelte-dnd-action';
  import { ChevronDown, ChevronRight, Clock, Plus, Rocket } from '@lucide/svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import ItemBadge from './ItemBadge.svelte';
  import ItemAssignees from './ItemAssignees.svelte';
  import ItemLabels from './ItemLabels.svelte';
  import BlockedBadge from './BlockedBadge.svelte';
  import ItemFlagBadge from './ItemFlagBadge.svelte';
  import TechDebtBadge from './TechDebtBadge.svelte';
  import ScoreBadge from './ScoreBadge.svelte';
  import WikiApprovalBadge from '../wiki/WikiApprovalBadge.svelte';
  import AcceptanceBadge from './AcceptanceBadge.svelte';
  import ChecklistBadge from './ChecklistBadge.svelte';
  import ItemDragBadge from './ItemDragBadge.svelte';
  import { endItemDrag, itemDrags, startItemDrag } from './itemDrags';
  import { claimColor } from '../../claims.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { user } from '../../stores';
  import { boardColumns, type BoardColumn } from './boardColumns';
  import { canMoveStatus, itemCategories, itemCategoryName, itemLookupName } from './itemLookups';
  import { appRoutes } from '../../config';
  import { customFieldDisplay } from './customFields';
  import { isFieldSwimlane } from './boardView';
  import LL from '../../i18n/i18n-svelte';
  import type { CardAges } from '../../types/report';
  import type {
    BoardColumnMode,
    BoardLimits,
    BoardSwimlane,
    CustomField,
    ItemCategory,
    ItemLookups,
    LinkedItem,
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
    /** what blocks each blocked item, by item ID */
    blockers?: Record<string, LinkedItem[]>;
    /** how long the cards in progress have been going */
    ages?: CardAges;
    /** the statuses of work not yet committed to, which a card is only given when asked for */
    backlogStatusIds?: string[];
    onMove: (itemId: string, move: ItemMove) => void;
    /** asks for a new item with the status a column gives */
    onCreate: (statusId: string) => void;
    /** the most cards each column should hold, the server refuses more when the board blocks that */
    limits?: BoardLimits;
    /** what the rows are, none for a single set of columns */
    swimlane?: BoardSwimlane;
    /** a column for each category of status, or for each status */
    columnMode?: BoardColumnMode;
    /** the project's custom fields, which name the rows of a board by one and are shown on the cards */
    customFields?: CustomField[];
    /** the IDs of the custom fields the cards show */
    cardFields?: string[];
    /** the IDs of the cards chosen, a checkbox is on each card when given */
    selected?: string[];
    onSelect?: (item: WorkItem, checked: boolean) => void;
  }

  let {
    items,
    lookups,
    workflows = [],
    projectId,
    blocked = new Set(),
    blockers = {},
    ages,
    backlogStatusIds = [],
    onMove,
    onCreate,
    limits = {},
    swimlane = '',
    columnMode = 'category',
    customFields = [],
    cardFields = [],
    selected,
    onSelect = () => {},
  }: Props = $props();

  const viewOnly = useViewOnly();

  /** a row of the board: the cards of one assignee or epic, or all of them */
  type Lane = { key: string; name: string; items: WorkItem[] };


  const find = (kind: keyof ItemLookups, id: string | null) => lookups[kind].find(entry => entry.id === id);
  const categoryOf = (item: WorkItem): ItemCategory => find('statuses', item.statusId)?.category || 'todo';

  const columnList = $derived(boardColumns(columnMode, lookups, items, $LL, backlogStatusIds));
  const byStatus = $derived(columnMode === 'status');

  const columnOf = (item: WorkItem) => (byStatus ? (item.statusId ?? '') : categoryOf(item));

  // the status a card dropped in a column takes: that of the column, or on a board by category the first offered there
  // and one the item's workflow lets it move to, when it is dropped
  const statusFor = (column: BoardColumn, item?: WorkItem) => {
    if (column.status) {
      const status = column.status;
      // a hidden status is only for the cards that have it
      const offered = !status.hidden || item?.statusId === status.id;

      return offered && (!item || canMoveStatus(workflows, item.typeId, item.statusId, status.id)) ? status : undefined;
    }

    const offered = lookups.statuses.filter(
      status =>
        status.category === column.category &&
        !status.hidden &&
        (!item || canMoveStatus(workflows, item.typeId, item.statusId, status.id)),
    );

    // a backlog status would take the card off the board
    return offered.find(status => !backlogStatusIds.includes(status.id)) ?? offered[0];
  };

  // whether the board has rows, which a field the project doesn't have can't make
  const rows = $derived(
    Boolean(swimlane) && (!isFieldSwimlane(swimlane) || customFields.some(field => `cf.${field.id}` === swimlane)),
  );

  // a card with more than one assignee is in the row of the first, the rest that of nobody or of no epic
  const lanes = $derived.by((): Lane[] => {
    if (!rows) {
      return [{ key: '', name: '', items }];
    }
    if (isFieldSwimlane(swimlane)) {
      return fieldLanes(swimlane.slice(3));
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

  // the rows of a board by a choice or checkbox field: a row for each choice in the order the field lists them, and
  // one for the cards that have none
  function fieldLanes(fieldId: string): Lane[] {
    const field = customFields.find(entry => entry.id === fieldId);
    if (!field) {
      return [{ key: '', name: '', items }];
    }
    const choices = field.type === 'checkbox' ? ['true'] : field.options;
    const groups = new Map<string, Lane>();
    for (const choice of choices) {
      groups.set(choice, { key: choice, name: field.type === 'checkbox' ? $LL.yes() : choice, items: [] });
    }
    const none: Lane = { key: 'none', name: $LL.workItemBoardLaneNoField({ name: field.name }), items: [] };
    for (const item of items) {
      const value = item.customFields?.[fieldId];
      const lane = value === undefined || value === null ? undefined : groups.get(String(value));
      (lane ?? none).items.push(item);
    }
    // a choice nobody has takes no room
    const filled = [...groups.values()].filter(lane => lane.items.length > 0);

    return none.items.length ? [...filled, none] : filled;
  }

  // dragging shows its own arrangement until the saved one is loaded
  let cardsByColumn = $derived(
    Object.fromEntries(
      lanes.flatMap(lane =>
        columnList.map(column => [
          `${lane.key}|${column.key}`,
          lane.items.filter(item => columnOf(item) === column.key),
        ]),
      ),
    ) as Record<string, WorkItem[]>,
  );

  // a column's cards in every row
  const total = (column: BoardColumn) =>
    lanes.reduce((sum, lane) => sum + (cardsByColumn[`${lane.key}|${column.key}`]?.length ?? 0), 0);

  const limitState = (column: BoardColumn): '' | 'at' | 'over' => {
    const limit = limits[column.key];
    if (!limit) {
      return '';
    }
    const count = total(column);

    return count > limit ? 'over' : count === limit ? 'at' : '';
  };

  // the custom fields a card shows, in the order they were chosen, those it has a value for
  const cardFieldValues = (item: WorkItem) =>
    cardFields.flatMap(id => {
      const field = customFields.find(entry => entry.id === id);
      const value = item.customFields?.[id];
      if (!field || value === undefined || value === null || value === '') {
        return [];
      }

      return [{ id, name: field.name, text: customFieldDisplay(field, value, $LL) }];
    });

  // the card being dragged, so that the columns it can't go to can say so
  let dragged = $state<WorkItem | null>(null);

  // the columns are as wide as they need to be, and scroll when there are more than fit
  const columnWidth = '16rem';
  const gridClass = $derived(byStatus ? 'grid gap-4' : 'grid gap-4 md:grid-cols-3');
  const gridStyle = $derived(byStatus ? `grid-template-columns: repeat(${columnList.length}, minmax(0, 1fr))` : '');
  const boardStyle = $derived(
    byStatus ? `min-width: calc(${columnList.length} * ${columnWidth} + ${columnList.length - 1} * 1rem)` : '',
  );

  let collapsed = $state(new Set<string>());

  function toggleLane(key: string) {
    const next = new Set(collapsed);
    if (!next.delete(key)) {
      next.add(key);
    }
    collapsed = next;
  }

  function handleConsider(lane: Lane, column: BoardColumn, event: CustomEvent) {
    cardsByColumn = { ...cardsByColumn, [`${lane.key}|${column.key}`]: event.detail.items };
    dragged = lane.items.find(item => item.id === event.detail.info.id) ?? null;
    startItemDrag(event.detail.info.id);
  }

  // both the column left and the one entered finish a drag, only the latter holds the card
  function handleFinalize(lane: Lane, column: BoardColumn, event: CustomEvent) {
    const dropped: WorkItem[] = event.detail.items;
    cardsByColumn = { ...cardsByColumn, [`${lane.key}|${column.key}`]: dropped };
    dragged = null;
    endItemDrag();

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
    if (columnOf(item) !== column.key) {
      move.statusId = statusFor(column, item)?.id ?? '';
    } else {
      const before = lane.items.filter(other => columnOf(other) === column.key);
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

  const categoryColors: Record<ItemCategory, string> = {
    todo: 'bg-gray-400',
    in_progress: 'bg-blue-500',
    done: 'bg-green-500',
  };

  const featureOn = useProjectFeatures();
</script>

{#snippet columnHeader(column: BoardColumn)}
  {@const limit = limits[column.key]}
  {@const state = limitState(column)}
  {@const createStatus = statusFor(column)}
  <div class="flex items-center justify-between gap-2">
    <h2 id="board-{column.key}" class="px-2 py-1 font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {#if byStatus}
        <span
          class="me-1 inline-block h-2.5 w-2.5 rounded-full {categoryColors[column.category]}"
          title={itemCategoryName(column.category, $LL)}
          aria-hidden="true"
          data-testid="board-column-category-{column.key}"
        ></span>
      {/if}
      {column.name}
      <span
        class="text-gray-500 dark:text-gray-400"
        class:text-amber-700={state === 'at'}
        class:dark:text-amber-300={state === 'at'}
        class:text-red-700={state === 'over'}
        class:dark:text-red-300={state === 'over'}
        data-testid="board-count-{column.key}"
        data-limit-state={state}
      >
        {total(column)}{#if limit}/{limit}{/if}
      </span>
      {#if state}
        <span class="sr-only" role="status">
          {state === 'over' ? $LL.workItemBoardLimitOver({ limit: limit ?? 0 }) : $LL.workItemBoardLimitAt({ limit: limit ?? 0 })}
        </span>
      {/if}
    </h2>
    {#if createStatus && !viewOnly()}
      {@const label = $LL.workItemCreateIn({ column: column.name })}
      <button
        type="button"
        class="rounded p-1 text-gray-600 hover:bg-gray-300 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:text-gray-300 dark:hover:bg-gray-700"
        aria-label={label}
        title={label}
        onclick={() => onCreate(createStatus.id)}
      >
        <Plus class="h-5 w-5" aria-hidden="true" />
      </button>
    {/if}
  </div>
  {#if !createStatus && !byStatus}
    <p class="px-2 text-sm text-gray-500 dark:text-gray-400">{$LL.workItemBoardNoStatus()}</p>
  {/if}
{/snippet}

{#snippet age(days: number)}
  {@const count = Math.floor(days)}
  {@const slow = ages?.slowAfterDays != null && days > ages.slowAfterDays}
  {@const label = slow ? $LL.workItemAgeSlow({ count }) : $LL.workItemAgeStarted({ count })}
  <span
    class="inline-flex items-center gap-1 {slow
      ? 'rounded bg-amber-100 px-1 font-semibold text-amber-800 dark:bg-amber-900 dark:text-amber-200'
      : ''}"
    title={label}
    data-testid="card-age"
    data-slow={slow}
  >
    <Clock class="h-3.5 w-3.5" aria-hidden="true" />
    <span aria-hidden="true">{$LL.workItemAge({ count })}</span>
    <span class="sr-only">{label}</span>
  </span>
{/snippet}

{#snippet card(item: WorkItem)}
  {@const holder = itemDrags.otherHolder(item.id, $user.id)}
  {@const days = categoryOf(item) === 'in_progress' ? ages?.ageDays?.[item.id] : undefined}
  <li
    class="relative rounded-lg bg-white p-3 text-gray-800 shadow focus-within:ring-2 focus-within:ring-indigo-500 dark:bg-gray-700 dark:text-gray-200"
    data-nav-item
    class:cursor-grab={!viewOnly() && !holder}
    class:opacity-60={holder}
    style:outline={holder ? `2px solid ${claimColor(holder.userId)}` : undefined}
    style:outline-offset={holder ? '2px' : undefined}
    inert={holder ? true : undefined}
    data-dragged-by={holder?.userId}
    data-testid="board-card"
  >
    {#if holder}
      <ItemDragBadge {holder} />
    {/if}
    <div class="flex items-start gap-2">
      {#if selected && !viewOnly()}
        <input
          type="checkbox"
          class="mt-1 h-4 w-4 shrink-0 cursor-pointer"
          aria-label={$LL.workItemSelect({ key: item.itemKey })}
          checked={selected.includes(item.id)}
          onchange={event => onSelect(item, event.currentTarget.checked)}
        />
      {/if}
    <a
      data-nav-link
      class="block min-w-0 flex-1 break-words font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
      href="{appRoutes.projects}/{projectId}/items/{item.id}"
      draggable="false"
    >
      <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
      {item.title}
    </a>
    </div>
    <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-300">
      {#if blocked.has(item.id)}
        <BlockedBadge by={blockers[item.id]} />
      {/if}
      {#if item.techDebt}
        <TechDebtBadge impact={item.debtImpact} effort={item.debtEffort} />
      {/if}
      <ScoreBadge score={item.score} />
      {#if item.flag}
        <ItemFlagBadge reason={item.flag.reason} />
      {/if}
      {#if item.approvalStatus}
        <WikiApprovalBadge status={item.approvalStatus} compact />
      {/if}
      <ChecklistBadge done={item.checklistDone} total={item.checklistTotal} />
      <AcceptanceBadge met={item.acceptanceMet} total={item.acceptanceTotal} />
      <ItemBadge entry={find('types', item.typeId)} kind="types" />
      <ItemBadge entry={find('priorities', item.priorityId)} kind="priorities" />
      {#if days !== undefined}
        {@render age(days)}
      {/if}
      {#if item.releaseName && featureOn('releases')}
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
    {#if cardFieldValues(item).length}
      <dl class="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-300" data-testid="card-fields">
        {#each cardFieldValues(item) as shown (shown.id)}
          <div class="flex gap-1" data-testid="card-field-{shown.id}">
            <dt class="font-medium">{shown.name}:</dt>
            <dd class="break-words">{shown.text}</dd>
          </div>
        {/each}
      </dl>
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

{#snippet cards(lane: Lane, column: BoardColumn)}
  <!-- the dragged card can't be dropped where its workflow doesn't let it go, as is shown by dimming the column -->
  {@const refused = dragged !== null && columnOf(dragged) !== column.key && !statusFor(column, dragged)}
  <!-- a card can only be dropped in its own row, as moving it between rows would change who or what it belongs to -->
  <ul
    class="flex min-h-24 flex-1 flex-col gap-2 rounded p-1 {refused ? 'opacity-40' : ''}"
    aria-label={rows ? `${lane.name}: ${column.name}` : column.name}
    data-disallowed={refused ? 'true' : undefined}
    data-nav-column
    use:dndzone={{
      items: cardsByColumn[`${lane.key}|${column.key}`] ?? [],
      type: `board-item-${lane.key}`,
      dragDisabled: viewOnly(),
      dropFromOthersDisabled: !statusFor(column, dragged ?? undefined),
      dropTargetStyle: {},
      dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500'],
    }}
    onconsider={event => handleConsider(lane, column, event)}
    onfinalize={event => handleFinalize(lane, column, event)}
  >
    {#each cardsByColumn[`${lane.key}|${column.key}`] ?? [] as item (item.id)}
      {@render card(item)}
    {/each}
  </ul>
{/snippet}

<!-- on a board by status the columns scroll across as one, with the rows, so that they stay in line -->
<div class="flex flex-1 flex-col {byStatus ? 'overflow-x-auto pb-2' : ''}" data-testid="board-scroll">
  <div class="flex flex-1 flex-col" style={boardStyle}>
    {#if !rows}
      <div class="{gridClass} flex-1" style={gridStyle}>
        {#each columnList as column (column.key)}
          <section
            class="flex flex-col rounded-lg bg-gray-200/60 p-2 dark:bg-gray-800"
            aria-labelledby="board-{column.key}"
            data-testid="board-column-{column.key}"
          >
            {@render columnHeader(column)}
            {@render cards(lanes[0], column)}
          </section>
        {/each}
      </div>
    {:else}
      <div class="flex-1 space-y-4" data-testid="board-swimlanes">
        <div class={gridClass} style={gridStyle}>
          {#each columnList as column (column.key)}
            <div class="rounded-lg bg-gray-200/60 p-2 dark:bg-gray-800" data-testid="board-column-{column.key}-header">
              {@render columnHeader(column)}
            </div>
          {/each}
        </div>
        {#each lanes as lane (lane.key)}
          {@const open = !collapsed.has(lane.key)}
          <section aria-label={lane.name} data-testid="board-lane" data-nav-lane>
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
              <div class={gridClass} style={gridStyle}>
                {#each columnList as column (column.key)}
                  <div class="flex flex-col rounded-lg bg-gray-200/60 p-2 dark:bg-gray-800" data-testid="board-lane-{column.key}">
                    {@render cards(lane, column)}
                  </div>
                {/each}
              </div>
            {/if}
          </section>
        {/each}
      </div>
    {/if}
  </div>
</div>
