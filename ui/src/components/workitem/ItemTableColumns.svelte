<script lang="ts">
  import { fieldEnabled, useProjectFeatures } from '../project/projectFeatures';
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { defaultColumns, tableColumns, type BuiltInColumn, type ItemTableColumn } from './itemTable';
  import { isFieldRef } from './itemFilters';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import type { CustomField } from '../../types/workitem';

  // as many as the server shows in a view
  const maxFieldColumns = 10;

  interface Props {
    /** the project's custom fields, which can be columns */
    fields?: CustomField[];
    columns: ItemTableColumn[];
    toggleClose: () => void;
    onSave: (columns: ItemTableColumn[]) => void;
  }

  let { fields = [], columns, toggleClose, onSave }: Props = $props();

  let chosen = $state<ItemTableColumn[]>(untrack(() => [...columns]));

  const label = (column: BuiltInColumn): string =>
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
      sprint: $PL.workItemSprint(),
      release: $LL.workItemRelease(),
      parent: $LL.workItemParent(),
      labels: $LL.workItemLabels(),
      startDate: $LL.workItemStartDate(),
      endDate: $LL.workItemEndDate(),
      created: $LL.workItemTableCreated(),
      updated: $LL.workItemTableUpdated(),
      score: $LL.scoringScore(),
    })[column];

  function toggle(column: ItemTableColumn, checked: boolean) {
    chosen = checked ? [...chosen, column] : chosen.filter(other => other !== column);
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    // the table's order, whichever was chosen first, then the fields as they were chosen
    onSave([...tableColumns.filter(column => chosen.includes(column)), ...chosen.filter(isFieldRef)]);
  }

  const featureOn = useProjectFeatures();
  const chosenFields = $derived(chosen.filter(isFieldRef).length);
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
    {#if fields.length}
      <p class="font-semibold" id="table-field-columns">{$LL.customFieldColumns()}</p>
      <ul class="grid grid-cols-1 gap-2 sm:grid-cols-2" aria-labelledby="table-field-columns">
        {#each fields as field (field.id)}
          {@const column = `cf.${field.id}` as const}
          <li>
            <label class="flex cursor-pointer items-center gap-2">
              <input
                type="checkbox"
                class="h-4 w-4"
                checked={chosen.includes(column)}
                disabled={!chosen.includes(column) && chosenFields >= maxFieldColumns}
                onchange={event => toggle(column, event.currentTarget.checked)}
                data-testid="table-column-{column}"
              />
              {field.name}
            </label>
          </li>
        {/each}
      </ul>
      {#if chosenFields >= maxFieldColumns}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.customFieldColumnsLimit({ max: maxFieldColumns })}</p>
      {/if}
    {/if}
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
