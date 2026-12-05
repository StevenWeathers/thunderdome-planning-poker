<script lang="ts">
  import { onMount } from 'svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import BooleanDisplay from '../global/BooleanDisplay.svelte';
  import CreateApiKey from './CreateApiKey.svelte';
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface ApiKey {
    id: string;
    name: string;
    prefix: string;
    active: boolean;
    updatedDate: string;
  }

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let apiKeys = $state<ApiKey[]>([]);
  let showApiKeyCreate = $state(false);

  function getApiKeys() {
    xfetch(`/api/users/${$user.id}/apikeys`)
      .then(res => res.json())
      .then(function (result) {
        apiKeys = result.data;
      })
      .catch(function () {
        notifications.danger($LL.apiKeysErrorRetrieving());
      });
  }

  function deleteApiKey(apk: string) {
    return function () {
      xfetch(`/api/users/${$user.id}/apikeys/${apk}`, {
        method: 'DELETE',
      })
        .then(res => res.json())
        .then(function (result) {
          notifications.success($LL.apiKeyDeleteSuccess());
          apiKeys = result.data;
        })
        .catch(function () {
          notifications.danger($LL.apiKeyDeleteFailed());
        });
    };
  }

  function toggleApiKeyActiveStatus(apk: string, active: boolean) {
    return function () {
      xfetch(`/api/users/${$user.id}/apikeys/${apk}`, {
        body: { active: !active },
        method: 'PUT',
      })
        .then(res => res.json())
        .then(function (result) {
          notifications.success($LL.apiKeyUpdateSuccess());
          apiKeys = result.data;
        })
        .catch(function () {
          notifications.danger($LL.apiKeyUpdateFailed());
        });
    };
  }

  function toggleCreateApiKey() {
    showApiKeyCreate = !showApiKeyCreate;
  }

  onMount(() => {
    // guests can't hold keys, the create form tells them why
    if ($user.rank !== 'GUEST') {
      getApiKeys();
    }
  });
</script>

<section data-testid="apikeys">
  <div class="flex w-full flex-wrap items-start gap-2 mb-2">
    <h2 class="flex-1 text-2xl md:text-3xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.apiKeys()}
    </h2>
    <div class="flex flex-wrap gap-2">
      <HollowButton href="{AppConfig.PathPrefix}/swagger/index.html" options={{ target: '_blank' }} color="blue">
        {$LL.apiDocumentation()}
      </HollowButton>
      <HollowButton onClick={toggleCreateApiKey} testid="apikey-create">
        {$LL.apiKeyCreateButton()}
      </HollowButton>
    </div>
  </div>
  <p class="mb-4 text-gray-600 dark:text-gray-400">{$LL.apiKeysDescription()}</p>

  {#if apiKeys.length === 0}
    <p
      class="rounded-lg border border-dashed border-gray-300 dark:border-gray-600 p-6 text-center text-gray-500 dark:text-gray-400"
      data-testid="apikeys-empty"
    >
      {$LL.apiKeysEmpty()}
    </p>
  {:else}
    <div class="overflow-x-auto shadow border-b border-gray-200 dark:border-gray-700 sm:rounded-lg">
      <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
        <thead class="bg-gray-50 dark:bg-gray-800">
          <tr>
            <th
              scope="col"
              class="px-6 py-3 text-start text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider"
            >
              {$LL.name()}
            </th>
            <th
              scope="col"
              class="px-6 py-3 text-start text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider"
            >
              {$LL.apiKeyPrefix()}
            </th>
            <th
              scope="col"
              class="px-6 py-3 text-start text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider"
            >
              {$LL.active()}
            </th>
            <th
              scope="col"
              class="px-6 py-3 text-start text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider"
            >
              {$LL.lastUpdated()}
            </th>
            <th scope="col" class="relative px-6 py-3">
              <span class="sr-only">{$LL.actions()}</span>
            </th>
          </tr>
        </thead>
        <tbody class="bg-white dark:bg-gray-700 divide-y divide-gray-200 dark:divide-gray-800 dark:text-white">
          {#each apiKeys as apk, i (apk.id)}
            <tr
              class:bg-slate-100={i % 2 !== 0}
              class:dark:bg-gray-800={i % 2 !== 0}
              data-testid="apikey"
              data-apikeyid={apk.id}
            >
              <td class="px-6 py-4 whitespace-nowrap" data-testid="apikey-name">{apk.name}</td>
              <td class="px-6 py-4 whitespace-nowrap" data-testid="apikey-prefix">
                {apk.prefix}
              </td>
              <td class="px-6 py-4 whitespace-nowrap" data-testid="apikey-active" data-active={apk.active}>
                <BooleanDisplay boolValue={apk.active} />
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                {new Date(apk.updatedDate).toLocaleString()}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-end text-sm font-medium">
                <HollowButton onClick={toggleApiKeyActiveStatus(apk.id, apk.active)} testid="apikey-activetoggle">
                  {#if !apk.active}
                    {$LL.activate()}
                  {:else}
                    {$LL.deactivate()}
                  {/if}
                </HollowButton>
                <HollowButton color="red" onClick={deleteApiKey(apk.id)} testid="apikey-delete">
                  {$LL.delete()}
                </HollowButton>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</section>

{#if showApiKeyCreate}
  <CreateApiKey {toggleCreateApiKey} handleApiKeyCreate={getApiKeys} {notifications} {xfetch} />
{/if}
