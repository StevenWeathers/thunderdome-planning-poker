<script lang="ts">
  import { onMount } from 'svelte';

  import ProfileTransfer from './ProfileTransfer.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ExpiringCredential } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  const pageSize = 20;

  let records = $state<ExpiringCredential[]>([]);
  let total = $state(0);
  let status = $state('');
  let loaded = $state(false);
  // only the last request fills the list
  let request = 0;

  function load(offset = 0) {
    const sent = ++request;
    const query = `limit=${pageSize}&offset=${offset}${status && `&status=${status}`}`;

    xfetch(`${apiPrefix}/certification-records/expiring?${query}`)
      .then(res => res.json())
      .then(result => {
        if (sent !== request) return;
        records = offset ? [...records, ...result.data] : result.data;
        total = result.meta.count;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.credentialGetError());
      });
  }

  // a date on its own has no time zone, so it is shown as the day it names
  const day = (value: string) =>
    new Intl.DateTimeFormat($locale, { dateStyle: 'medium', timeZone: 'UTC' }).format(new Date(`${value}T00:00:00Z`));

  onMount(() => {
    load();
  });
</script>

<section class="mt-6 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="credential-records">
  <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
    <h2 class="text-xl font-semibold uppercase font-rajdhani dark:text-white">{$LL.credentialRecords()}</h2>
    <ProfileTransfer
      {xfetch}
      {notifications}
      path="{apiPrefix}/certification-records"
      title={$LL.credentialRecords()}
      help={$LL.credentialImportHelp()}
      testid="credential-transfer"
      handleImported={() => load()}
    />
  </div>
  <p class="mb-3 text-sm text-gray-500 dark:text-gray-400">{$LL.credentialExpiringHelp()}</p>
  <div class="mb-2 max-w-xs">
    <SelectInput
      bind:value={status}
      id="credential-expiring-status"
      aria-label={$LL.credentialExpiringFilter()}
      onchange={() => load()}
    >
      <option value="">{$LL.credentialExpiringAll()}</option>
      <option value="expiring">{$LL.credentialExpiringSoon()}</option>
      <option value="expired">{$LL.credentialExpired()}</option>
    </SelectInput>
  </div>
  <ul class="divide-y divide-gray-100 dark:divide-gray-700">
    {#each records as record (record.id)}
      <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="credential-expiring">
        <div class="min-w-0">
          <a
            class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
            href="{appRoutes.organization}/{apiPrefix.split('/').pop()}/people/{record.userId}"
          >
            {record.userName}
          </a>
          <span class="ms-2 break-words text-gray-900 dark:text-gray-100" dir="auto">{record.name}</span>
          {#if record.issuer}
            <span class="ms-2 text-sm text-gray-500 dark:text-gray-400" dir="auto">{record.issuer}</span>
          {/if}
        </div>
        <div class="flex flex-wrap items-center gap-2 text-sm text-gray-600 dark:text-gray-400">
          {#if record.verified}
            <span class="rounded-full bg-green-100 px-2 text-xs text-green-800 dark:bg-green-900 dark:text-green-100">
              {$LL.credentialVerified()}
            </span>
          {/if}
          {#if record.expired}
            <span class="rounded-full bg-red-100 px-2 text-xs text-red-800 dark:bg-red-900 dark:text-red-100">
              {$LL.credentialExpired()}
            </span>
          {/if}
          <span>{$LL.credentialExpiresOn({ date: day(record.expiryDate) })}</span>
        </div>
      </li>
    {:else}
      {#if loaded}
        <li class="py-2 text-gray-600 dark:text-gray-400">{$LL.credentialExpiringNone()}</li>
      {/if}
    {/each}
  </ul>
  {#if records.length < total}
    <div class="mt-2">
      <HollowButton onClick={() => load(records.length)} testid="credential-expiring-more">
        {$LL.credentialExpiringMore()}
      </HollowButton>
    </div>
  {/if}
</section>
