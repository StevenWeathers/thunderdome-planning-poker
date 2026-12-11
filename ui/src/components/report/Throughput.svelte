<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import LL from '../../i18n/i18n-svelte';
  import { round } from './figures';
  import type { CycleTimeItem, ReportUnit } from '../../types/report';

  interface Props {
    /** delivered within the period */
    items: CycleTimeItem[];
    /** how many days back the period goes */
    days: number;
    unit: ReportUnit;
  }

  let { items, days, unit }: Props = $props();

  const width = 800;
  const height = 280;
  const margin = { top: 10, right: 16, bottom: 28, left: 44 };

  const mondayOf = (moment: number) => {
    const day = new Date(moment);
    day.setHours(0, 0, 0, 0);
    day.setDate(day.getDate() - ((day.getDay() + 6) % 7));

    return day;
  };
  const dayName = (date: Date) => date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
  const amountOf = (item: CycleTimeItem) => (unit === 'points' ? item.points : 1);

  const now = Date.now();
  // every week of the period, those with nothing too; the first and last are usually only partly in it
  const weeks = $derived.by(() => {
    const totals = new Map<number, number>();
    for (const week = mondayOf(now - days * 86400000); week.getTime() <= now; week.setDate(week.getDate() + 7)) {
      totals.set(week.getTime(), 0);
    }
    for (const item of items) {
      const week = mondayOf(Date.parse(item.finishedAt)).getTime();
      totals.set(week, (totals.get(week) ?? 0) + amountOf(item));
    }

    return [...totals].sort(([a], [b]) => a - b).map(([start, total]) => ({ start: new Date(start), total }));
  });
  // over the length of the period, so that its partial weeks don't pull it down
  const average = $derived(items.reduce((sum, item) => sum + amountOf(item), 0) / (days / 7));

  const y = $derived(
    scaleLinear()
      .domain([0, Math.max(1, ...weeks.map(week => week.total))])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );
  const slot = $derived((width - margin.left - margin.right) / Math.max(1, weeks.length));
  const bar = $derived(Math.min(36, slot * 0.7));
  // as many dates as fit without running into each other
  const labelEvery = $derived(Math.ceil(weeks.length / 8));
</script>

{#if items.length === 0}
  <p class="py-4 text-gray-600 dark:text-gray-400">{$LL.reportNoCycle()}</p>
{:else}
  <p class="mb-2 text-sm font-semibold" data-testid="throughput-average">
    {$LL.reportThroughputAverage({ value: round(average) })}
  </p>

  <!-- time runs left to right in either reading direction -->
  <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.reportThroughput()} dir="ltr">
    {#each y.ticks(5) as tick (tick)}
      <line x1={margin.left} x2={width - margin.right} y1={y(tick)} y2={y(tick)} class="stroke-gray-200 dark:stroke-gray-700" />
      <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
        {tick}
      </text>
    {/each}
    {#each weeks as week, index (week.start.getTime())}
      {@const middle = margin.left + slot * index + slot / 2}
      <rect x={middle - bar / 2} y={y(week.total)} width={bar} height={y(0) - y(week.total)} class="fill-indigo-600 dark:fill-indigo-400">
        <title>{dayName(week.start)}: {round(week.total)}</title>
      </rect>
      {#if index % labelEvery === 0}
        <text x={middle} y={height - 8} text-anchor="middle" class="fill-gray-500 text-xs dark:fill-gray-400">
          {dayName(week.start)}
        </text>
      {/if}
    {/each}
  </svg>

  <details class="mt-3">
    <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
    <div class="overflow-x-auto">
      <table class="mt-2 w-full text-sm" data-testid="throughput-table">
        <thead>
          <tr>
            <th class="py-1 pe-4 text-start">{$LL.reportWeekOf()}</th>
            <th class="py-1 text-start">{unit === 'points' ? $LL.reportPoints() : $LL.reportItems()}</th>
          </tr>
        </thead>
        <tbody>
          {#each weeks.toReversed() as week (week.start.getTime())}
            <tr class="border-t border-gray-200 dark:border-gray-700">
              <td class="py-1 pe-4">{week.start.toLocaleDateString()}</td>
              <td class="py-1">{round(week.total)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </details>
{/if}
