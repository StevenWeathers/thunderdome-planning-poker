<script lang="ts">
  import { formatDuration, formatHours } from './worklogTime';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    originalEstimateHours?: number;
    totalMinutes: number;
    testidPrefix: string;
  }

  let { originalEstimateHours = 0, totalMinutes, testidPrefix }: Props = $props();

  // Minutes logged beyond (positive) or short of (negative) the estimate; null until work is logged.
  const variance = $derived(
    originalEstimateHours > 0 && totalMinutes > 0 ? totalMinutes - Math.round(originalEstimateHours * 60) : null,
  );
</script>

{#if originalEstimateHours > 0}
  <div class="flex gap-2">
    <dt class="font-semibold">{$LL.workItemOriginalEstimate()}</dt>
    <dd data-testid="{testidPrefix}-estimate">{formatHours(originalEstimateHours)}</dd>
  </div>
{/if}
{#if variance !== null}
  <div class="flex gap-2">
    <dt class="font-semibold">
      {variance > 0
        ? $LL.workItemWorklogOver()
        : variance < 0
          ? $LL.workItemWorklogUnder()
          : $LL.workItemWorklogOnEstimate()}
    </dt>
    <dd
      class={variance > 0 ? 'text-red-600 dark:text-red-400' : variance < 0 ? 'text-green-700 dark:text-green-400' : ''}
      data-testid="{testidPrefix}-variance"
    >
      {formatDuration(Math.abs(variance))}
    </dd>
  </div>
{/if}
