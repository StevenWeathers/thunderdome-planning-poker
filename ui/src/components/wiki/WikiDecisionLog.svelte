<script lang="ts">
  import { onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import WikiDecisionBadge from './WikiDecisionBadge.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { WIKI_DECISION_STATUSES } from '../../types/wiki';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiDecisionRow, WikiDecisionStatus, WikiLabel } from '../../types/wiki';

  // The decision records of a wiki by number, which can be narrowed by status and label. A page can show the same table
  // with a {{decisions}} block.
  interface Props {
    /** the API of the wiki, such as /api/projects/{id}/wiki */
    wikiPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    canWrite: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** starts writing a new record */
    onNew: () => void;
  }

  let { wikiPath, basePath, canWrite, xfetch, notifications, onNew }: Props = $props();

  let rows = $state<WikiDecisionRow[] | null>(null);
  let labels = $state<WikiLabel[]>([]);
  let status = $state('');
  let label = $state('');
  // answers come back in any order, and only the last one asked for is shown
  let asked = 0;

  function load() {
    const request = ++asked;
    const query = new URLSearchParams();
    if (status) {
      query.set('status', status);
    }
    if (label) {
      query.set('label', label);
    }
    xfetch(`${wikiPath}/decisions?${query}`)
      .then(res => res.json())
      .then(result => {
        if (request === asked) {
          rows = result.data;
        }
      })
      .catch(() => notifications.danger($LL.wikiDecisionLoadError()));
  }

  onMount(() => {
    load();
    xfetch(`${wikiPath}/labels`)
      .then(res => res.json())
      .then(result => (labels = result.data))
      // the log is still listed, only not narrowed by label
      .catch(() => {});
  });

  const statusName = (value: WikiDecisionStatus) =>
    ({
      proposed: $LL.wikiDecisionStatusProposed(),
      accepted: $LL.wikiDecisionStatusAccepted(),
      rejected: $LL.wikiDecisionStatusRejected(),
      deprecated: $LL.wikiDecisionStatusDeprecated(),
      superseded: $LL.wikiDecisionStatusSuperseded(),
    })[value];
  const labelClass = 'mb-1 block text-sm font-semibold';
  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
  const day = (date: string) => (date ? new Date(`${date}T00:00:00`).toLocaleDateString() : '');
</script>

<section data-testid="wiki-decision-log" aria-label={$LL.wikiDecisionLog()}>
  <div class="mb-1 flex flex-wrap items-center justify-between gap-2">
    <h2 class="text-2xl font-semibold dark:text-white">{$LL.wikiDecisionLog()}</h2>
    {#if canWrite}
      <SolidButton onClick={onNew} testid="wiki-decision-new">{$LL.wikiDecisionNew()}</SolidButton>
    {/if}
  </div>
  <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.wikiDecisionLogHint()}</p>

  <div class="mb-4 flex flex-wrap items-end gap-3">
    <div class="min-w-48">
      <label class={labelClass} for="wikiDecisionFilterStatus">{$LL.wikiDecisionFilterStatus()}</label>
      <SelectInput
        id="wikiDecisionFilterStatus"
        bind:value={status}
        onchange={load}
        data-testid="wiki-decision-filter-status"
      >
        <option value="">{$LL.wikiDecisionAnyStatus()}</option>
        {#each WIKI_DECISION_STATUSES as option (option)}
          <option value={option}>{statusName(option)}</option>
        {/each}
      </SelectInput>
    </div>
    <div class="min-w-48">
      <label class={labelClass} for="wikiDecisionFilterLabel">{$LL.wikiDecisionFilterLabel()}</label>
      <SelectInput
        id="wikiDecisionFilterLabel"
        bind:value={label}
        onchange={load}
        data-testid="wiki-decision-filter-label"
      >
        <option value="">{$LL.wikiDecisionAnyLabel()}</option>
        {#each labels as option (option.id)}
          <option value={option.name}>{option.name}</option>
        {/each}
      </SelectInput>
    </div>
  </div>

  {#if rows === null}
    <p class="text-gray-500 dark:text-gray-400">…</p>
  {:else if rows.length === 0}
    <p class="text-gray-500 dark:text-gray-400" data-testid="wiki-decision-none">{$LL.wikiDecisionNone()}</p>
  {:else}
    <div class="overflow-x-auto">
      <table class="w-full text-start">
        <thead>
          <tr class="border-b border-gray-300 text-start dark:border-gray-700">
            <th class="px-2 py-1 text-start">{$LL.wikiDecisionColNumber()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiDecisionColTitle()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiDecisionColStatus()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiDecisionColDate()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiDecisionColOwner()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiDecisionColLabels()}</th>
          </tr>
        </thead>
        <tbody>
          {#each rows as row (row.pageId)}
            <tr class="border-b border-gray-200 dark:border-gray-800" data-testid="wiki-decision-row" data-status={row.status}>
              <td class="px-2 py-1 whitespace-nowrap">ADR-{row.number}</td>
              <td class="px-2 py-1">
                <a class={linkClass} href="{basePath}/{row.pageId}">
                  {#if row.icon}<span class="me-1" aria-hidden="true">{row.icon}</span>{/if}{row.title}
                </a>
                {#if row.supersededByNumber}
                  <span class="text-sm text-gray-500 dark:text-gray-400">
                    · {$LL.wikiDecisionSupersededBy()} ADR-{row.supersededByNumber}
                  </span>
                {/if}
              </td>
              <td class="px-2 py-1"><WikiDecisionBadge status={row.status} /></td>
              <td class="px-2 py-1">{day(row.date)}</td>
              <td class="px-2 py-1">{row.ownerName}</td>
              <td class="px-2 py-1">{row.labels.join(', ')}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</section>
