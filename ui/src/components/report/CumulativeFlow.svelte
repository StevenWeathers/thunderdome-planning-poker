<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import LL from '../../i18n/i18n-svelte';
  import { shortDate } from './figures';
  import type { FlowDay } from '../../types/report';

  interface Props {
    /** the end of each day of the period, earliest first */
    days: FlowDay[];
  }

  let { days }: Props = $props();

  const width = 800;
  const height = 300;
  const margin = { top: 10, right: 16, bottom: 28, left: 44 };

  const highest = $derived(Math.max(1, ...days.map(day => day.todo + day.inProgress + day.done)));
  const x = $derived(
    scaleLinear()
      .domain([0, Math.max(1, days.length - 1)])
      .range([margin.left, width - margin.right]),
  );
  const y = $derived(
    scaleLinear()
      .domain([0, highest])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );

  // each band is stacked on the ones under it, done at the bottom as the work flows upward from the backlog
  const bands = $derived.by(() => {
    const read = [
      (day: FlowDay) => [0, day.done],
      (day: FlowDay) => [day.done, day.done + day.inProgress],
      (day: FlowDay) => [day.done + day.inProgress, day.done + day.inProgress + day.todo],
    ];

    return read.map(range => {
      const upper = days.map((day, index) => `${x(index)},${y(range(day)[1])}`);
      const lower = days.map((day, index) => `${x(index)},${y(range(day)[0])}`).reverse();

      return [...upper, ...lower].join(' ');
    });
  });
  // too many dates would run into each other
  const every = $derived(Math.max(1, Math.ceil(days.length / 8)));

  const swatches = [
    { class: 'fill-indigo-600/80 dark:fill-indigo-400/80', label: () => $LL.reportDone() },
    { class: 'fill-amber-500/80', label: () => $LL.reportInProgress() },
    { class: 'fill-gray-400/70', label: () => $LL.reportToDo() },
  ];
</script>

{#if days.every(day => day.todo + day.inProgress + day.done === 0)}
  <p class="py-4 text-gray-600 dark:text-gray-400">{$LL.reportNoFlow()}</p>
{:else}
  <!-- time runs left to right in either reading direction -->
  <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.reportCumulativeFlow()} dir="ltr">
    {#each y.ticks(5) as tick (tick)}
      <line x1={margin.left} x2={width - margin.right} y1={y(tick)} y2={y(tick)} class="stroke-gray-200 dark:stroke-gray-700" />
      <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
        {tick}
      </text>
    {/each}
    {#each days as day, index (day.date)}
      {#if index % every === 0}
        <text x={x(index)} y={height - 8} text-anchor="middle" class="fill-gray-500 text-xs dark:fill-gray-400">
          {shortDate(day.date)}
        </text>
      {/if}
    {/each}
    {#each bands as band, index (index)}
      <polygon points={band} class={swatches[index].class} data-testid="flow-band" />
    {/each}
  </svg>

  <ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
    {#each swatches as swatch (swatch.class)}
      <li class="flex items-center gap-2">
        <svg class="h-3 w-6" viewBox="0 0 24 12" aria-hidden="true"><rect width="24" height="12" class={swatch.class} /></svg>
        {swatch.label()}
      </li>
    {/each}
  </ul>

  <details class="mt-3">
    <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
    <div class="max-h-80 overflow-auto">
      <table class="mt-2 w-full text-start text-sm" data-testid="flow-table">
        <thead>
          <tr>
            <th class="py-1 pe-4 text-start">{$LL.reportDate()}</th>
            <th class="py-1 pe-4 text-start">{$LL.reportToDo()}</th>
            <th class="py-1 pe-4 text-start">{$LL.reportInProgress()}</th>
            <th class="py-1 text-start">{$LL.reportDone()}</th>
          </tr>
        </thead>
        <tbody>
          {#each days.toReversed() as day (day.date)}
            <tr class="border-t border-gray-200 dark:border-gray-700">
              <td class="py-1 pe-4">{shortDate(day.date)}</td>
              <td class="py-1 pe-4">{day.todo}</td>
              <td class="py-1 pe-4">{day.inProgress}</td>
              <td class="py-1">{day.done}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </details>
{/if}
