<script lang="ts">
  import { onMount } from 'svelte';
  import { Download, Tags, Upload } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import RowCol from '../table/RowCol.svelte';
  import Table from '../table/Table.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RiskDetail from './RiskDetail.svelte';
  import RiskForm from './RiskForm.svelte';
  import RiskImport from './RiskImport.svelte';
  import RiskLabelChip from './RiskLabelChip.svelte';
  import RiskLabels from './RiskLabels.svelte';
  import RiskHeatMap, { type HeatMapCell } from './RiskHeatMap.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { bandClasses, bandLabel, needsOwner, riskPath } from './riskLabels';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Risk, RiskLabel, RiskList, RiskState } from '../../types/risk';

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
  let ownedHere = $state(false);
  let cell = $state.raw<HeatMapCell | null>(null);
  let viewing = $state.raw<Risk | null>(null);
  let editing = $state.raw<Risk | null>(null);
  let adding = $state(false);
  let canManageLabels = $state(false);
  let managingLabels = $state(false);
  let importing = $state(false);
  let exporting = $state(false);
  let labelId = $state('');

  // what the map counts, and the list narrows by the cell picked in it
  const rolledUp = $derived(risks.some(r => r.rolledUp));
  // those on the risks listed, what rolled up among them
  const labels = $derived(
    [...new Map(risks.flatMap(r => r.labels ?? []).map((l): [string, RiskLabel] => [l.id, l])).values()].sort((a, b) =>
      a.name.localeCompare(b.name),
    ),
  );
  // one no longer on any risk stops narrowing the list
  const filterLabel = $derived(labels.some(l => l.id === labelId) ? labelId : '');
  const filtered = $derived(
    risks.filter(
      r =>
        (!ownerless || needsOwner(r)) &&
        (!ownedHere || !r.rolledUp) &&
        (!filterLabel || r.labels?.some(l => l.id === filterLabel)),
    ),
  );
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
          const list: RiskList = result.data;
          risks = list.risks;
          canAdd = list.canAdd;
          canManageLabels = list.canManageLabels;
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

  // fetched rather than linked to, so that a refusal is told instead of being saved as the file
  async function exportRisks() {
    exporting = true;
    try {
      const response = await xfetch(`${apiPrefix}/risks/export`);
      const link = document.createElement('a');
      link.href = URL.createObjectURL(await response.blob());
      link.download = 'risks.csv';
      link.click();
      URL.revokeObjectURL(link.href);
    } catch {
      notifications.danger($LL.risksError());
    } finally {
      exporting = false;
    }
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
      {#if labels.length > 0}
        <div>
          <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400" for="riskLabelFilter">
            {$LL.riskLabelFilter()}
          </label>
          <SelectInput bind:value={labelId} id="riskLabelFilter" name="riskLabelFilter">
            <option value="">{$LL.riskLabelAll()}</option>
            {#each labels as label (label.id)}
              <option value={label.id}>{label.name}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      <div class="pb-2">
        <Checkbox bind:checked={ownerless} id="riskNeedsOwner" name="riskNeedsOwner" label={$LL.riskNeedsOwner()} />
      </div>
      {#if rolledUp}
        <div class="pb-2">
          <Checkbox bind:checked={ownedHere} id="riskOwnedHere" name="riskOwnedHere" label={$LL.riskOwnedHere()} />
        </div>
      {/if}
      {#if cell}
        <button type="button" class="pb-2 text-blue-700 underline dark:text-blue-300" onclick={() => (cell = null)}>
          {$LL.riskHeatMapClear()}
        </button>
      {/if}
    </div>
    <div class="flex flex-wrap items-center gap-2">
      {#if canManageLabels}
        <HollowButton color="blue" onClick={() => (managingLabels = true)} testid="risk-labels">
          <Tags class="me-1 inline-block h-4 w-4" aria-hidden="true" />{$LL.riskLabelsManage()}
        </HollowButton>
      {/if}
      {#if canAdd}
        <HollowButton color="blue" onClick={() => (importing = true)} testid="risk-import">
          <Upload class="me-1 inline-block h-4 w-4" aria-hidden="true" />{$LL.riskImport()}
        </HollowButton>
      {/if}
      <HollowButton color="blue" onClick={exportRisks} disabled={exporting} testid="risk-export">
        <Download class="me-1 inline-block h-4 w-4" aria-hidden="true" />{$LL.riskExport()}
      </HollowButton>
      {#if canAdd}
        <SolidButton onClick={() => (adding = true)} testid="risk-add">{$LL.riskAdd()}</SolidButton>
      {/if}
    </div>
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
      <TableContainer>
        <Table>
          {#snippet header()}
            <tr>
              <HeadCol>{$LL.riskScore()}</HeadCol>
              <HeadCol>{$LL.riskTitle()}</HeadCol>
              {#if rolledUp}
                <HeadCol>{$LL.riskFrom()}</HeadCol>
              {/if}
              <HeadCol>{$LL.owner()}</HeadCol>
              <HeadCol>{$LL.riskReviewDate()}</HeadCol>
            </tr>
          {/snippet}
          {#snippet body({ class: className })}
            <tbody class={className}>
              {#each shown as risk (risk.id)}
                <TableRow testid="risk-row">
                  <RowCol>
                    <span class="rounded px-2 py-1 font-semibold {bandClasses[risk.band]}">
                      {risk.score} · {bandLabel($LL, risk.band)}
                    </span>
                  </RowCol>
                  <RowCol class="!whitespace-normal">
                    <button
                      type="button"
                      class="break-words text-start font-semibold text-blue-700 hover:underline dark:text-blue-300"
                      onclick={() => (viewing = risk)}
                    >
                      {risk.title}
                    </button>
                    {#if risk.closedAt}
                      <span class="ms-2 text-xs uppercase text-gray-500 dark:text-gray-400">{$LL.riskStateClosed()}</span>
                    {/if}
                    {#if risk.labels?.length}
                      <span class="mt-1 flex flex-wrap gap-1">
                        {#each risk.labels as label (label.id)}
                          <RiskLabelChip {label} />
                        {/each}
                      </span>
                    {/if}
                  </RowCol>
                  {#if rolledUp}
                    <RowCol>
                      {#if risk.rolledUp}
                        <a class="text-blue-700 hover:underline dark:text-blue-300" href={riskPath(risk)}>
                          {risk.source.name}
                        </a>
                      {/if}
                    </RowCol>
                  {/if}
                  <RowCol>
                    {#if !risk.ownerId}
                      <span class="text-gray-500 dark:text-gray-400">{$LL.riskOwnerNone()}</span>
                    {:else}
                      {risk.ownerName}
                      {#if !risk.ownerHasAccess}
                        <span class="block text-xs text-red-700 dark:text-red-400">{$LL.riskOwnerNoAccess()}</span>
                      {/if}
                    {/if}
                  </RowCol>
                  <RowCol>
                    {risk.reviewDate ? new Date(`${risk.reviewDate}T00:00:00`).toLocaleDateString($locale) : ''}
                  </RowCol>
                </TableRow>
              {/each}
            </tbody>
          {/snippet}
        </Table>
      </TableContainer>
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

{#if managingLabels}
  <RiskLabels
    {xfetch}
    {notifications}
    {apiPrefix}
    onClose={() => (managingLabels = false)}
    onChanged={load}
  />
{/if}

{#if importing}
  <RiskImport {xfetch} {notifications} {apiPrefix} onClose={() => (importing = false)} onImported={load} />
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
