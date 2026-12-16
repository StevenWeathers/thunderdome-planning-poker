<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import HollowButton from '../global/HollowButton.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { controlLimits, controlMinItems, round, shortDate } from './figures';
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

  // those never in progress have no cycle time
  const measured = $derived(
    items.flatMap(item => (item.cycleDays === null ? [] : [{ ...item, cycleDays: item.cycleDays }])),
  );
  const limits = $derived(controlLimits(measured.map(item => item.cycleDays)));
  const isOutlier = (value: number) =>
    limits.upper !== null && limits.lower !== null && (value > limits.upper || value < limits.lower);
  const outliers = $derived(measured.filter(item => isOutlier(item.cycleDays)));

  const now = Date.now();
  const x = $derived(
    scaleLinear()
      .domain([now - days * 86400000, now])
      .range([margin.left, width - margin.right]),
  );
  const y = $derived(
    scaleLinear()
      .domain([0, Math.max(1, limits.upper ?? 0, ...measured.map(item => item.cycleDays))])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );

  function exportCsv() {
    downloadReport('control-chart', [
      [
        $LL.timesheetTicket(),
        $LL.workItemTitle(),
        $LL.reportFinished(),
        $LL.reportCycle(),
        $LL.reportMean(),
        $LL.reportLowerLimit(),
        $LL.reportUpperLimit(),
        $LL.reportOutlier(),
      ],
      ...measured.map(item => [
        item.itemKey,
        item.title,
        localDay(item.finishedAt),
        item.cycleDays,
        limits.average,
        limits.lower,
        limits.upper,
        isOutlier(item.cycleDays) ? $LL.yes() : '',
      ]),
    ]);
  }
</script>

{#snippet itemLink(item: CycleTimeItem)}
  <a class="text-blue-600 hover:underline dark:text-sky-400" href="{appRoutes.projects}/{projectId}/items/{item.id}">
    <span class="font-mono" dir="ltr">{item.itemKey}</span>
    {item.title}
  </a>
{/snippet}

<p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.reportControlHelp()}</p>

{#if measured.length === 0}
  <p class="py-4 text-gray-600 dark:text-gray-400">{$LL.reportNoCycle()}</p>
{:else}
  <div class="mb-3 flex flex-wrap items-start justify-between gap-3">
    <dl class="flex flex-wrap gap-6">
      <div data-testid="control-average">
        <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportMean()}</dt>
        <dd class="font-rajdhani text-2xl font-semibold">{$LL.reportDays({ value: round(limits.average) })}</dd>
      </div>
      {#if limits.upper !== null}
        <div data-testid="control-upper">
          <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportUpperLimit()}</dt>
          <dd class="font-rajdhani text-2xl font-semibold">{$LL.reportDays({ value: round(limits.upper) })}</dd>
        </div>
        <div data-testid="control-outliers">
          <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.reportOutliers()}</dt>
          <dd class="font-rajdhani text-2xl font-semibold">{outliers.length}</dd>
        </div>
      {/if}
    </dl>
    <HollowButton onClick={exportCsv} testid="control-export">{$LL.timesheetExport()}</HollowButton>
  </div>
  {#if limits.upper === null}
    <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.reportControlFew({ count: controlMinItems })}</p>
  {/if}

  <!-- time runs left to right in either reading direction -->
  <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.reportControlChart()} dir="ltr">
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
    <line x1={margin.left} x2={width - margin.right} y1={y(limits.average)} y2={y(limits.average)} stroke-width="2" stroke-dasharray="6 4" class="stroke-indigo-600 dark:stroke-indigo-400" />
    {#if limits.upper !== null}
      <line x1={margin.left} x2={width - margin.right} y1={y(limits.upper)} y2={y(limits.upper)} stroke-width="2" stroke-dasharray="2 3" class="stroke-amber-500" data-testid="line-upper" />
    {/if}
    <!-- a limit below zero can't be crossed -->
    {#if limits.lower}
      <line x1={margin.left} x2={width - margin.right} y1={y(limits.lower)} y2={y(limits.lower)} stroke-width="2" stroke-dasharray="2 3" class="stroke-amber-500" data-testid="line-lower" />
    {/if}
    {#each measured as item (item.id)}
      {@const cx = x(Date.parse(item.finishedAt))}
      {@const cy = y(item.cycleDays)}
      {#if isOutlier(item.cycleDays)}
        <!-- a shape of its own, so that color alone doesn't tell them apart -->
        <path d="M{cx} {cy - 8}L{cx + 8} {cy}L{cx} {cy + 8}L{cx - 8} {cy}Z" class="fill-red-600 dark:fill-red-500" data-testid="outlier">
          <title>{item.itemKey}: {round(item.cycleDays)} ({$LL.reportOutlier()})</title>
        </path>
      {:else}
        <circle {cx} {cy} r="5" class="fill-indigo-600/70 dark:fill-indigo-400/70">
          <title>{item.itemKey}: {round(item.cycleDays)}</title>
        </circle>
      {/if}
    {/each}
  </svg>

  <ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
    <li class="flex items-center gap-2">
      <span class="inline-block w-6 border-t-2 border-dashed border-indigo-600 dark:border-indigo-400" aria-hidden="true"></span>{$LL.reportMean()}
    </li>
    {#if limits.upper !== null}
      <li class="flex items-center gap-2">
        <span class="inline-block w-6 border-t-2 border-dotted border-amber-500" aria-hidden="true"></span>{limits.lower
          ? `${$LL.reportLowerLimit()}, ${$LL.reportUpperLimit()}`
          : $LL.reportUpperLimit()}
      </li>
      <li class="flex items-center gap-2">
        <span class="inline-block h-2.5 w-2.5 rotate-45 bg-red-600 dark:bg-red-500" aria-hidden="true"></span>{$LL.reportOutlier()}
      </li>
    {/if}
  </ul>

  <details class="mt-3">
    <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
    <div class="max-h-80 overflow-auto">
      <table class="mt-2 w-full text-sm" data-testid="control-table">
        <thead>
          <tr>
            <th class="py-1 pe-4 text-start">{$LL.workItemTitle()}</th>
            <th class="py-1 pe-4 text-start">{$LL.reportFinished()}</th>
            <th class="py-1 pe-4 text-start">{$LL.reportCycle()}</th>
            <th class="py-1 text-start">{$LL.reportOutlier()}</th>
          </tr>
        </thead>
        <tbody>
          {#each measured.toReversed() as item (item.id)}
            <tr class="border-t border-gray-200 dark:border-gray-700">
              <td class="py-1 pe-4 break-words">{@render itemLink(item)}</td>
              <td class="py-1 pe-4">{new Date(item.finishedAt).toLocaleDateString()}</td>
              <td class="py-1 pe-4">{round(item.cycleDays)}</td>
              <td class="py-1">{isOutlier(item.cycleDays) ? $LL.yes() : ''}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </details>
{/if}
