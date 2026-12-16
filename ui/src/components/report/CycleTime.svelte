<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import HollowButton from '../global/HollowButton.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { average, median, percentile, round, shortDate } from './figures';
  import { downloadReport, localDay } from './reportCsv';
  import type { CycleTimeItem } from '../../types/report';

  interface Props {
    /** finished within the period, earliest first */
    items: CycleTimeItem[];
    /** how many days back the period goes */
    days: number;
    projectId: string;
  }

  let { items, days, projectId }: Props = $props();

  const width = 800;
  const height = 280;
  const margin = { top: 10, right: 16, bottom: 28, left: 44 };
  const group = $props.id();

  let measure = $state<'cycleDays' | 'leadDays'>('cycleDays');

  // those never in progress have no cycle time
  const measured = $derived(items.filter(item => item[measure] !== null));
  const taken = $derived(measured.map(item => item[measure]!));
  const middle = $derived(median(taken));
  const most = $derived(percentile(taken, 0.85));

  const now = Date.now();
  const x = $derived(
    scaleLinear()
      .domain([now - days * 86400000, now])
      .range([margin.left, width - margin.right]),
  );
  const y = $derived(
    scaleLinear()
      .domain([0, Math.max(1, ...taken)])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );

  function exportCsv() {
    downloadReport('cycle-time', [
      [
        $LL.timesheetTicket(),
        $LL.workItemTitle(),
        $LL.reportFinished(),
        $LL.reportCycle(),
        $LL.reportLead(),
        $LL.reportPoints(),
      ],
      ...items.map(item => [
        item.itemKey,
        item.title,
        localDay(item.finishedAt),
        item.cycleDays,
        item.leadDays,
        item.points,
      ]),
    ]);
  }
</script>

<fieldset class="mb-3 flex flex-wrap items-center gap-3 text-sm">
  <legend class="sr-only">{$LL.reportTimeMeasured()}</legend>
  <label class="flex items-center gap-1">
    <input type="radio" name={group} value="cycleDays" bind:group={measure} />
    {$LL.reportCycle()}
  </label>
  <label class="flex items-center gap-1">
    <input type="radio" name={group} value="leadDays" bind:group={measure} />
    {$LL.reportLead()}
  </label>
</fieldset>

{#if measured.length === 0}
  <p class="py-4 text-gray-600 dark:text-gray-400">{$LL.reportNoCycle()}</p>
{:else}
  <div class="mb-3 flex flex-wrap items-start justify-between gap-3">
  <dl class="flex flex-wrap gap-6">
    <div data-testid="cycle-average">
      <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportMean()}</dt>
      <dd class="font-rajdhani text-2xl font-semibold">{$LL.reportDays({ value: round(average(taken)) })}</dd>
    </div>
    <div data-testid="cycle-median">
      <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportMedian()}</dt>
      <dd class="font-rajdhani text-2xl font-semibold">{$LL.reportDays({ value: round(middle) })}</dd>
    </div>
    <div data-testid="cycle-percentile">
      <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportPercentile()}</dt>
      <dd class="font-rajdhani text-2xl font-semibold">{$LL.reportDays({ value: round(most) })}</dd>
    </div>
    <div data-testid="cycle-count">
      <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportItems()}</dt>
      <dd class="font-rajdhani text-2xl font-semibold">{measured.length}</dd>
    </div>
  </dl>
  <HollowButton onClick={exportCsv} testid="cycle-export">{$LL.timesheetExport()}</HollowButton>
  </div>

  <!-- time runs left to right in either reading direction -->
  <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.reportCycleTime()} dir="ltr">
    {#each y.ticks(5) as tick (tick)}
      <line x1={margin.left} x2={width - margin.right} y1={y(tick)} y2={y(tick)} class="stroke-gray-200 dark:stroke-gray-700" />
      <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
        {tick}
      </text>
    {/each}
    {#each [0, 0.25, 0.5, 0.75, 1] as share (share)}
      {@const at = now - days * 86400000 * (1 - share)}
      <text x={x(at)} y={height - 8} text-anchor={share === 0 ? 'start' : share === 1 ? 'end' : 'middle'} class="fill-gray-500 text-xs dark:fill-gray-400">
        {shortDate(new Date(at))}
      </text>
    {/each}
    <line x1={margin.left} x2={width - margin.right} y1={y(middle)} y2={y(middle)} stroke-width="2" stroke-dasharray="6 4" class="stroke-indigo-600 dark:stroke-indigo-400" />
    <line x1={margin.left} x2={width - margin.right} y1={y(most)} y2={y(most)} stroke-width="2" stroke-dasharray="2 3" class="stroke-amber-500" />
    {#each measured as item (item.id)}
      <circle cx={x(Date.parse(item.finishedAt))} cy={y(item[measure]!)} r="5" class="fill-indigo-600/70 dark:fill-indigo-400/70">
        <title>{item.itemKey}: {round(item[measure]!)}</title>
      </circle>
    {/each}
  </svg>

  <ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
    <li class="flex items-center gap-2">
      <span class="inline-block w-6 border-t-2 border-dashed border-indigo-600 dark:border-indigo-400" aria-hidden="true"></span>{$LL.reportMedian()}
    </li>
    <li class="flex items-center gap-2">
      <span class="inline-block w-6 border-t-2 border-dotted border-amber-500" aria-hidden="true"></span>{$LL.reportPercentile()}
    </li>
  </ul>

  <details class="mt-3">
    <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
    <div class="overflow-x-auto">
      <table class="mt-2 w-full text-sm" data-testid="cycle-table">
        <thead>
          <tr>
            <th class="py-1 pe-4 text-start">{$LL.workItemTitle()}</th>
            <th class="py-1 pe-4 text-start">{$LL.reportFinished()}</th>
            <th class="py-1 pe-4 text-start">{$LL.reportCycle()}</th>
            <th class="py-1 text-start">{$LL.reportLead()}</th>
          </tr>
        </thead>
        <tbody>
          {#each items.toReversed() as item (item.id)}
            <tr class="border-t border-gray-200 dark:border-gray-700">
              <td class="py-1 pe-4 break-words">
                <a class="text-blue-600 hover:underline dark:text-sky-400" href="{appRoutes.projects}/{projectId}/items/{item.id}">
                  <span class="font-mono" dir="ltr">{item.itemKey}</span>
                  {item.title}
                </a>
              </td>
              <td class="py-1 pe-4">{new Date(item.finishedAt).toLocaleDateString()}</td>
              <td class="py-1 pe-4">{item.cycleDays === null ? $LL.workItemNone() : round(item.cycleDays)}</td>
              <td class="py-1">{round(item.leadDays)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </details>
{/if}
