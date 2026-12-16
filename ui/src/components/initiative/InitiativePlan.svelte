<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import Badge from '../global/Badge.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { initiativeErrorKey, initiativeStatusColor, initiativeStatusKey } from './initiativeLabels';
  import {
    currentQuarter,
    initiativePlanQuery,
    initiativeScopeOf,
    quarterOptions,
    initiativeHref,
  } from './initiativeScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { InitiativePlan } from '../../types/initiative';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the initiatives */
    apiPrefix: string;
    /** may place initiatives in the columns, which the admins of the owner can */
    canManage: boolean;
  }

  let { xfetch, notifications, apiPrefix, canManage }: Props = $props();

  let quarter = $state(currentQuarter());
  let plan = $state<InitiativePlan | null>(null);
  const periods = quarterOptions();

  const number = (value: number) => String(Math.round(value * 100) / 100);

  function load() {
    xfetch(`${apiPrefix}/initiative-plan${initiativePlanQuery(quarter)}`)
      .then(res => res.json())
      .then(result => (plan = result.data))
      .catch(() => notifications.danger($LL.initiativePlanError()));
  }

  async function change(request: Promise<unknown>) {
    try {
      await request;
      load();
    } catch (error) {
      const key = initiativeErrorKey(await apiErrorCode(error));
      notifications.danger(key ? $LL[key]() : $LL.initiativePlanError());
    }
  }

  // an initiative is placed with the owner's own routes, whichever scope it belongs to
  const place = (initiative: { id: string; teamId?: string; departmentId?: string; organizationId?: string }, teamId: string) =>
    change(
      xfetch(`${initiativeScopeOf(initiative).apiPrefix}/initiatives/${initiative.id}/teams/${teamId}`, { method: 'PUT' }),
    );

  const unplace = (initiativeId: string, teamId: string) =>
    change(xfetch(`${apiPrefix}/initiatives/${initiativeId}/teams/${teamId}`, { method: 'DELETE' }));

  onMount(load);
</script>

<div class="text-gray-800 dark:text-gray-200" data-testid="initiative-plan">
  <div class="mb-4">
    <SelectInput bind:value={quarter} onchange={load} aria-label={$LL.initiativePlanPeriod()} data-testid="initiative-plan-period">
      {#each periods as period (period)}
        <option value={period}>{period.replace('-', ' ')}</option>
      {/each}
    </SelectInput>
  </div>

  {#if plan}
    {#if plan.columns.length === 0}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.initiativePlanNoTeams()}</p>
    {:else}
      <div class="flex gap-4 overflow-x-auto pb-4" data-testid="initiative-plan-board">
        {#each plan.columns as column (column.teamId)}
          <section
            class="w-72 shrink-0 rounded-lg bg-gray-100 p-3 dark:bg-gray-900"
            aria-label={column.team}
            data-testid="initiative-plan-column"
          >
            <h3 class="mb-1 break-words font-semibold dark:text-white">{column.team}</h3>
            <p
              class="mb-3 text-sm tabular-nums {column.over ? 'font-semibold text-red-600 dark:text-red-400' : 'text-gray-600 dark:text-gray-400'}"
              data-testid="initiative-plan-capacity"
            >
              {#if column.capacity > 0}
                {$LL.initiativePlanLoad({ planned: number(column.planned), capacity: number(column.capacity) })}
              {:else}
                {$LL.initiativePlanNoCapacity({ planned: number(column.planned) })}
              {/if}
              {#if column.over}
                <span class="block">{$LL.initiativePlanOver()}</span>
              {/if}
            </p>
            {#if column.initiatives.length === 0}
              <p class="text-sm italic text-gray-600 dark:text-gray-400">{$LL.initiativePlanEmpty()}</p>
            {/if}
            <ul class="space-y-2">
              {#each column.initiatives as card (card.id)}
                <li class="rounded bg-white p-2 shadow-sm dark:bg-gray-800" data-testid="initiative-plan-card">
                  <div class="flex items-start justify-between gap-2">
                    <a
                      class="min-w-0 break-words text-blue-600 hover:underline dark:text-sky-400"
                      href={initiativeHref(card)}
                    >
                      {card.title}
                    </a>
                    {#if canManage}
                      <button
                        type="button"
                        class="shrink-0 text-gray-500 hover:text-red-600"
                        aria-label="{$LL.initiativePlanRemove()} {card.title}"
                        onclick={() => unplace(card.id, column.teamId)}
                        data-testid="initiative-plan-remove"
                      >
                        <X class="h-4 w-4" />
                      </button>
                    {/if}
                  </div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-xs text-gray-600 dark:text-gray-400">
                    <Badge
                      label={$LL[initiativeStatusKey(card.status)]()}
                      color={initiativeStatusColor(card.status)}
                      class="!px-2 !py-0.5 text-xs"
                    />
                    <span>{$LL.initiativePlanPoints({ points: number(card.points) })}</span>
                  </div>
                </li>
              {/each}
            </ul>
          </section>
        {/each}
      </div>
    {/if}

    <section class="mt-6" aria-labelledby="initiative-unplaced-heading">
      <h3 id="initiative-unplaced-heading" class="mb-2 text-lg font-semibold dark:text-white">
        {$LL.initiativePlanUnplaced()}
      </h3>
      {#if plan.unplaced.length === 0}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.initiativePlanAllPlaced()}</p>
      {/if}
      <ul class="space-y-2" data-testid="initiative-plan-unplaced">
        {#each plan.unplaced as initiative (initiative.id)}
          <li class="flex flex-wrap items-center justify-between gap-2 rounded bg-white p-3 shadow-sm dark:bg-gray-800">
            <a class="text-blue-600 hover:underline dark:text-sky-400" href={initiativeHref(initiative)}>
              {initiative.title}
            </a>
            {#if canManage && plan.columns.length > 0}
              <SelectInput
                value=""
                aria-label="{$LL.initiativePlanPlace()} {initiative.title}"
                onchange={event => {
                  const teamId = (event.currentTarget as HTMLSelectElement).value;
                  if (teamId) place(initiative, teamId);
                }}
                data-testid="initiative-plan-place"
              >
                <option value="">{$LL.initiativePlanPlace()}</option>
                {#each plan.columns as column (column.teamId)}
                  <option value={column.teamId}>{column.team}</option>
                {/each}
              </SelectInput>
            {/if}
          </li>
        {/each}
      </ul>
    </section>
  {/if}
</div>
