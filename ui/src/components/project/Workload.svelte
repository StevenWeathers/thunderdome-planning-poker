<script lang="ts">
  import { onMount } from 'svelte';
  import { TriangleAlert } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { user } from '../../stores';
  import { validateUserIsAdmin } from '../../validationUtils';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { WorkloadData, WorkloadGranularity, WorkloadRow, WorkloadUnit } from '../../types/workload';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the owner whose projects are shown, such as /api/teams/{teamId} */
    apiPrefix: string;
    /** whether the owner is subscribed, the workload being a subscribed feature */
    subscribed?: boolean;
  }

  let { xfetch, notifications, apiPrefix, subscribed = false }: Props = $props();

  let unit = $state<WorkloadUnit>('hours');
  let granularity = $state<WorkloadGranularity>('week');
  // empty until chosen, when the server starts at this week and runs four weeks
  let from = $state('');
  let to = $state('');
  let workload = $state<WorkloadData | null>(null);

  const locked = $derived(AppConfig.SubscriptionsEnabled && !subscribed && !validateUserIsAdmin($user));

  let request = 0;
  function getWorkload() {
    const current = ++request;
    const query = new URLSearchParams({ unit, granularity });
    if (from) query.set('from', from);
    if (to) query.set('to', to);

    xfetch(`${apiPrefix}/workload?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          workload = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.workloadGetError());
      });
  }

  onMount(() => {
    if (!locked) {
      getWorkload();
    }
  });

  const number = new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 });
  const amount = (value: number) => (value === 0 ? '–' : number.format(value));

  const suffix = $derived(unit === 'hours' ? 'h' : unit === 'points' ? $LL.workloadUnitPoints().toLowerCase() : '');

  function periodLabel(start: string): string {
    const day = new Date(`${start}T00:00:00`);
    if (workload?.granularity === 'month') {
      return day.toLocaleDateString(undefined, { month: 'short', year: 'numeric' });
    }

    return day.toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
  }

  // the items of a cell are those of the project open in its days
  function cellLink(row: WorkloadRow, index: number | null): string {
    const base = `${appRoutes.projects}/${row.projectId}/items`;
    if (index === null) {
      return `${base}?unscheduled=true`;
    }
    const period = workload!.periods[index];

    return `${base}?scheduledFrom=${period.start}&scheduledTo=${period.end}`;
  }
</script>

<div class="w-full" data-testid="workload">
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.workloadDescription()}</p>

  {#if locked}
    <FeatureSubscribeBanner salesPitch={$LL.workloadSubscribe()} />
  {:else}
    <div class="mb-4 flex flex-wrap items-end gap-4">
      <div>
        <label class="block mb-1 font-semibold text-gray-700 dark:text-gray-300" for="workload-unit">
          {$LL.workloadUnit()}
        </label>
        <SelectInput id="workload-unit" bind:value={unit} onchange={getWorkload}>
          <option value="hours">{$LL.workloadUnitHours()}</option>
          <option value="points">{$LL.workloadUnitPoints()}</option>
          <option value="count">{$LL.workloadUnitCount()}</option>
        </SelectInput>
      </div>
      <div>
        <label class="block mb-1 font-semibold text-gray-700 dark:text-gray-300" for="workload-granularity">
          {$LL.workloadGranularity()}
        </label>
        <SelectInput id="workload-granularity" bind:value={granularity} onchange={getWorkload}>
          <option value="day">{$LL.workloadDay()}</option>
          <option value="week">{$LL.workloadWeek()}</option>
          <option value="month">{$LL.workloadMonth()}</option>
        </SelectInput>
      </div>
      <div>
        <label class="block mb-1 font-semibold text-gray-700 dark:text-gray-300" for="workload-from">
          {$LL.workloadFrom()}
        </label>
        <TextInput id="workload-from" type="date" bind:value={from} onchange={getWorkload} />
      </div>
      <div>
        <label class="block mb-1 font-semibold text-gray-700 dark:text-gray-300" for="workload-to">
          {$LL.workloadTo()}
        </label>
        <TextInput id="workload-to" type="date" bind:value={to} min={from || undefined} onchange={getWorkload} />
      </div>
    </div>

    {#if workload && workload.projects.length === 0}
      <p class="text-gray-700 dark:text-gray-300" data-testid="workload-empty">{$LL.workloadEmpty()}</p>
    {:else if workload}
      <div class="overflow-x-auto rounded-lg bg-white dark:bg-gray-800 shadow">
        <table class="w-full text-start text-sm text-gray-700 dark:text-gray-300" data-testid="workload-table">
          <thead class="bg-gray-100 dark:bg-gray-700 text-gray-800 dark:text-gray-200">
            <tr>
              <th scope="col" class="px-3 py-2 text-start">{$LL.project()}</th>
              {#each workload.periods as period (period.start)}
                <th scope="col" class="px-3 py-2 text-end whitespace-nowrap" title="{period.start} – {period.end}">
                  {periodLabel(period.start)}
                </th>
              {/each}
              <th scope="col" class="px-3 py-2 text-end">{$LL.workloadUnscheduled()}</th>
            </tr>
          </thead>
          <tbody>
            {#each workload.projects as row (row.projectId)}
              <tr class="border-t border-gray-200 dark:border-gray-700" data-testid="workload-row">
                <th scope="row" class="px-3 py-2 text-start font-medium">
                  <a
                    class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                    href="{appRoutes.projects}/{row.projectId}"
                  >
                    <span class="font-mono text-xs me-1">{row.projectKey}</span>{row.projectName}
                  </a>
                </th>
                {#each row.cells as cell, i}
                  <td
                    class="px-3 py-2 text-end align-top {cell.over ? 'bg-red-50 dark:bg-red-900/30' : ''}"
                    data-testid="workload-cell"
                    data-over={cell.over}
                  >
                    <a class="hover:underline" href={cellLink(row, i)} data-testid="workload-cell-link">
                      {amount(cell.load)}{cell.load > 0 && suffix ? ` ${suffix}` : ''}
                    </a>
                    {#if cell.over}
                      <span class="inline-flex items-center text-red-600 dark:text-red-400" title={$LL.workloadOverCapacity()}>
                        <TriangleAlert class="w-4 h-4" aria-hidden="true" />
                        <span class="sr-only">{$LL.workloadOverCapacity()}</span>
                      </span>
                    {/if}
                    {#if cell.unestimated > 0}
                      <div class="text-xs text-gray-500 dark:text-gray-400" data-testid="workload-unestimated">
                        {$LL.workloadUnestimated({ count: cell.unestimated })}
                      </div>
                    {/if}
                    {#if row.capacity}
                      <div class="text-xs text-gray-500 dark:text-gray-400" data-testid="workload-capacity">
                        {$LL.workloadCapacity({ amount: number.format(row.capacity[i]) })}
                      </div>
                    {/if}
                  </td>
                {/each}
                <td class="px-3 py-2 text-end align-top">
                  <a class="hover:underline" href={cellLink(row, null)} data-testid="workload-unscheduled-link">
                    {amount(row.unscheduled.load)}
                  </a>
                  {#if row.unscheduled.unestimated > 0}
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      {$LL.workloadUnestimated({ count: row.unscheduled.unestimated })}
                    </div>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
          <tfoot class="border-t-2 border-gray-300 dark:border-gray-600 font-semibold" data-testid="workload-total">
            <tr>
              <th scope="row" class="px-3 py-2 text-start">{$LL.workloadTotal()}</th>
              {#each workload.total.cells as cell, i}
                <td class="px-3 py-2 text-end align-top {cell.over ? 'bg-red-50 dark:bg-red-900/30' : ''}">
                  {amount(cell.load)}
                  {#if cell.unestimated > 0}
                    <div class="text-xs font-normal text-gray-500 dark:text-gray-400">
                      {$LL.workloadUnestimated({ count: cell.unestimated })}
                    </div>
                  {/if}
                  {#if workload.total.capacity}
                    <div class="text-xs font-normal text-gray-500 dark:text-gray-400">
                      {$LL.workloadCapacity({ amount: number.format(workload.total.capacity[i]) })}
                    </div>
                  {/if}
                </td>
              {/each}
              <td class="px-3 py-2 text-end align-top">
                {amount(workload.total.unscheduled.load)}
                {#if workload.total.unscheduled.unestimated > 0}
                  <div class="text-xs font-normal text-gray-500 dark:text-gray-400">
                    {$LL.workloadUnestimated({ count: workload.total.unscheduled.unestimated })}
                  </div>
                {/if}
              </td>
            </tr>
          </tfoot>
        </table>
      </div>
      {#if unit === 'hours'}
        <p class="mt-3 text-sm text-gray-600 dark:text-gray-400">{$LL.workloadHoursNote()}</p>
      {/if}
    {/if}
  {/if}
</div>
