<script lang="ts">
  import { fieldEnabled, useProjectFeatures } from '../project/projectFeatures';
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { defaultColumns, tableColumns, type ItemTableColumn } from './itemTable';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    columns: ItemTableColumn[];
    toggleClose: () => void;
    onSave: (columns: ItemTableColumn[]) => void;
  }

  let { columns, toggleClose, onSave }: Props = $props();

  let chosen = $state<ItemTableColumn[]>(untrack(() => [...columns]));

  const label = (column: ItemTableColumn): string =>
    ({
      key: $LL.workItemTableKey(),
      title: $LL.workItemTitle(),
      type: $LL.workItemType(),
      status: $LL.workItemStatus(),
      priority: $LL.workItemPriority(),
      points: $LL.workItemStoryPoints(),
      estimate: $LL.workItemOriginalEstimate(),
      assignee: $LL.workItemAssignees(),
      reporter: $LL.workItemReporter(),
      sprint: $LL.workItemSprint(),
      release: $LL.workItemRelease(),
      parent: $LL.workItemParent(),
      labels: $LL.workItemLabels(),
      startDate: $LL.workItemStartDate(),
      endDate: $LL.workItemEndDate(),
      created: $LL.workItemTableCreated(),
      updated: $LL.workItemTableUpdated(),
    })[column];

  function toggle(column: ItemTableColumn, checked: boolean) {
    chosen = checked ? [...chosen, column] : chosen.filter(other => other !== column);
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    // always in the table's order, whichever was chosen first
    onSave(tableColumns.filter(column => chosen.includes(column)));
  }

  const featureOn = useProjectFeatures();
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.workItemTableColumns()} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} class="space-y-4 text-gray-800 dark:text-gray-200">
    <p class="text-lg font-semibold">{$LL.workItemTableColumns()}</p>
    <ul class="grid grid-cols-1 gap-2 sm:grid-cols-2">
      {#each tableColumns.filter(column => fieldEnabled(column, featureOn)) as column (column)}
        <li>
          <label class="flex cursor-pointer items-center gap-2">
            <input
              type="checkbox"
              class="h-4 w-4"
              checked={chosen.includes(column)}
              disabled={column === 'title'}
              onchange={event => toggle(column, event.currentTarget.checked)}
              data-testid="table-column-{column}"
            />
            {label(column)}
          </label>
        </li>
      {/each}
    </ul>
    <div class="flex flex-wrap justify-between gap-2">
      <HollowButton onClick={() => (chosen = [...defaultColumns])} testid="table-columns-reset">
        {$LL.workItemTableColumnsReset()}
      </HollowButton>
      <div class="flex gap-2">
        <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
        <SolidButton type="submit" testid="table-columns-save">{$LL.save()}</SolidButton>
      </div>
    </div>
  </form>
</Modal>
