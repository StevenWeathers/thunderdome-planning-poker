<script lang="ts">
  import { dndzone, SHADOW_ITEM_MARKER_PROPERTY_NAME, SOURCES, TRIGGERS } from 'svelte-dnd-action';
  import { Merge, Plus, Split } from '@lucide/svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import GroupNameForm from './GroupNameForm.svelte';
  import RetroFeedbackItem from './RetroFeedbackItem.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import LL from '../../i18n/i18n-svelte';
  import { CLAIM_HEARTBEAT_MS, claimColor, claimKey, type Claimer } from './claims';

  interface Props {
    phase?: string;
    groups?: any;
    handleItemChange?: any;
    handleGroupNameChange?: any;
    isFacilitator?: boolean;
    users?: any;
    columnColors?: any;
    // claimKey to the id of the user moving that card or renaming that group
    claims?: Record<string, string>;
    sendSocketEvent?: any;
    handleMergeGroups?: (fromGroupId: string, intoGroupId: string) => void;
    handleUngroup?: (groupId: string) => void;
  }

  let {
    phase = 'group',
    groups = $bindable([]),
    handleItemChange = (itemId: string, groupId: string) => {},
    handleGroupNameChange = () => {},
    isFacilitator = false,
    users = [],
    columnColors = {},
    claims = {},
    sendSocketEvent = (event: string, value: any) => {},
    handleMergeGroups = () => {},
    handleUngroup = () => {},
  }: Props = $props();

  const viewOnly = useViewOnly();

  function claimer(kind: 'item' | 'group', id: string): Claimer | null {
    const userId = claims[claimKey(kind, id)];
    if (!userId) {
      return null;
    }

    return {
      name: users.find((u: any) => u.id === userId)?.name ?? $LL.retroSomeone(),
      color: claimColor(userId),
    };
  }

  // group ids on screen and the item being dragged, null when not dragging
  let idsAtDragStart = $state<string[] | null>(null);
  let draggedItemId = $state<string | null>(null);

  // the server removes a group once its last card leaves, so an empty one is only left over until it says so
  const isInUse = (group: any) => group.items.length > 0;

  // dropping on this tile starts a new group, the server makes it. It only shows while dragging.
  const NEW_GROUP_ID = 'new';
  let newGroupItems = $state<any[]>([]);

  // while dragging nothing is removed, so drop targets don't move or disappear from under the pointer
  const visibleGroups = $derived.by(() => {
    const inUse = groups.filter(isInUse);

    if (idsAtDragStart === null) {
      return inUse;
    }

    return [
      ...idsAtDragStart.map(id => groups.find((g: any) => g.id === id)).filter(Boolean),
      ...inUse.filter((g: any) => !idsAtDragStart?.includes(g.id)),
    ];
  });

  const labels = $derived(
    Object.fromEntries(
      visibleGroups.map((g: any, i: number) => [g.id, g.name || $LL.retroGroupNumbered({ number: i + 1 })]),
    ) as Record<string, string>,
  );

  const tiles = $derived(visibleGroups);
  const canManage = $derived(isFacilitator && !viewOnly() && phase === 'group');

  // merge and ungroup change a lot at once, so ask first
  let confirming = $state<{ kind: 'merge'; from: string; into: string } | { kind: 'ungroup'; id: string } | null>(null);

  function confirmAction() {
    const action = confirming;
    confirming = null;
    if (action?.kind === 'merge') {
      handleMergeGroups(action.from, action.into);
    } else if (action?.kind === 'ungroup') {
      handleUngroup(action.id);
    }
  }

  function mergeTargets(groupId: string) {
    return visibleGroups.filter((g: any) => g.id !== groupId).map((g: any) => ({ id: g.id, label: labels[g.id] }));
  }

  function findGroup(e: CustomEvent) {
    const groupId = (e.target as HTMLElement).dataset.groupid;

    return groups.find((g: any) => g.id === groupId);
  }

  // claim the card for as long as it is held, so others can see who has it and can't take it from under the pointer.
  // The claim is renewed while held because the server drops one that goes quiet, and it ends with the drag.
  $effect(() => {
    const itemId = draggedItemId;
    if (!itemId) {
      return;
    }

    const claim = JSON.stringify({ itemId });
    sendSocketEvent('item_drag_start', claim);
    const heartbeat = setInterval(() => sendSocketEvent('item_drag_start', claim), CLAIM_HEARTBEAT_MS);

    return () => {
      clearInterval(heartbeat);
      sendSocketEvent('item_drag_end', claim);
    };
  });

  function endDrag() {
    idsAtDragStart = null;
    draggedItemId = null;
  }

  function handleDndConsider(e: CustomEvent) {
    const isNew = (e.target as HTMLElement).dataset.groupid === NEW_GROUP_ID;
    const group = findGroup(e);

    // keyboard drags end with a consider event rather than a finalize
    if (e.detail.info.trigger === TRIGGERS.DRAG_STOPPED) {
      endDrag();
    } else {
      idsAtDragStart ??= visibleGroups.map((g: any) => g.id);
      draggedItemId = e.detail.info.id;
    }

    if (isNew) {
      newGroupItems = e.detail.items;
    } else if (group) {
      group.items = e.detail.items;
    }
  }

  function handleDndFinalize(e: CustomEvent) {
    const isNew = (e.target as HTMLElement).dataset.groupid === NEW_GROUP_ID;
    const group = findGroup(e);
    const itemId = e.detail.info.id;

    // keyboard drags finalize on every move and carry on afterwards
    if (e.detail.info.source !== SOURCES.KEYBOARD) {
      endDrag();
    }

    if (isNew) {
      const dropped = e.detail.items.some((i: any) => i.id === itemId);
      newGroupItems = [];
      // an empty group id asks the server to make the group, so none is left empty or unnamed on screen
      if (dropped) {
        handleItemChange(itemId, '');
      }

      return;
    }

    if (!group) {
      return;
    }

    group.items = e.detail.items;

    if (group.items.find((i: any) => i.id === itemId)) {
      handleItemChange(itemId, group.id);
    }
  }

  const dropClasses = ['outline', 'outline-2', 'outline-indigo-500', 'dark:outline-yellow-400'];
</script>

{#if tiles.length === 0}
  <p class="col-span-full py-8 text-center text-gray-500 dark:text-gray-400" data-testid="retro-no-groups">
    {$LL.retroNoGroupsYet()}
  </p>
{/if}

{#each tiles as group (group.id)}
  <div
    class="relative p-3 rounded-lg flex flex-col flex-wrap text-gray-800 dark:text-white bg-white dark:bg-gray-800 shadow-lg"
    data-testid="retro-group"
  >
    <div class="mb-4">
      <GroupNameForm
        groupName={group.name}
        groupId={group.id}
        {handleGroupNameChange}
        {sendSocketEvent}
        lockedBy={claimer('group', group.id)}
      />
      <div class="mt-2 flex flex-wrap items-center justify-between gap-2">
        <span class="text-xs font-semibold text-gray-600 dark:text-gray-300" data-testid="retro-group-count">
          {$LL.retroGroupCardCount({ count: group.items.length })}
        </span>
        {#if canManage}
          <div class="flex flex-wrap items-center gap-2">
            {#if visibleGroups.length > 1}
              <label class="sr-only" for="merge_{group.id}">
                {$LL.retroMergeGroupLabel({ name: labels[group.id] })}
              </label>
              <select
                id="merge_{group.id}"
                data-testid="retro-group-merge"
                class="max-w-[10rem] text-sm rounded border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-200 py-1 ps-1"
                onchange={e => {
                  const into = e.currentTarget.value;
                  e.currentTarget.value = '';
                  if (into) {
                    confirming = { kind: 'merge', from: group.id, into };
                  }
                }}
              >
                <option value="">{$LL.retroMergeInto()}</option>
                {#each mergeTargets(group.id) as target (target.id)}
                  <option value={target.id}>{target.label}</option>
                {/each}
              </select>
            {/if}
            {#if group.items.length > 1}
              <button
                type="button"
                class="inline-flex items-center gap-1 text-sm rounded border border-gray-300 dark:border-gray-600 px-2 py-1 text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700"
                aria-label={$LL.retroUngroupLabel({ name: labels[group.id] })}
                data-testid="retro-group-ungroup"
                onclick={() => (confirming = { kind: 'ungroup', id: group.id })}
              >
                <Split class="w-4 h-4" aria-hidden="true" />
                {$LL.retroUngroup()}
              </button>
            {/if}
          </div>
        {/if}
      </div>
    </div>
    <div
      use:dndzone={{
        items: group.items,
        type: 'item',
        dragDisabled: viewOnly(),
        delayTouchStart: 250,
        dropTargetStyle: {},
        dropTargetClasses: dropClasses,
      }}
      onconsider={handleDndConsider}
      onfinalize={handleDndFinalize}
      data-groupid={group.id}
      class="flex-1 grow"
      style="min-height: 40px;"
    >
      {#each group.items as item (item.id)}
        <RetroFeedbackItem
          {item}
          class="relative"
          {phase}
          {users}
          {sendSocketEvent}
          {isFacilitator}
          {columnColors}
          lockedBy={claimer('item', item.id)}
          dragHandle
          moveTargets={mergeTargets(group.id)}
          canSplit={group.items.length > 1}
          onMove={groupId => handleItemChange(item.id, groupId)}
        >
          {#if item[SHADOW_ITEM_MARKER_PROPERTY_NAME]}
            <RetroFeedbackItem
              {phase}
              {item}
              class="opacity-50 absolute top-0 left-0 right-0 bottom-0 visible min-h-[40px]"
              {columnColors}
            />
          {/if}
        </RetroFeedbackItem>
      {/each}
    </div>
  </div>
{/each}

{#if !viewOnly()}
  <div
    class="relative p-3 rounded-lg flex flex-col text-gray-800 dark:text-white min-h-24 border-2 border-dashed border-gray-400 dark:border-gray-500"
    class:hidden={idsAtDragStart === null}
    data-testid="retro-new-group"
  >
    <div class="absolute inset-0 flex flex-col items-center justify-center pointer-events-none text-gray-500">
      <Plus class="w-8 h-8" aria-hidden="true" />
      <span class="text-xs">{$LL.retroNewGroupDrop()}</span>
    </div>
    <div
      use:dndzone={{
        items: newGroupItems,
        type: 'item',
        dropTargetStyle: {},
        dropTargetClasses: dropClasses,
      }}
      onconsider={handleDndConsider}
      onfinalize={handleDndFinalize}
      data-groupid={NEW_GROUP_ID}
      class="flex-1 grow"
      style="min-height: 40px;"
    >
      {#each newGroupItems as item (item.id)}
        <RetroFeedbackItem {item} class="relative" {phase} {users} {columnColors} />
      {/each}
    </div>
  </div>
{/if}

{#if confirming}
  <DeleteConfirmation
    toggleDelete={() => (confirming = null)}
    handleDelete={confirmAction}
    confirmText={confirming.kind === 'merge'
      ? $LL.retroMergeConfirm({ from: labels[confirming.from] ?? '', into: labels[confirming.into] ?? '' })
      : $LL.retroUngroupConfirm({ name: labels[confirming.id] ?? '' })}
    confirmBtnText={confirming.kind === 'merge' ? $LL.retroMergeConfirmBtn() : $LL.retroUngroup()}
    permanent={false}
    ariaLabel={confirming.kind === 'merge' ? $LL.retroMergeConfirmBtn() : $LL.retroUngroup()}
  />
{/if}
