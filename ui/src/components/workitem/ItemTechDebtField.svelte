<script lang="ts">
  import { control, optionClass, plain, rowClass, termClass } from './itemFieldStyles';
  import { debtRatingName, debtRatings } from './techDebt';
  import LL from '../../i18n/i18n-svelte';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    item: WorkItem;
    readOnly?: boolean;
    onSave: (changes: Record<string, unknown>) => void;
  }

  let { item, readOnly = false, onSave }: Props = $props();

  const ratingName = (rating?: string) => debtRatingName($LL, rating);
</script>

<div class={rowClass} data-testid="item-tech-debt">
  <dt class={termClass}><label for="fieldTechDebt">{$LL.techDebt()}</label></dt>
  <dd>
    {#if readOnly}
      <div class={plain}>
        {#if item.techDebt}
          {$LL.techDebtYes()}{#if item.debtImpact || item.debtEffort}
            ({$LL.techDebtImpact()}: {ratingName(item.debtImpact)}, {$LL.techDebtEffort()}: {ratingName(item.debtEffort)}){/if}
        {:else}
          {$LL.workItemNone()}
        {/if}
      </div>
    {:else}
      <label class="flex items-center gap-2 py-1">
        <input
          id="fieldTechDebt"
          type="checkbox"
          class="rounded border-gray-300 text-blue-600 focus:ring-blue-500 dark:border-gray-600 dark:bg-gray-700"
          checked={item.techDebt ?? false}
          onchange={event => onSave({ techDebt: event.currentTarget.checked })}
        />
        <span class="text-sm text-gray-700 dark:text-gray-300">{$LL.techDebtYes()}</span>
      </label>
      {#if item.techDebt}
        <div class="mt-1 grid grid-cols-1 gap-1">
          {#each [{ field: 'debtImpact', label: $LL.techDebtImpact() }, { field: 'debtEffort', label: $LL.techDebtEffort() }] as rated (rated.field)}
            <select
              class={control}
              aria-label={rated.label}
              data-testid="item-{rated.field}"
              value={item[rated.field as 'debtImpact' | 'debtEffort'] ?? ''}
              onchange={event => onSave({ [rated.field]: event.currentTarget.value })}
            >
              <option class={optionClass} value="">{rated.label}: {$LL.techDebtNotRated()}</option>
              {#each debtRatings as rating (rating)}
                <option class={optionClass} value={rating}>{rated.label}: {ratingName(rating)}</option>
              {/each}
            </select>
          {/each}
        </div>
      {/if}
    {/if}
  </dd>
</div>
