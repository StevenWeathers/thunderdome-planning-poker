<script lang="ts">
  import { onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import WikiVerifyBadge from './WikiVerifyBadge.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { incidentSeverityClasses, incidentSeverityName } from '../workitem/incident';
  import { PathPrefix } from '../../config';
  import { WIKI_RUNBOOK_SEVERITIES } from '../../types/wiki';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiLabel, WikiRunbookRow, WikiRunbookService } from '../../types/wiki';

  // The runbooks of a wiki, which can be narrowed by service, label and severity. Asking for those not tested in a
  // number of days is the report of untested runbooks. A page can have the same trust placed in it by its verification.
  interface Props {
    /** the API of the wiki, such as /api/projects/{id}/wiki */
    wikiPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    canWrite: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** starts writing a new runbook */
    onNew: () => void;
  }

  let { wikiPath, basePath, canWrite, xfetch, notifications, onNew }: Props = $props();

  /** how long a runbook can go untested before the report lists it */
  const UNTESTED_DAYS = 90;

  let rows = $state<WikiRunbookRow[] | null>(null);
  let labels = $state<WikiLabel[]>([]);
  let services = $state<WikiRunbookService[]>([]);
  let service = $state('');
  let label = $state('');
  let severity = $state('');
  let untested = $state(false);
  // answers come back in any order, and only the last one asked for is shown
  let asked = 0;

  function load() {
    const request = ++asked;
    const query = new URLSearchParams();
    if (service) {
      query.set('service', service);
    }
    if (label) {
      query.set('label', label);
    }
    if (severity) {
      query.set('severity', severity);
    }
    if (untested) {
      query.set('untestedDays', String(UNTESTED_DAYS));
    }
    xfetch(`${wikiPath}/runbooks?${query}`)
      .then(res => res.json())
      .then(result => {
        if (request === asked) {
          rows = result.data;
        }
      })
      .catch(() => notifications.danger($LL.wikiRunbookLoadError()));
  }

  onMount(() => {
    load();
    // the list is still shown, only not narrowed by what could not be read
    xfetch(`${wikiPath}/labels`)
      .then(res => res.json())
      .then(result => (labels = result.data))
      .catch(() => {});
    xfetch(`${wikiPath}/runbooks/services`)
      .then(res => res.json())
      .then(result => (services = result.data ?? []))
      .catch(() => {});
  });

  const labelClass = 'mb-1 block text-sm font-semibold';
  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
  const day = (date: string) => (date ? new Date(`${date}T00:00:00`).toLocaleDateString() : '');
  const stale = (row: WikiRunbookRow) => row.testedDays < 0 || row.testedDays > UNTESTED_DAYS;
</script>

<section data-testid="wiki-runbook-list" aria-label={$LL.wikiRunbooks()}>
  <div class="mb-1 flex flex-wrap items-center justify-between gap-2">
    <h2 class="text-2xl font-semibold dark:text-white">{$LL.wikiRunbooks()}</h2>
    {#if canWrite}
      <SolidButton onClick={onNew} testid="wiki-runbook-new">{$LL.wikiRunbookNew()}</SolidButton>
    {/if}
  </div>
  <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.wikiRunbookListHint()}</p>

  <div class="mb-4 flex flex-wrap items-end gap-3">
    <div class="min-w-48">
      <label class={labelClass} for="wikiRunbookFilterService">{$LL.wikiRunbookServices()}</label>
      <SelectInput
        id="wikiRunbookFilterService"
        bind:value={service}
        onchange={load}
        data-testid="wiki-runbook-filter-service"
      >
        <option value="">{$LL.wikiRunbookAnyService()}</option>
        <option value="none">{$LL.wikiRunbookNoService()}</option>
        {#each services as option (option.id)}
          <option value={option.id}>{option.name}</option>
        {/each}
      </SelectInput>
    </div>
    <div class="min-w-48">
      <label class={labelClass} for="wikiRunbookFilterLabel">{$LL.wikiRunbookFilterLabel()}</label>
      <SelectInput
        id="wikiRunbookFilterLabel"
        bind:value={label}
        onchange={load}
        data-testid="wiki-runbook-filter-label"
      >
        <option value="">{$LL.wikiRunbookAnyLabel()}</option>
        {#each labels as option (option.id)}
          <option value={option.name}>{option.name}</option>
        {/each}
      </SelectInput>
    </div>
    <div class="min-w-48">
      <label class={labelClass} for="wikiRunbookFilterSeverity">{$LL.wikiRunbookSeverity()}</label>
      <SelectInput
        id="wikiRunbookFilterSeverity"
        bind:value={severity}
        onchange={load}
        data-testid="wiki-runbook-filter-severity"
      >
        <option value="">{$LL.wikiRunbookAnySeverity()}</option>
        {#each WIKI_RUNBOOK_SEVERITIES as option (option)}
          <option value={option}>{incidentSeverityName(option, $LL)}</option>
        {/each}
      </SelectInput>
    </div>
    <label class="flex items-center gap-2 pb-2 dark:text-gray-200">
      <input
        type="checkbox"
        class="h-4 w-4 rounded"
        bind:checked={untested}
        onchange={load}
        data-testid="wiki-runbook-filter-untested"
      />
      {$LL.wikiRunbookUntestedOnly({ days: UNTESTED_DAYS })}
    </label>
  </div>

  {#if rows === null}
    <p class="text-gray-500 dark:text-gray-400">…</p>
  {:else if rows.length === 0}
    <p class="text-gray-500 dark:text-gray-400" data-testid="wiki-runbook-none">{$LL.wikiRunbookNone()}</p>
  {:else}
    <div class="overflow-x-auto">
      <table class="w-full text-start">
        <thead>
          <tr class="border-b border-gray-300 text-start dark:border-gray-700">
            <th class="px-2 py-1 text-start">{$LL.wikiRunbookColTitle()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiRunbookSeverity()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiRunbookLastTested()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiRunbookColVerified()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiRunbookServices()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiRunbookColOwner()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiRunbookColLabels()}</th>
          </tr>
        </thead>
        <tbody>
          {#each rows as row (row.pageId)}
            <tr class="border-b border-gray-200 dark:border-gray-800" data-testid="wiki-runbook-row">
              <td class="px-2 py-1">
                <a class={linkClass} href="{basePath}/{row.pageId}">
                  {#if row.icon}<span class="me-1" aria-hidden="true">{row.icon}</span>{/if}{row.title}
                </a>
              </td>
              <td class="px-2 py-1">
                {#if row.severity}
                  <span
                    class="rounded-full px-2 py-0.5 text-sm font-semibold whitespace-nowrap {incidentSeverityClasses[row.severity]}"
                  >
                    {incidentSeverityName(row.severity, $LL)}
                  </span>
                {/if}
              </td>
              <td
                class="px-2 py-1 whitespace-nowrap {stale(row) ? 'font-medium text-amber-700 dark:text-amber-400' : ''}"
                data-testid="wiki-runbook-row-tested"
                data-stale={stale(row)}
              >
                {row.lastTestedOn ? day(row.lastTestedOn) : $LL.wikiRunbookNeverTested()}
              </td>
              <td class="px-2 py-1"><WikiVerifyBadge status={row.verification} /></td>
              <td class="px-2 py-1">
                {#each row.services as entry, index (entry.id)}
                  <a class={linkClass} href="{PathPrefix}{entry.path}">{entry.name}</a>{index < row.services.length - 1
                    ? ', '
                    : ''}
                {/each}
              </td>
              <td class="px-2 py-1">{row.ownerName}</td>
              <td class="px-2 py-1">{row.labels.join(', ')}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</section>
