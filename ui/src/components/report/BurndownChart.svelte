<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import { round, shortDate } from './figures';
  import type { Amount, ReportUnit, SprintBurndown } from '../../types/report';

  interface Props {
    burndown: SprintBurndown;
    unit: ReportUnit;
    /** the accessible name of the chart */
    label: string;
  }

  let { burndown, unit, label }: Props = $props();

  const width = 800;
  const height = 320;
  const margin = { top: 10, right: 16, bottom: 28, left: 44 };

  const highest = $derived(
    Math.max(
      1,
      burndown.start[unit],
      ...burndown.days.flatMap(day => [day.total?.[unit] ?? 0, day.ideal?.[unit] ?? 0]),
    ),
  );
  // the start is at 0, and each day's figure at its end
  const x = $derived(
    scaleLinear()
      .domain([0, Math.max(1, burndown.days.length)])
      .range([margin.left, width - margin.right]),
  );
  const y = $derived(
    scaleLinear()
      .domain([0, highest])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );

  function line(read: (day: SprintBurndown['days'][number]) => Amount | null, origin: number | null) {
    const points = burndown.days.flatMap((day, index) => {
      const amount = read(day);

      return amount ? [`${x(index + 1)},${y(amount[unit])}`] : [];
    });
    if (origin !== null && points.length) {
      // from where the first day with a figure began
      const first = burndown.days.findIndex(day => read(day));
      points.unshift(`${x(first)},${y(origin)}`);
    }

    return points.join(' ');
  }

  const ideal = $derived(line(day => day.ideal, burndown.start[unit]));
  const total = $derived(line(day => day.total, null));
  const remaining = $derived(line(day => day.remaining, burndown.start[unit]));
  // too many dates would run into each other
  const every = $derived(Math.max(1, Math.ceil(burndown.days.length / 8)));
</script>

<!-- time runs left to right in either reading direction -->
<svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={label} dir="ltr">
  {#each y.ticks(5) as tick (tick)}
    <line x1={margin.left} x2={width - margin.right} y1={y(tick)} y2={y(tick)} class="stroke-gray-200 dark:stroke-gray-700" />
    <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
      {tick}
    </text>
  {/each}
  {#each burndown.days as day, index (day.date)}
    {#if index % every === 0}
      <text x={x(index + 1)} y={height - 8} text-anchor="middle" class="fill-gray-500 text-xs dark:fill-gray-400">
        {shortDate(day.date)}
      </text>
    {/if}
  {/each}
  <polyline points={ideal} fill="none" stroke-width="2" stroke-dasharray="6 4" class="stroke-gray-400" data-testid="line-ideal" />
  <polyline points={total} fill="none" stroke-width="2" stroke-dasharray="2 3" class="stroke-amber-500" data-testid="line-total" />
  <polyline points={remaining} fill="none" stroke-width="3" class="stroke-indigo-600 dark:stroke-indigo-400" data-testid="line-remaining" />
  {#each burndown.days as day, index (day.date)}
    {#if day.remaining}
      <circle cx={x(index + 1)} cy={y(day.remaining[unit])} r="4" class="fill-indigo-600 dark:fill-indigo-400">
        <title>{shortDate(day.date)}: {round(day.remaining[unit])}</title>
      </circle>
    {/if}
  {/each}
</svg>

<ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
  <li class="flex items-center gap-2">
    <span class="inline-block h-1 w-6 bg-indigo-600 dark:bg-indigo-400" aria-hidden="true"></span>{$LL.reportRemaining()}
  </li>
  <li class="flex items-center gap-2">
    <span class="inline-block w-6 border-t-2 border-dotted border-amber-500" aria-hidden="true"></span>{$PL.reportTotal()}
  </li>
  <li class="flex items-center gap-2">
    <span class="inline-block w-6 border-t-2 border-dashed border-gray-400" aria-hidden="true"></span>{$LL.reportIdeal()}
  </li>
</ul>

<details class="mt-3">
  <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
  <div class="overflow-x-auto">
    <table class="mt-2 w-full text-start text-sm">
      <thead>
        <tr>
          <th class="py-1 pe-4 text-start">{$LL.reportDate()}</th>
          <th class="py-1 pe-4 text-start">{$LL.reportRemaining()}</th>
          <th class="py-1 pe-4 text-start">{$PL.reportTotal()}</th>
          <th class="py-1 text-start">{$LL.reportIdeal()}</th>
        </tr>
      </thead>
      <tbody>
        {#each burndown.days as day (day.date)}
          <tr class="border-t border-gray-200 dark:border-gray-700">
            <td class="py-1 pe-4">{shortDate(day.date)}</td>
            <td class="py-1 pe-4">{day.remaining ? round(day.remaining[unit]) : ''}</td>
            <td class="py-1 pe-4">{day.total ? round(day.total[unit]) : ''}</td>
            <td class="py-1">{day.ideal ? round(day.ideal[unit]) : ''}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
</details>
