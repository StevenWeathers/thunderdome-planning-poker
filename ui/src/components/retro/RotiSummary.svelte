<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { ROTI_SCORES, rotiSummary } from './roti';

  interface Props {
    counts?: number[];
  }

  let { counts = [] }: Props = $props();

  const summary = $derived(rotiSummary(counts));
  const most = $derived(Math.max(1, ...counts));
</script>

<div data-testid="retro-roti-summary">
  {#if summary.total === 0}
    <p class="text-gray-600 dark:text-gray-400" data-testid="retro-roti-none">{$LL.retroRotiNone()}</p>
  {:else}
    <p class="font-semibold" data-testid="retro-roti-average">
      {$LL.retroRotiSummary({ average: summary.average, count: summary.total })}
    </p>
    <ul class="mt-2 space-y-1" dir="ltr">
      {#each ROTI_SCORES as score (score)}
        <li class="flex items-center gap-2" aria-label={$LL.retroRotiBar({ score, count: counts[score - 1] ?? 0 })}>
          <span class="w-4 text-end tabular-nums" aria-hidden="true">{score}</span>
          <span class="flex-1 h-3 rounded bg-gray-200 dark:bg-gray-700 overflow-hidden" aria-hidden="true">
            <span
              class="block h-full rounded bg-blue-600 dark:bg-sky-400"
              style:width="{((counts[score - 1] ?? 0) / most) * 100}%"
            ></span>
          </span>
          <span class="w-6 tabular-nums" aria-hidden="true">{counts[score - 1] ?? 0}</span>
        </li>
      {/each}
    </ul>
  {/if}
</div>
