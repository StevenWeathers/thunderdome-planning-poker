<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { bandClasses, impactLabel, likelihoodLabel, ratings, scoreBand } from './riskLabels';

  import type { Risk } from '../../types/risk';

  export type HeatMapCell = { likelihood: number; impact: number };

  interface Props {
    /** those the list shows before a cell is picked, which the map counts */
    risks: Risk[];
    selected: HeatMapCell | null;
    onSelect: (cell: HeatMapCell | null) => void;
  }

  let { risks, selected, onSelect }: Props = $props();

  const counts = $derived.by(() => {
    const found: Record<string, number> = {};
    for (const risk of risks) {
      const key = `${risk.likelihood}-${risk.impact}`;
      found[key] = (found[key] ?? 0) + 1;
    }

    return found;
  });

  // the most likely at the top, as a chart has it
  const likelihoods = ratings.toReversed();

  function toggle(likelihood: number, impact: number) {
    const same = selected?.likelihood === likelihood && selected?.impact === impact;
    onSelect(same ? null : { likelihood, impact });
  }
</script>

<section aria-label={$LL.riskHeatMap()}>
  <table class="w-full max-w-2xl table-fixed border-separate border-spacing-1 text-center text-sm">
    <thead>
      <tr>
        <td class="text-xs font-semibold uppercase text-gray-500 dark:text-gray-400">
          {$LL.riskLikelihood()} / {$LL.riskImpact()}
        </td>
        {#each ratings as impact (impact)}
          <th scope="col" class="break-words text-xs font-medium text-gray-600 dark:text-gray-300">
            {impact}. {impactLabel($LL, impact)}
          </th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each likelihoods as likelihood (likelihood)}
        <tr>
          <th scope="row" class="break-words text-start text-xs font-medium text-gray-600 dark:text-gray-300">
            {likelihood}. {likelihoodLabel($LL, likelihood)}
          </th>
          {#each ratings as impact (impact)}
            {@const count = counts[`${likelihood}-${impact}`] ?? 0}
            {@const active = selected?.likelihood === likelihood && selected?.impact === impact}
            <td>
              <button
                type="button"
                class="h-10 w-full rounded font-semibold focus:outline-none focus:ring-2 focus:ring-blue-500 {bandClasses[
                  scoreBand(likelihood * impact)
                ]} {active ? 'ring-2 ring-blue-600 dark:ring-blue-300' : ''}"
                aria-pressed={active}
                aria-label={$LL.riskHeatMapCell({
                  likelihood: likelihoodLabel($LL, likelihood),
                  impact: impactLabel($LL, impact),
                  count,
                })}
                data-testid="risk-cell-{likelihood}-{impact}"
                onclick={() => toggle(likelihood, impact)}
              >
                {count || ''}
              </button>
            </td>
          {/each}
        </tr>
      {/each}
    </tbody>
  </table>
</section>
