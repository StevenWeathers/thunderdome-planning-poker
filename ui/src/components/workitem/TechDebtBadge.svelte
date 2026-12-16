<script lang="ts">
  import { Hammer } from '@lucide/svelte';
  import { debtRatingName } from './techDebt';
  import LL from '../../i18n/i18n-svelte';
  import type { DebtRating } from '../../types/workitem';

  interface Props {
    impact?: DebtRating;
    effort?: DebtRating;
  }

  let { impact = '', effort = '' }: Props = $props();

  const title = $derived(
    impact || effort
      ? `${$LL.techDebtImpact()}: ${debtRatingName($LL, impact)}, ${$LL.techDebtEffort()}: ${debtRatingName($LL, effort)}`
      : undefined,
  );
</script>

<span
  class="inline-flex items-center gap-1 whitespace-nowrap rounded bg-orange-100 px-1.5 text-xs font-semibold uppercase text-orange-900 dark:bg-orange-900 dark:text-orange-100"
  {title}
  data-testid="item-tech-debt-badge"
>
  <Hammer class="h-3 w-3" aria-hidden="true" />
  {$LL.techDebt()}
  {#if title}
    <span class="sr-only">: {title}</span>
  {/if}
</span>
