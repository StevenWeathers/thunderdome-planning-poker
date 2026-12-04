<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import Table from '../table/Table.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';
  import { roadmapItemProgress } from './roadmapPlan';
  import { roadmapItemHref } from './roadmapScope';

  import type { RoadmapItem } from '../../types/roadmap';

  interface Props {
    items: RoadmapItem[];
  }

  let { items }: Props = $props();

  const status = (item: RoadmapItem) => {
    if (item.kind === 'release') {
      return item.releasedAt ? $LL.releaseReleased() : '';
    }

    return item.status?.name ?? '';
  };
</script>

<div class="rounded-lg bg-white shadow dark:bg-gray-800" data-testid="roadmap-table">
  <Table>
    {#snippet header()}
      <tr>
        <HeadCol>{$LL.roadmapColumnKey()}</HeadCol>
        <HeadCol>{$LL.workItemTitle()}</HeadCol>
        <HeadCol>{$LL.workItemType()}</HeadCol>
        <HeadCol>{$LL.project()}</HeadCol>
        <HeadCol>{$LL.workItemStatus()}</HeadCol>
        <HeadCol>{$LL.workItemPriority()}</HeadCol>
        <HeadCol>{$LL.workItemAssignees()}</HeadCol>
        <HeadCol>{$LL.workItemLabels()}</HeadCol>
        <HeadCol>{$LL.workItemStartDate()}</HeadCol>
        <HeadCol>{$LL.workItemEndDate()}</HeadCol>
        <HeadCol>{$LL.asyncProgress()}</HeadCol>
      </tr>
    {/snippet}
    {#snippet body({ class: bodyClass })}
      <tbody class={bodyClass}>
        {#each items as item, index (item.id)}
          {@const counted = roadmapItemProgress(item)}
          <TableRow itemIndex={index}>
            <RowCol class="font-mono">
              <span dir="ltr">{item.itemKey}</span>
            </RowCol>
            <RowCol class="whitespace-normal">
              {#if roadmapItemHref(item)}
                <a
                  class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href={roadmapItemHref(item)}
                  data-testid="roadmap-table-title"
                >
                  {item.title}
                </a>
              {:else}
                <span data-testid="roadmap-table-title">{item.title}</span>
              {/if}
            </RowCol>
            <RowCol>{item.kind === 'release' ? $LL.roadmapKindRelease() : (item.type?.name ?? '')}</RowCol>
            <RowCol>{item.restricted ? $LL.roadmapRestricted() : (item.projectName ?? '')}</RowCol>
            <RowCol>{status(item)}</RowCol>
            <RowCol>{item.priority?.name ?? ''}</RowCol>
            <RowCol>{(item.assignees ?? []).join(', ')}</RowCol>
            <RowCol>{(item.labels ?? []).join(', ')}</RowCol>
            <RowCol>{item.startDate}</RowCol>
            <RowCol>{item.endDate}</RowCol>
            <RowCol>{counted ? `${counted.done}/${counted.total}` : ''}</RowCol>
          </TableRow>
        {/each}
      </tbody>
    {/snippet}
  </Table>
</div>
