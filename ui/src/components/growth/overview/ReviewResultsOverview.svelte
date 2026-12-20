<script lang="ts">
  import LL, { locale } from '../../../i18n/i18n-svelte';
  import { formatDay, resultStanding } from '../../reviewCycle/reviewCycles';

  import type { ReviewResultCycle } from '../../../types/reviewCycle';

  interface Props {
    /** the most recent */
    cycle: ReviewResultCycle;
  }

  let { cycle }: Props = $props();
</script>

<p class="font-semibold break-words" dir="auto">{cycle.name}</p>
<p class="text-gray-500 dark:text-gray-400">
  {formatDay($locale, cycle.periodStart)} – {formatDay($locale, cycle.periodEnd)}
</p>
<ul>
  {#each cycle.people.slice(0, 3) as person (person.id)}
    <li dir="auto">{person.own ? $LL.reviewResultsOwn() : person.name} · {resultStanding($LL, person)}</li>
  {/each}
</ul>
