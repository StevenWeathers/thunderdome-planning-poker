<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import LL, { locale } from '../../../i18n/i18n-svelte';
  import { lineRuns } from './series';

  import type { TrendPoint } from '../../../types/admin-trends';

  interface Props {
    title: string;
    /** YYYY-MM-DD, oldest first */
    days: string[];
    /** up to three, each with a point or a gap for every day */
    series: { label: string; points: TrendPoint[] }[];
    testid: string;
  }

  let { title, days, series, testid }: Props = $props();

  const width = 480;
  const height = 200;
  const margin = { top: 10, right: 12, bottom: 26, left: 42 };
  // told apart by color vision deficient readers too, on both backgrounds; keep the order
  const colors = [
    {
      line: 'stroke-indigo-600 dark:stroke-indigo-500',
      fill: 'fill-indigo-600 dark:fill-indigo-500',
      key: 'bg-indigo-600 dark:bg-indigo-500',
    },
    { line: 'stroke-amber-600', fill: 'fill-amber-600', key: 'bg-amber-600' },
    { line: 'stroke-cyan-600', fill: 'fill-cyan-600', key: 'bg-cyan-600' },
  ];
  // more days than this have too little room for a dot each
  const dottedDays = 31;

  const x = $derived(
    scaleLinear()
      .domain([0, Math.max(1, days.length - 1)])
      .range([margin.left + 4, width - margin.right - 4]),
  );
  const y = $derived(
    scaleLinear()
      .domain([0, Math.max(1, ...series.flatMap(s => s.points.map(p => p?.value ?? 0)))])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );
  // counts have no fractions
  const ticks = $derived(y.ticks(4).filter(Number.isInteger));
  const columnWidth = $derived((x.range()[1] - x.range()[0]) / Math.max(1, days.length - 1));
  const labelled = $derived([0, Math.floor((days.length - 1) / 2), days.length - 1]);
  const hasEstimates = $derived(series.some(s => s.points.some(p => p?.estimated)));

  const number = (value: number) => value.toLocaleString($locale);
  // a range this long reaches the same dates a year apart
  const axisDate = (day: string) =>
    new Date(day).toLocaleDateString($locale, {
      year: days.length > 90 ? 'numeric' : undefined,
      month: 'short',
      day: 'numeric',
      timeZone: 'UTC',
    });
  const fullDate = (day: string) =>
    new Date(day).toLocaleDateString($locale, { year: 'numeric', month: 'short', day: 'numeric', timeZone: 'UTC' });
  const figure = (point: TrendPoint) => {
    if (!point) return $LL.adminTrendsNoData();

    return point.estimated ? $LL.adminTrendsEstimatedValue({ value: number(point.value) }) : number(point.value);
  };

  // a point that no line reaches would otherwise not be seen
  const isAlone = (points: TrendPoint[], index: number) => !points[index - 1] && !points[index + 1];
</script>

<figure class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800 dark:text-white" data-testid={testid}>
  <figcaption class="mb-2 font-semibold">{title}</figcaption>

  <!-- time runs left to right in either reading direction -->
  <div dir="ltr">
    <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={title}>
      {#each ticks as tick (tick)}
        <line x1={margin.left} x2={width - margin.right} y1={y(tick)} y2={y(tick)} class="stroke-gray-200 dark:stroke-gray-700" />
        <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
          {number(tick)}
        </text>
      {/each}
      {#each labelled as index, position (position)}
        <text x={x(index)} y={height - 8} text-anchor={position === 0 ? 'start' : position === 2 ? 'end' : 'middle'} class="fill-gray-500 text-xs dark:fill-gray-400">
          {axisDate(days[index])}
        </text>
      {/each}
      {#each series as { label, points }, s (label)}
        {#each lineRuns(points) as run (run.indexes[0])}
          <polyline
            points={run.indexes.map(i => `${x(i)},${y(points[i]!.value)}`).join(' ')}
            fill="none"
            stroke-width="2"
            stroke-dasharray={run.estimated ? '4 3' : undefined}
            class={colors[s].line}
          />
        {/each}
        {#each points as point, index (index)}
          {#if point && (days.length <= dottedDays || isAlone(points, index))}
            <!-- an estimate is hollow, so that color alone doesn't tell it apart -->
            <circle
              cx={x(index)}
              cy={y(point.value)}
              r="3"
              stroke-width="1.5"
              class={point.estimated ? `fill-white dark:fill-gray-800 ${colors[s].line}` : colors[s].fill}
              data-estimated={point.estimated}
            />
          {/if}
        {/each}
      {/each}
      <!-- a column for each day, so that its figures can be read without aiming at a line -->
      {#each days as day, index (day)}
        <rect x={x(index) - columnWidth / 2} y={margin.top} width={columnWidth} height={height - margin.top - margin.bottom} class="fill-transparent hover:fill-gray-500/10">
          <title>{[fullDate(day), ...series.map(s => `${s.label}: ${figure(s.points[index])}`)].join('\n')}</title>
        </rect>
      {/each}
    </svg>
  </div>

  {#if series.length > 1 || hasEstimates}
    <ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
      {#if series.length > 1}
        {#each series as { label }, s (label)}
          <li class="flex items-center gap-2">
            <span class="inline-block h-1 w-6 {colors[s].key}" aria-hidden="true"></span>{label}
          </li>
        {/each}
      {/if}
      {#if hasEstimates}
        <li class="flex items-center gap-2">
          <span class="inline-block w-6 border-t-2 border-dashed border-gray-500" aria-hidden="true"></span>{$LL.adminTrendsEstimated()}
        </li>
      {/if}
    </ul>
  {/if}

  <details class="mt-3">
    <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
    <div class="max-h-80 overflow-auto">
      <table class="mt-2 w-full text-sm">
        <caption class="sr-only">{title}</caption>
        <thead>
          <tr>
            <th scope="col" class="py-1 pe-4 text-start">{$LL.reportDate()}</th>
            {#each series as { label } (label)}
              <th scope="col" class="py-1 pe-4 text-start">{label}</th>
            {/each}
          </tr>
        </thead>
        <tbody>
          {#each days.map((day, index) => ({ day, index })).reverse() as { day, index } (day)}
            <tr class="border-t border-gray-200 dark:border-gray-700">
              <td class="py-1 pe-4">{fullDate(day)}</td>
              {#each series as { label, points } (label)}
                <td class="py-1 pe-4">{figure(points[index])}</td>
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </details>
</figure>
