<script lang="ts">
  import { untrack } from 'svelte';
  import { scaleLinear } from 'd3-scale';
  import LL from '../../i18n/i18n-svelte';
  import { round, shortDate } from './figures';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReleaseBurnup, ReportUnit } from '../../types/report';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    releaseId: string;
    releaseName: string;
    unit: ReportUnit;
  }

  let { xfetch, notifications, projectPrefix, releaseId, releaseName, unit }: Props = $props();

  const width = 800;
  const height = 300;
  const margin = { top: 10, right: 16, bottom: 28, left: 44 };

  let burnup = $state<ReleaseBurnup | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  function load(id: string) {
    const request = ++latest;
    burnup = null;
    // the days are the viewer's own
    const offset = -new Date().getTimezoneOffset();

    xfetch(`${projectPrefix}/releases/${id}/burnup?offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          burnup = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.reportError());
      });
  }

  $effect(() => {
    const id = releaseId;
    untrack(() => load(id));
  });

  const days = $derived(burnup?.days ?? []);
  const highest = $derived(Math.max(1, ...days.map(day => day.scope?.[unit] ?? 0)));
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
  const line = (read: (day: (typeof days)[number]) => number | undefined) =>
    days.flatMap((day, index) => {
      const value = read(day);

      return value === undefined ? [] : [`${x(index)},${y(value)}`];
    }).join(' ');
  const targetIndex = $derived(days.findIndex(day => day.date === burnup?.targetDate));
  // too many dates would run into each other
  const every = $derived(Math.max(1, Math.ceil(days.length / 8)));
</script>

{#if burnup}
  <!-- time runs left to right in either reading direction -->
  <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.reportReleaseBurnupOf({ name: releaseName })} dir="ltr">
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
    {#if targetIndex >= 0}
      <line x1={x(targetIndex)} x2={x(targetIndex)} y1={margin.top} y2={height - margin.bottom} stroke-width="2" stroke-dasharray="6 4" class="stroke-gray-400" data-testid="line-target" />
    {/if}
    <polyline points={line(day => day.scope?.[unit])} fill="none" stroke-width="2" stroke-dasharray="2 3" class="stroke-amber-500" data-testid="line-scope" />
    <polyline points={line(day => day.done?.[unit])} fill="none" stroke-width="3" class="stroke-indigo-600 dark:stroke-indigo-400" data-testid="line-done" />
  </svg>

  <ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
    <li class="flex items-center gap-2">
      <span class="inline-block h-1 w-6 bg-indigo-600 dark:bg-indigo-400" aria-hidden="true"></span>{$LL.reportDone()}
    </li>
    <li class="flex items-center gap-2">
      <span class="inline-block w-6 border-t-2 border-dotted border-amber-500" aria-hidden="true"></span>{$LL.reportScope()}
    </li>
    {#if targetIndex >= 0}
      <li class="flex items-center gap-2">
        <span class="inline-block w-6 border-t-2 border-dashed border-gray-400" aria-hidden="true"></span>{$LL.reportTargetDate()}
      </li>
    {/if}
  </ul>

  <details class="mt-3">
    <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
    <div class="max-h-80 overflow-auto">
      <table class="mt-2 w-full text-start text-sm" data-testid="burnup-table">
        <thead>
          <tr>
            <th class="py-1 pe-4 text-start">{$LL.reportDate()}</th>
            <th class="py-1 pe-4 text-start">{$LL.reportDone()}</th>
            <th class="py-1 text-start">{$LL.reportScope()}</th>
          </tr>
        </thead>
        <tbody>
          {#each days as day (day.date)}
            <tr class="border-t border-gray-200 dark:border-gray-700">
              <td class="py-1 pe-4">{shortDate(day.date)}</td>
              <td class="py-1 pe-4">{day.done ? round(day.done[unit]) : ''}</td>
              <td class="py-1">{day.scope ? round(day.scope[unit]) : ''}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </details>
{:else}
  <div class="min-h-40"></div>
{/if}
