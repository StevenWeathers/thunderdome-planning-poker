<script lang="ts">
  import DisabledBadge from '../global/DisabledBadge.svelte';
  import { fieldEnabled, useProjectFeatures } from '../project/projectFeatures';
  import { ArrowDown, ArrowUp, ArrowUpDown } from '@lucide/svelte';
  import ItemBadge from './ItemBadge.svelte';
  import ItemAssignees from './ItemAssignees.svelte';
  import ItemLabels from './ItemLabels.svelte';
  import BlockedBadge from './BlockedBadge.svelte';
  import ItemFlagBadge from './ItemFlagBadge.svelte';
  import TechDebtBadge from './TechDebtBadge.svelte';
  import { formatScore } from './scoring';
  import WikiApprovalBadge from '../wiki/WikiApprovalBadge.svelte';
  import AcceptanceBadge from './AcceptanceBadge.svelte';
  import ChecklistBadge from './ChecklistBadge.svelte';
  import { columnSorts, groupOf, type BuiltInColumn, type ItemLayout, type ItemTableColumn } from './itemTable';
  import { isFieldRef } from './itemFilters';
  import { customFieldDisplay } from './customFields';
  import { formatHours } from './worklogTime';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import type { CustomField, ItemLookups, LinkedItem, WorkItem } from '../../types/workitem';

  interface Props {
    items: WorkItem[];
    lookups: ItemLookups;
    projectId: string;
    layout: ItemLayout;
    /** the project's custom fields, which can be columns and groups */
    fields?: CustomField[];
    /** the IDs of the items something is blocking */
    blocked?: Set<string>;
    /** what blocks each blocked item, by item ID */
    blockers?: Record<string, LinkedItem[]>;
    /** the IDs of the chosen items */
    selected?: string[];
    maxSelected?: number;
    onSelect?: (item: WorkItem, checked: boolean) => void;
    /** a header was pressed, with the name the server sorts that column by */
    onSort?: (sort: string) => void;
  }

  let {
    items,
    lookups,
    projectId,
    layout,
    fields = [],
    blocked = new Set(),
    blockers = {},
    selected = [],
    maxSelected = Infinity,
    onSelect = () => {},
    onSort = () => {},
  }: Props = $props();

  const find = (kind: keyof ItemLookups, id: string | null) => lookups[kind].find(entry => entry.id === id);

  const labels: Record<BuiltInColumn, () => string> = {
    key: () => $LL.workItemTableKey(),
    title: () => $LL.workItemTitle(),
    type: () => $LL.workItemType(),
    status: () => $LL.workItemStatus(),
    priority: () => $LL.workItemPriority(),
    points: () => $LL.workItemStoryPoints(),
    assignee: () => $LL.workItemAssignees(),
    reporter: () => $LL.workItemReporter(),
    sprint: () => $PL.workItemSprint(),
    release: () => $LL.workItemRelease(),
    parent: () => $LL.workItemParent(),
    labels: () => $LL.workItemLabels(),
    startDate: () => $LL.workItemStartDate(),
    endDate: () => $LL.workItemEndDate(),
    created: () => $LL.workItemTableCreated(),
    updated: () => $LL.workItemTableUpdated(),
    score: () => $LL.scoringScore(),
  };

  const emptyLabels = {
    priority: () => $LL.workItemTableNoPriority(),
    assignee: () => $LL.workItemBoardLaneUnassigned(),
    sprint: () => $PL.workItemTableNoSprint(),
    release: () => $LL.workItemTableNoRelease(),
    parent: () => $LL.workItemTableNoParent(),
  };

  const day = (moment: string) => new Date(moment).toLocaleDateString();

  // a custom field column is named for the field, and is sorted by it
  const fieldOf = (column: ItemTableColumn) =>
    isFieldRef(column) ? fields.find(field => `cf.${field.id}` === column) : undefined;
  const columnLabel = (column: ItemTableColumn) =>
    isFieldRef(column) ? (fieldOf(column)?.name ?? '') : labels[column as BuiltInColumn]();
  // several choices have no order to sort them by
  const sortOf = (column: ItemTableColumn) =>
    isFieldRef(column) ? (fieldOf(column)?.type === 'multiselect' ? '' : column) : columnSorts[column as BuiltInColumn];

  const featureOn = useProjectFeatures();
  // what was chosen of a feature since turned off is left out, and comes back with it
  const columns = $derived(
    layout.columns.filter(column => fieldEnabled(column, featureOn) && (!isFieldRef(column) || fieldOf(column))),
  );
  const groupBy = $derived(fieldEnabled(layout.groupBy, featureOn) ? layout.groupBy : '');

  // a row says which group it starts, when the items are grouped
  const rows = $derived.by(() => {
    let previous: string | null = null;
    return items.map(item => {
      const group = groupBy ? groupOf(item, groupBy, lookups, fields, $LL) : null;
      const id = group ? `${group.empty}|${group.key}` : null;
      const starts = group !== null && id !== previous;
      previous = id;

      return { item, group: starts ? group : null };
    });
  });

  // how many of the page's items each group holds
  const groupSizes = $derived.by(() => {
    const sizes = new Map<string, number>();
    for (const item of items) {
      const group = groupOf(item, groupBy, lookups, fields, $LL);
      const id = `${group.empty}|${group.key}`;
      sizes.set(id, (sizes.get(id) ?? 0) + 1);
    }

    return sizes;
  });

  const ariaSort = (column: ItemTableColumn) => {
    const sort = sortOf(column);
    if (!sort || layout.sort !== sort) {
      return undefined;
    }

    return layout.order === 'asc' ? 'ascending' : 'descending';
  };
</script>

<div class="overflow-x-auto" data-testid="item-table-container">
  <table class="w-full text-start text-sm text-gray-800 dark:text-gray-200" data-testid="item-table">
    <thead class="border-b border-gray-200 text-xs uppercase text-gray-600 dark:border-gray-700 dark:text-gray-400">
      <tr>
        <th scope="col" class="w-10 px-4 py-2"></th>
        {#each columns as column (column)}
          {@const sort = sortOf(column)}
          <th scope="col" class="whitespace-nowrap px-3 py-2 text-start" aria-sort={ariaSort(column)}>
            {#if sort}
              <button
                type="button"
                class="inline-flex items-center gap-1 font-semibold uppercase hover:text-gray-900 dark:hover:text-white"
                onclick={() => onSort(sort)}
                aria-label={$LL.workItemTableSortBy({ column: columnLabel(column) })}
                data-testid="sort-{column}"
              >
                {columnLabel(column)}
                {#if layout.sort === sort}
                  {#if layout.order === 'asc'}
                    <ArrowUp class="h-3.5 w-3.5" aria-hidden="true" />
                  {:else}
                    <ArrowDown class="h-3.5 w-3.5" aria-hidden="true" />
                  {/if}
                {:else}
                  <ArrowUpDown class="h-3.5 w-3.5 opacity-40" aria-hidden="true" />
                {/if}
              </button>
            {:else}
              <span class="font-semibold">{columnLabel(column)}</span>
            {/if}
          </th>
        {/each}
      </tr>
    </thead>
    <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each rows as { item, group } (item.id)}
        {#if group}
          <tr class="bg-gray-50 dark:bg-gray-800" data-testid="item-group">
            <th scope="rowgroup" colspan={columns.length + 1} class="px-4 py-2 text-start font-semibold">
              {group.empty ? emptyLabels[group.empty]() : group.label}
              <span class="ms-1 font-normal text-gray-600 dark:text-gray-400">({groupSizes.get(`${group.empty}|${group.key}`)})</span>
            </th>
          </tr>
        {/if}
        <tr class="focus-within:bg-indigo-50 dark:focus-within:bg-indigo-900/30" data-testid="item-row" data-nav-item>
          <td class="px-4 py-2">
            <input
              type="checkbox"
              class="h-4 w-4 cursor-pointer"
              aria-label={$LL.workItemSelect({ key: item.itemKey })}
              checked={selected.includes(item.id)}
              disabled={selected.length >= maxSelected && !selected.includes(item.id)}
              onchange={event => onSelect(item, event.currentTarget.checked)}
            />
          </td>
          {#each columns as column (column)}
            <td class="px-3 py-2 align-top {column === 'title' ? 'min-w-64' : 'whitespace-nowrap'}">
              {#if column === 'key'}
                <a
                  data-nav-link
                  class="font-mono text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href="{appRoutes.projects}/{projectId}/items/{item.id}"
                  dir="ltr">{item.itemKey}</a
                >
              {:else if column === 'title'}
                <a
                  data-nav-link
                  class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600 break-words"
                  href="{appRoutes.projects}/{projectId}/items/{item.id}">{item.title}</a
                >
                {#if blocked.has(item.id)}
                  <BlockedBadge by={blockers[item.id]} />
                {/if}
                {#if item.techDebt}
                  <TechDebtBadge impact={item.debtImpact} effort={item.debtEffort} />
                {/if}
                {#if item.flag}
                  <ItemFlagBadge reason={item.flag.reason} />
                {/if}
                {#if item.approvalStatus}
                  <WikiApprovalBadge status={item.approvalStatus} compact />
                {/if}
                <ChecklistBadge done={item.checklistDone} total={item.checklistTotal} />
                <AcceptanceBadge met={item.acceptanceMet} total={item.acceptanceTotal} />
              {:else if column === 'type'}
                <ItemBadge entry={find('types', item.typeId)} kind="types" />
              {:else if column === 'status'}
                <ItemBadge entry={find('statuses', item.statusId)} kind="statuses" />
              {:else if column === 'priority'}
                <ItemBadge entry={find('priorities', item.priorityId)} kind="priorities" />
              {:else if column === 'points'}
                {item.storyPoints}
              {:else if column === 'estimate'}
                {item.originalEstimateHours ? formatHours(item.originalEstimateHours) : ''}
              {:else if column === 'assignee'}
                <ItemAssignees assignees={item.assignees} />
              {:else if column === 'reporter'}
                {item.reporter?.name ?? item.importedReporter ?? ''}
                {#if item.reporter?.disabled}
                  <DisabledBadge />
                {/if}
              {:else if column === 'sprint'}
                {item.sprintName ?? ''}
              {:else if column === 'release'}
                {item.releaseName ?? ''}
              {:else if column === 'parent'}
                {#if item.parentId}
                  <a class="hover:underline" href="{appRoutes.projects}/{projectId}/items/{item.parentId}" dir="ltr"
                    >{item.parentKey}</a
                  >
                {/if}
              {:else if column === 'labels'}
                <ItemLabels labels={item.labels ?? []} />
              {:else if column === 'startDate'}
                {item.startDate}
              {:else if column === 'endDate'}
                {item.endDate}
              {:else if column === 'created'}
                {day(item.createdAt)}
              {:else if column === 'updated'}
                {day(item.updatedAt)}
              {:else if column === 'score'}
                {#if item.score != null}<span data-testid="item-score">{formatScore(item.score)}</span>{/if}
              {:else if isFieldRef(column)}
                {@const field = fieldOf(column)}
                {#if field && item.customFields?.[field.id] !== undefined}
                  <span data-testid="item-field-{field.id}" dir={field.type === 'text' ? 'auto' : undefined}>
                    {customFieldDisplay(field, item.customFields[field.id], $LL)}
                  </span>
                {/if}
              {/if}
            </td>
          {/each}
        </tr>
      {/each}
    </tbody>
  </table>
</div>
