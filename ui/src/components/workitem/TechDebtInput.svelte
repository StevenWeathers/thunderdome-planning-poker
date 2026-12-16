<script lang="ts">
  import SelectInput from '../forms/SelectInput.svelte';
  import { debtRatingName, debtRatings } from './techDebt';
  import LL from '../../i18n/i18n-svelte';
  import type { DebtRating } from '../../types/workitem';

  interface Props {
    techDebt?: boolean;
    impact?: DebtRating;
    effort?: DebtRating;
  }

  let { techDebt = $bindable(false), impact = $bindable(''), effort = $bindable('') }: Props = $props();
</script>

<div data-testid="tech-debt-input">
  <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
    <input type="checkbox" bind:checked={techDebt} data-testid="tech-debt-checkbox" />
    {$LL.techDebtYes()}
  </label>
  {#if techDebt}
    <div class="mt-2 grid grid-cols-2 gap-2">
      <SelectInput bind:value={impact} aria-label={$LL.techDebtImpact()} data-testid="tech-debt-impact">
        <option value="">{$LL.techDebtImpact()}: {$LL.techDebtNotRated()}</option>
        {#each debtRatings as rating (rating)}
          <option value={rating}>{$LL.techDebtImpact()}: {debtRatingName($LL, rating)}</option>
        {/each}
      </SelectInput>
      <SelectInput bind:value={effort} aria-label={$LL.techDebtEffort()} data-testid="tech-debt-effort">
        <option value="">{$LL.techDebtEffort()}: {$LL.techDebtNotRated()}</option>
        {#each debtRatings as rating (rating)}
          <option value={rating}>{$LL.techDebtEffort()}: {debtRatingName($LL, rating)}</option>
        {/each}
      </SelectInput>
    </div>
  {/if}
</div>
