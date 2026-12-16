<script lang="ts">
  import { onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import WikiVerifyBadge from './WikiVerifyBadge.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiLabel, WikiVerifyReportRow, WikiVerifySettings } from '../../types/wiki';

  // The pages of a wiki that are unverified, expired or soon to expire, expired first, which can be narrowed by status
  // and label. Admins also choose how verifications behave.
  interface Props {
    /** the API of the wiki, such as /api/projects/{id}/wiki */
    wikiPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    isAdmin: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { wikiPath, basePath, isAdmin, xfetch, notifications }: Props = $props();

  let rows = $state<WikiVerifyReportRow[] | null>(null);
  let labels = $state<WikiLabel[]>([]);
  let status = $state('');
  let label = $state('');
  let limitEdits = $state(false);
  let clearChars = $state('200');
  let requiresApproval = $state(false);
  let saving = $state(false);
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
    xfetch(`${wikiPath}/verification/report?${query}`)
      .then(res => res.json())
      .then(result => {
        if (request === asked) {
          rows = result.data;
        }
      })
      .catch(() => notifications.danger($LL.wikiVerifyReportError()));
  }

  async function saveSettings() {
    saving = true;
    try {
      await xfetch(`${wikiPath}/verification/settings`, {
        method: 'PUT',
        body: { clearChars: limitEdits ? Number.parseInt(clearChars, 10) : null, requiresApproval },
      });
      notifications.success($LL.wikiVerifySettingsSaved());
    } catch {
      notifications.danger($LL.wikiVerifyError());
    } finally {
      saving = false;
    }
  }

  onMount(() => {
    load();
    xfetch(`${wikiPath}/labels`)
      .then(res => res.json())
      .then(result => (labels = result.data))
      // the report is still listed, only not narrowed by label
      .catch(() => {});
    if (isAdmin) {
      xfetch(`${wikiPath}/verification/settings`)
        .then(res => res.json())
        .then(result => {
          const settings: WikiVerifySettings = result.data;
          limitEdits = settings.clearChars !== null;
          clearChars = `${settings.clearChars ?? 200}`;
          requiresApproval = settings.requiresApproval;
        })
        .catch(() => {});
    }
  });

  const labelClass = 'mb-1 block text-sm font-semibold';
  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
  const day = (date: string) => (date ? new Date(`${date}T00:00:00`).toLocaleDateString() : '');
</script>

<section data-testid="wiki-verify-report" aria-label={$LL.wikiVerifyReport()}>
  <h2 class="mb-1 text-2xl font-semibold dark:text-white">{$LL.wikiVerifyReport()}</h2>
  <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.wikiVerifyReportHint()}</p>

  <div class="mb-4 flex flex-wrap items-end gap-3">
    <div class="min-w-48">
      <label class={labelClass} for="wikiVerifyStatus">{$LL.wikiVerifyFilterStatus()}</label>
      <SelectInput id="wikiVerifyStatus" bind:value={status} onchange={load} data-testid="wiki-verify-status">
        <option value="">{$LL.wikiVerifyAnyStatus()}</option>
        <option value="unverified">{$LL.wikiVerifyUnverified()}</option>
        <option value="expiring">{$LL.wikiVerifyExpiring()}</option>
        <option value="expired">{$LL.wikiVerifyExpired()}</option>
      </SelectInput>
    </div>
    <div class="min-w-48">
      <label class={labelClass} for="wikiVerifyLabel">{$LL.wikiVerifyFilterLabel()}</label>
      <SelectInput id="wikiVerifyLabel" bind:value={label} onchange={load} data-testid="wiki-verify-label">
        <option value="">{$LL.wikiVerifyAnyLabel()}</option>
        {#each labels as option (option.id)}
          <option value={option.name}>{option.name}</option>
        {/each}
      </SelectInput>
    </div>
  </div>

  {#if rows === null}
    <p class="text-gray-500 dark:text-gray-400">…</p>
  {:else if rows.length === 0}
    <p class="text-gray-500 dark:text-gray-400" data-testid="wiki-verify-none">{$LL.wikiVerifyReportNone()}</p>
  {:else}
    <div class="overflow-x-auto">
      <table class="w-full text-start">
        <thead>
          <tr class="border-b border-gray-300 text-start dark:border-gray-700">
            <th class="px-2 py-1 text-start">{$LL.wikiVerifyColPage()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiVerifyColStatus()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiVerifyColOwner()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiVerifyColAge()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiVerifyColUntil()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiVerifyColLabels()}</th>
          </tr>
        </thead>
        <tbody>
          {#each rows as row (row.id)}
            <tr class="border-b border-gray-200 dark:border-gray-800" data-testid="wiki-verify-row" data-status={row.status}>
              <td class="px-2 py-1">
                <a class={linkClass} href="{basePath}/{row.id}">
                  {#if row.icon}<span class="me-1" aria-hidden="true">{row.icon}</span>{/if}{row.title}
                </a>
              </td>
              <td class="px-2 py-1"><WikiVerifyBadge status={row.status} /></td>
              <td class="px-2 py-1">{row.ownerName}</td>
              <td class="px-2 py-1">{$LL.wikiVerifyDays({ days: row.ageDays })}</td>
              <td class="px-2 py-1">{day(row.verifiedUntil)}</td>
              <td class="px-2 py-1">{row.labels.join(', ')}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}

  {#if isAdmin}
    <form
      class="mt-6 space-y-3 rounded-lg border border-gray-300 p-3 dark:border-gray-700"
      onsubmit={event => {
        event.preventDefault();
        saveSettings();
      }}
      data-testid="wiki-verify-settings"
    >
      <h3 class="text-lg font-semibold dark:text-white">{$LL.wikiVerifySettings()}</h3>
      <Checkbox id="wikiVerifyLimit" label={$LL.wikiVerifySettingsClear()} bind:checked={limitEdits} />
      {#if limitEdits}
        <div class="flex items-center gap-2">
          <TextInput
            id="wikiVerifyChars"
            type="number"
            min="0"
            max="10000"
            bind:value={clearChars}
            aria-label={$LL.wikiVerifySettingsChars()}
            class="w-32"
            data-testid="wiki-verify-chars"
          />
          <span>{$LL.wikiVerifySettingsChars()}</span>
        </div>
      {/if}
      <Checkbox id="wikiVerifyApproval" label={$LL.wikiVerifySettingsApproval()} bind:checked={requiresApproval} />
      <SolidButton type="submit" disabled={saving} testid="wiki-verify-settings-save">{$LL.save()}</SolidButton>
    </form>
  {/if}
</section>
