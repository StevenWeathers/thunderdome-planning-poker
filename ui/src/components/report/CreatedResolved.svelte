<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import LL from '../../i18n/i18n-svelte';
  import { shortDate } from './figures';
  import type { CreatedResolvedDay } from '../../types/report';

  interface Props {
    /** each day of the period, earliest first */
    days: CreatedResolvedDay[];
  }

  let { days }: Props = $props();

  const width = 800;
  const height = 280;
  const margin = { top: 10, right: 16, bottom: 28, left: 44 };

  // the running totals over the period, which show whether work comes in faster than it is finished
  const running = $derived.by(() => {
    let created = 0;
    let resolved = 0;

    return days.map(day => ({ date: day.date, created: (created += day.created), resolved: (resolved += day.resolved) }));
  });
  const created = $derived(running.at(-1)?.created ?? 0);
  const resolved = $derived(running.at(-1)?.resolved ?? 0);
  const net = $derived(created - resolved);

  const x = $derived(
    scaleLinear()
      .domain([0, Math.max(1, days.length - 1)])
      .range([margin.left, width - margin.right]),
  );
  const y = $derived(
    scaleLinear()
      .domain([0, Math.max(1, created, resolved)])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );
  const line = (read: (day: (typeof running)[number]) => number) =>
    running.map((day, index) => `${x(index)},${y(read(day))}`).join(' ');
  // too many dates would run into each other
  const every = $derived(Math.max(1, Math.ceil(days.length / 8)));
</script>

<dl class="mb-3 flex flex-wrap gap-6">
  <div data-testid="created-total">
    <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportCreated()}</dt>
    <dd class="font-rajdhani text-2xl font-semibold">{created}</dd>
  </div>
  <div data-testid="resolved-total">
    <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportResolved()}</dt>
    <dd class="font-rajdhani text-2xl font-semibold">{resolved}</dd>
  </div>
  <div data-testid="net-total">
    <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportNetChange()}</dt>
    <dd class="font-rajdhani text-2xl font-semibold">{net > 0 ? `+${net}` : net}</dd>
  </div>
</dl>

<!-- time runs left to right in either reading direction -->
<svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.reportCreatedResolved()} dir="ltr">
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
  <polyline points={line(day => day.created)} fill="none" stroke-width="2" stroke-dasharray="2 3" class="stroke-amber-500" data-testid="line-created" />
  <polyline points={line(day => day.resolved)} fill="none" stroke-width="3" class="stroke-indigo-600 dark:stroke-indigo-400" data-testid="line-resolved" />
</svg>

<ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
  <li class="flex items-center gap-2">
    <span class="inline-block w-6 border-t-2 border-dotted border-amber-500" aria-hidden="true"></span>{$LL.reportCreated()}
  </li>
  <li class="flex items-center gap-2">
    <span class="inline-block h-1 w-6 bg-indigo-600 dark:bg-indigo-400" aria-hidden="true"></span>{$LL.reportResolved()}
  </li>
</ul>

<details class="mt-3">
  <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
  <div class="max-h-80 overflow-auto">
    <table class="mt-2 w-full text-start text-sm" data-testid="created-table">
      <thead>
        <tr>
          <th class="py-1 pe-4 text-start">{$LL.reportDate()}</th>
          <th class="py-1 pe-4 text-start">{$LL.reportCreated()}</th>
          <th class="py-1 text-start">{$LL.reportResolved()}</th>
        </tr>
      </thead>
      <tbody>
        {#each days.toReversed() as day (day.date)}
          <tr class="border-t border-gray-200 dark:border-gray-700">
            <td class="py-1 pe-4">{shortDate(day.date)}</td>
            <td class="py-1 pe-4">{day.created}</td>
            <td class="py-1">{day.resolved}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
</details>
