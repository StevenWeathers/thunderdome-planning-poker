<script lang="ts">
  import { untrack } from 'svelte';
  import { scaleLinear } from 'd3-scale';
  import SelectInput from '../forms/SelectInput.svelte';
  import { debtRatingName } from '../workitem/techDebt';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TechDebtReport, TechDebtShare } from '../../types/report';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    projectId: string;
  }

  let { xfetch, notifications, projectPrefix, projectId }: Props = $props();

  const periods = [3, 6, 12];
  const width = 800;
  const height = 260;
  const margin = { top: 10, right: 16, bottom: 28, left: 44 };

  let months = $state(6);
  let report = $state<TechDebtReport | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;
    // the months are the viewer's own
    const offset = -new Date().getTimezoneOffset();

    xfetch(`${projectPrefix}/tech-debt?months=${months}&offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          report = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.reportError());
      });
  }

  $effect(() => {
    untrack(load);
  });

  // a share of work, as a whole percentage, nothing when there was no work
  const percent = (share: TechDebtShare) => (share.total ? Math.round((share.debt / share.total) * 100) : 0);
  const shown = (share: TechDebtShare) => (share.total ? `${percent(share)}%` : '–');

  const rows = $derived(report?.months ?? []);
  const x = $derived(
    scaleLinear()
      .domain([0, Math.max(1, rows.length - 1)])
      .range([margin.left, width - margin.right]),
  );
  const highest = $derived(Math.max(10, ...rows.flatMap(row => [percent(row.completed), percent(row.backlog)])));
  const y = $derived(
    scaleLinear()
      .domain([0, highest])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );
  const line = (read: (row: (typeof rows)[number]) => TechDebtShare) =>
    rows
      .map((row, index) => ({ index, share: read(row) }))
      .filter(point => point.share.total > 0)
      .map(point => `${x(point.index)},${y(percent(point.share))}`)
      .join(' ');
  const monthName = (month: string) =>
    new Date(`${month}-01T00:00:00`).toLocaleDateString(undefined, { month: 'short', year: '2-digit' });
  const mostAged = $derived(Math.max(1, ...(report?.ages ?? []).map(bucket => bucket.items)));
  const ageName = (from: number, to: number) =>
    to ? $LL.techDebtAgeRange({ from, to }) : $LL.techDebtAgeOver({ from });
</script>

<div class="mb-3 flex justify-end">
  <div>
    <SelectInput
      value={String(months)}
      aria-label={$LL.techDebtPeriod()}
      onchange={(event: Event) => {
        months = Number((event.target as HTMLSelectElement).value);
        load();
      }}
      data-testid="tech-debt-period"
    >
      {#each periods as period (period)}
        <option value={String(period)}>{$LL.techDebtLastMonths({ count: period })}</option>
      {/each}
    </SelectInput>
  </div>
</div>

{#if report}
  <dl class="mb-4 flex flex-wrap gap-6">
    <div data-testid="tech-debt-completed">
      <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.techDebtCompletedShare()}</dt>
      <dd class="font-rajdhani text-2xl font-semibold">
        {shown(report.completed)}
        <span class="text-base font-normal text-gray-500 dark:text-gray-400">
          {$LL.techDebtOf({ debt: report.completed.debt, total: report.completed.total })}
        </span>
      </dd>
    </div>
    <div data-testid="tech-debt-backlog">
      <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.techDebtBacklogShare()}</dt>
      <dd class="font-rajdhani text-2xl font-semibold">
        {shown(report.backlog)}
        <span class="text-base font-normal text-gray-500 dark:text-gray-400">
          {$LL.techDebtOf({ debt: report.backlog.debt, total: report.backlog.total })}
        </span>
      </dd>
    </div>
    <div data-testid="tech-debt-oldest">
      <dt class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.techDebtOldest()}</dt>
      <dd class="font-rajdhani text-2xl font-semibold">
        {report.open.length ? $LL.techDebtDays({ count: report.oldestAgeDays }) : '–'}
      </dd>
    </div>
  </dl>

  {#if report.completed.total === 0 && report.backlog.total === 0}
    <p class="py-4 text-gray-600 dark:text-gray-400">{$LL.techDebtNoWork()}</p>
  {:else}
    <h3 class="mb-2 mt-4 text-lg font-semibold">{$LL.techDebtOverTime()}</h3>
    <!-- time runs left to right in either reading direction -->
    <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.techDebtOverTime()} dir="ltr">
      {#each y.ticks(5) as tick (tick)}
        <line x1={margin.left} x2={width - margin.right} y1={y(tick)} y2={y(tick)} class="stroke-gray-200 dark:stroke-gray-700" />
        <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
          {tick}%
        </text>
      {/each}
      {#each rows as row, index (row.month)}
        <text x={x(index)} y={height - 8} text-anchor="middle" class="fill-gray-500 text-xs dark:fill-gray-400">
          {monthName(row.month)}
        </text>
      {/each}
      <polyline points={line(row => row.backlog)} fill="none" stroke-width="2" stroke-dasharray="2 3" class="stroke-amber-500" data-testid="line-backlog" />
      <polyline points={line(row => row.completed)} fill="none" stroke-width="3" class="stroke-indigo-600 dark:stroke-indigo-400" data-testid="line-completed" />
    </svg>
    <ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
      <li class="flex items-center gap-2">
        <span class="inline-block h-1 w-6 bg-indigo-600 dark:bg-indigo-400" aria-hidden="true"></span>{$LL.techDebtCompletedShare()}
      </li>
      <li class="flex items-center gap-2">
        <span class="inline-block w-6 border-t-2 border-dotted border-amber-500" aria-hidden="true"></span>{$LL.techDebtBacklogShare()}
      </li>
    </ul>

    <details class="mt-3">
      <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
      <div class="max-h-80 overflow-auto">
        <table class="mt-2 w-full text-start text-sm" data-testid="tech-debt-months">
          <thead>
            <tr>
              <th class="py-1 pe-4 text-start">{$LL.techDebtMonth()}</th>
              <th class="py-1 pe-4 text-start">{$LL.techDebtCompletedShare()}</th>
              <th class="py-1 text-start">{$LL.techDebtBacklogShare()}</th>
            </tr>
          </thead>
          <tbody>
            {#each rows.toReversed() as row (row.month)}
              <tr class="border-t border-gray-200 dark:border-gray-700">
                <td class="py-1 pe-4">{monthName(row.month)}</td>
                <td class="py-1 pe-4">{shown(row.completed)} ({row.completed.debt}/{row.completed.total})</td>
                <td class="py-1">{shown(row.backlog)} ({row.backlog.debt}/{row.backlog.total})</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </details>

    <h3 class="mb-2 mt-6 text-lg font-semibold">{$PL.techDebtPerSprint()}</h3>
    {#if report.sprints.length}
      <ul class="space-y-2" data-testid="tech-debt-sprints">
        {#each report.sprints as sprint (sprint.id)}
          <li class="grid grid-cols-[8rem_1fr_6rem] items-center gap-3 text-sm">
            <span class="truncate" title={sprint.name}>{sprint.name}</span>
            <span class="h-3 overflow-hidden rounded bg-gray-200 dark:bg-gray-700" aria-hidden="true">
              <span class="block h-full bg-orange-500" style="width: {percent(sprint.completed)}%"></span>
            </span>
            <span class="text-end">{shown(sprint.completed)} ({sprint.completed.debt}/{sprint.completed.total})</span>
          </li>
        {/each}
      </ul>
    {:else}
      <p class="py-2 text-gray-600 dark:text-gray-400">{$PL.techDebtNoSprints()}</p>
    {/if}
  {/if}

  <h3 class="mb-2 mt-6 text-lg font-semibold">{$LL.techDebtAge()}</h3>
  {#if report.open.length}
    <ul class="space-y-2" data-testid="tech-debt-ages">
      {#each report.ages as bucket (bucket.fromDays)}
        <li class="grid grid-cols-[8rem_1fr_3rem] items-center gap-3 text-sm">
          <span>{ageName(bucket.fromDays, bucket.toDays)}</span>
          <span class="h-3 overflow-hidden rounded bg-gray-200 dark:bg-gray-700" aria-hidden="true">
            <span class="block h-full bg-orange-500" style="width: {(bucket.items / mostAged) * 100}%"></span>
          </span>
          <span class="text-end">{bucket.items}</span>
        </li>
      {/each}
    </ul>

    <h3 class="mb-2 mt-6 text-lg font-semibold">{$LL.techDebtOpenItems()}</h3>
    <div class="overflow-x-auto">
      <table class="w-full text-start text-sm" data-testid="tech-debt-open">
        <thead>
          <tr>
            <th class="py-1 pe-4 text-start">{$LL.workItemTableKey()}</th>
            <th class="py-1 pe-4 text-start">{$LL.workItemTitle()}</th>
            <th class="py-1 pe-4 text-start">{$LL.techDebtImpact()}</th>
            <th class="py-1 pe-4 text-start">{$LL.techDebtEffort()}</th>
            <th class="py-1 text-start">{$LL.techDebtAge()}</th>
          </tr>
        </thead>
        <tbody>
          {#each report.open as item (item.id)}
            <tr class="border-t border-gray-200 dark:border-gray-700">
              <td class="py-1 pe-4" dir="ltr">
                <a class="text-blue-600 hover:underline dark:text-sky-400" href="{appRoutes.projects}/{projectId}/items/{item.id}">{item.itemKey}</a>
              </td>
              <td class="py-1 pe-4">{item.title}</td>
              <td class="py-1 pe-4">{debtRatingName($LL, item.impact)}</td>
              <td class="py-1 pe-4">{debtRatingName($LL, item.effort)}</td>
              <td class="py-1">{$LL.techDebtDays({ count: item.ageDays })}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
      <a class="text-blue-600 hover:underline dark:text-sky-400" href="{appRoutes.projects}/{projectId}/items?techDebt=true">{$LL.techDebtViewAll()}</a>
    </p>
  {:else}
    <p class="py-2 text-gray-600 dark:text-gray-400">{$LL.techDebtNoOpen()}</p>
  {/if}
{:else}
  <div class="min-h-40"></div>
{/if}
