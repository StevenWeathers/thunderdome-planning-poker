<script lang="ts">
  import { useProjectFeatures } from '../project/projectFeatures';
  import { dndzone } from 'svelte-dnd-action';
  import { GripVertical, ListOrdered, Rocket } from '@lucide/svelte';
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
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import type { Snippet } from 'svelte';
  import type { ItemLookups, LinkedItem, WorkItem } from '../../types/workitem';

  interface Props {
    items: WorkItem[];
    lookups: ItemLookups;
    projectId: string;
    /** whether the items can be dragged into another order */
    sortable?: boolean;
    /** the IDs of the items something is blocking */
    blocked?: Set<string>;
    /** what blocks each blocked item, by item ID */
    blockers?: Record<string, LinkedItem[]>;
    /** whether rows name their release */
    showRelease?: boolean;
    /** a control at the end of each row */
    action?: Snippet<[WorkItem]>;
    /** the IDs of the chosen items, rows can be chosen when given */
    selected?: string[];
    /** the most that can be chosen */
    maxSelected?: number;
    onSelect?: (item: WorkItem, checked: boolean) => void;
    onReorder?: (itemId: string, afterId: string, beforeId: string) => void;
  }

  let {
    items,
    lookups,
    projectId,
    sortable = false,
    blocked = new Set(),
    blockers = {},
    showRelease = true,
    action,
    selected,
    maxSelected = Infinity,
    onSelect = () => {},
    onReorder = () => {},
  }: Props = $props();

  const viewOnly = useViewOnly();

  // dragging shows its own order until the new one is saved
  let rows = $derived(items);

  const find = (kind: keyof ItemLookups, id: string | null) => lookups[kind].find(entry => entry.id === id);

  function handleConsider(event: CustomEvent) {
    rows = event.detail.items;
    startItemDrag(event.detail.info.id);
  }

  function handleFinalize(event: CustomEvent) {
    endItemDrag();
    const reordered: WorkItem[] = event.detail.items;
    rows = reordered;
    if (reordered.every((item, index) => item.id === items[index]?.id)) {
      return;
    }

    const itemId = event.detail.info.id;
    const index = reordered.findIndex(item => item.id === itemId);
    if (index >= 0) {
      onReorder(itemId, reordered[index - 1]?.id ?? '', reordered[index + 1]?.id ?? '');
    }
  }

  const featureOn = useProjectFeatures();
</script>

<ul
  class="divide-y divide-gray-200 dark:divide-gray-700"
  data-testid="item-list"
  use:dndzone={{ items: rows, type: 'work-item', dragDisabled: !sortable || viewOnly(), dropTargetStyle: {} }}
  onconsider={handleConsider}
  onfinalize={handleFinalize}
>
  {#each rows as item (item.id)}
    {@const holder = itemDrags.otherHolder(item.id, $user.id)}
    <li
      class="relative flex items-center gap-3 px-4 py-3 text-gray-800 focus-within:bg-indigo-50 dark:text-gray-200 dark:focus-within:bg-indigo-900/30"
      data-nav-item
      class:opacity-60={holder}
      style:outline={holder ? `2px solid ${claimColor(holder.userId)}` : undefined}
      inert={holder ? true : undefined}
      data-dragged-by={holder?.userId}
      data-testid="item-row"
    >
      {#if holder}
        <ItemDragBadge {holder} />
      {/if}
      {#if sortable && !viewOnly()}
        <GripVertical class="h-4 w-4 shrink-0 cursor-grab text-gray-400" aria-hidden="true" />
      {/if}
      {#if selected}
        <input
          type="checkbox"
          class="h-4 w-4 shrink-0 cursor-pointer"
          aria-label={$LL.workItemSelect({ key: item.itemKey })}
          checked={selected.includes(item.id)}
          disabled={selected.length >= maxSelected && !selected.includes(item.id)}
          onchange={event => onSelect(item, event.currentTarget.checked)}
        />
      {/if}
      <div class="min-w-0 flex-1">
        <a
          data-nav-link
          class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600 break-words"
          href="{appRoutes.projects}/{projectId}/items/{item.id}"
        >
          <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
          {item.title}
        </a>
        <div class="mt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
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
          <ItemBadge entry={find('statuses', item.statusId)} kind="statuses" />
          <ItemBadge entry={find('priorities', item.priorityId)} kind="priorities" />
          <ItemLabels labels={item.labels ?? []} />
          {#if showRelease && featureOn('releases')}
            {#if item.releaseName}
              <span class="inline-flex items-center gap-1" data-testid="item-release">
                <Rocket class="h-3.5 w-3.5" aria-hidden="true" />
                {item.releaseName}
              </span>
            {/if}
          {/if}
          {#if item.sprintName && featureOn('sprints')}
            <span class="inline-flex items-center gap-1" data-testid="item-sprint">
              <ListOrdered class="h-3.5 w-3.5" aria-hidden="true" />
              {item.sprintName}
            </span>
          {/if}
          {#if item.storyPoints}
            <span>{$LL.workItemStoryPoints()}: {item.storyPoints}</span>
          {/if}
          {#if item.parentId}
            <a class="hover:underline" href="{appRoutes.projects}/{projectId}/items/{item.parentId}">
              {$LL.workItemParent()}: <span dir="ltr">{item.parentKey}</span>
            </a>
          {/if}
        </div>
      </div>
      <ItemAssignees assignees={item.assignees} />
      {@render action?.(item)}
    </li>
  {/each}
</ul>
