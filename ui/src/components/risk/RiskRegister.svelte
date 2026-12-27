<script lang="ts">
  import { onMount } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RiskDetail from './RiskDetail.svelte';
  import RiskForm from './RiskForm.svelte';
  import RiskHeatMap, { type HeatMapCell } from './RiskHeatMap.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { bandClasses, bandLabel, needsOwner } from './riskLabels';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Risk, RiskState } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    /** the risk the page was opened on */
    riskId?: string;
  }

  let { xfetch, notifications, apiPrefix, riskId }: Props = $props();

  let risks = $state.raw<Risk[]>([]);
  let canAdd = $state(false);
  let loaded = $state(false);
  let status = $state<RiskState>('open');
  let ownerless = $state(false);
  let cell = $state.raw<HeatMapCell | null>(null);
  let viewing = $state.raw<Risk | null>(null);
  let editing = $state.raw<Risk | null>(null);
  let adding = $state(false);

  // what the map counts, and the list narrows by the cell picked in it
  const filtered = $derived(ownerless ? risks.filter(needsOwner) : risks);
  const shown = $derived(
    cell ? filtered.filter(r => r.likelihood === cell?.likelihood && r.impact === cell?.impact) : filtered,
  );

  // a slow answer to an earlier filter mustn't replace the list of a later one
  let request = 0;

  function load() {
    const current = ++request;

    xfetch(`${apiPrefix}/risks?state=${status}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          risks = result.data.risks;
          canAdd = result.data.canAdd;
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.risksError());
      });
  }

  function open(id: string) {
    xfetch(`${apiPrefix}/risks/${id}`)
      .then(res => res.json())
      .then(result => {
        viewing = result.data;
      })
      .catch(() => {
        notifications.danger($LL.risksError());
      });
  }

  function saved(risk: Risk) {
    adding = false;
    editing = null;
    viewing = risk;
    load();
  }

  onMount(() => {
    load();
    if (riskId) {
      open(riskId);
    }
  });
</script>

<div class="space-y-4">
  <div class="flex flex-wrap items-end justify-between gap-3">
    <div class="flex flex-wrap items-end gap-4">
      <div>
        <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400" for="riskState">
          {$LL.riskStateFilter()}
        </label>
        <SelectInput bind:value={status} id="riskState" name="riskState" onchange={load}>
          <option value="open">{$LL.riskStateOpen()}</option>
          <option value="closed">{$LL.riskStateClosed()}</option>
          <option value="all">{$LL.riskStateAll()}</option>
        </SelectInput>
      </div>
      <label class="flex items-center gap-2 pb-2 text-gray-700 dark:text-gray-300">
        <input type="checkbox" class="h-4 w-4" bind:checked={ownerless} />
        {$LL.riskNeedsOwner()}
      </label>
      {#if cell}
        <button type="button" class="pb-2 text-blue-700 underline dark:text-blue-300" onclick={() => (cell = null)}>
          {$LL.riskHeatMapClear()}
        </button>
      {/if}
    </div>
    {#if canAdd}
      <SolidButton onClick={() => (adding = true)} testid="risk-add">{$LL.riskAdd()}</SolidButton>
    {/if}
  </div>

  {#if loaded}
    <div class="overflow-x-auto">
      <RiskHeatMap risks={filtered} selected={cell} onSelect={selected => (cell = selected)} />
    </div>

    {#if shown.length === 0}
      <p class="text-gray-600 dark:text-gray-400">
        {risks.length === 0 ? $LL.risksNone() : $LL.risksNoMatch()}
      </p>
    {:else}
      <div class="overflow-x-auto rounded-lg bg-white shadow-md dark:bg-gray-800">
        <table class="w-full text-start text-sm text-gray-700 dark:text-gray-200">
          <thead class="bg-gray-50 text-xs uppercase dark:bg-gray-700 dark:text-gray-400">
            <tr>
              <th scope="col" class="p-3 text-start">{$LL.riskScore()}</th>
              <th scope="col" class="p-3 text-start">{$LL.riskTitle()}</th>
              <th scope="col" class="p-3 text-start">{$LL.owner()}</th>
              <th scope="col" class="p-3 text-start">{$LL.riskReviewDate()}</th>
            </tr>
          </thead>
          <tbody>
            {#each shown as risk (risk.id)}
              <tr class="border-b dark:border-gray-600" data-testid="risk-row">
                <td class="p-3">
                  <span class="whitespace-nowrap rounded px-2 py-1 font-semibold {bandClasses[risk.band]}">
                    {risk.score} · {bandLabel($LL, risk.band)}
                  </span>
                </td>
                <td class="p-3">
                  <button
                    type="button"
                    class="break-words text-start font-semibold text-blue-700 hover:underline dark:text-blue-300"
                    onclick={() => (viewing = risk)}
                  >
                    {risk.title}
                  </button>
                  {#if risk.closedAt}
                    <span class="ms-2 text-xs uppercase text-gray-500">{$LL.riskStateClosed()}</span>
                  {/if}
                </td>
                <td class="p-3">
                  {#if !risk.ownerId}
                    <span class="text-gray-500 dark:text-gray-400">{$LL.riskOwnerNone()}</span>
                  {:else}
                    {risk.ownerName}
                    {#if !risk.ownerHasAccess}
                      <span class="block text-xs text-red-700 dark:text-red-400">{$LL.riskOwnerNoAccess()}</span>
                    {/if}
                  {/if}
                </td>
                <td class="p-3">
                  {risk.reviewDate ? new Date(`${risk.reviewDate}T00:00:00`).toLocaleDateString($locale) : ''}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  {/if}
</div>

{#if viewing && !editing}
  <RiskDetail
    risk={viewing}
    {apiPrefix}
    {xfetch}
    {notifications}
    onClose={() => (viewing = null)}
    onEdit={() => (editing = viewing)}
    onChanged={changed => {
      viewing = changed;
      load();
    }}
  />
{/if}

{#if adding || editing}
  <RiskForm
    risk={editing}
    {apiPrefix}
    {xfetch}
    {notifications}
    onClose={() => {
      adding = false;
      editing = null;
    }}
    onSaved={saved}
  />
{/if}
