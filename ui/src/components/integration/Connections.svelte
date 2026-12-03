<script lang="ts">
  import { onMount } from 'svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import ConnectionForm from './ConnectionForm.svelte';
  import { connectionErrorMessage } from './connectionErrors';
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Connection, IntegrationProvider } from '../../types/integration';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  const expiryWarningDays = 14;

  let providers = $state<IntegrationProvider[]>([]);
  let connections = $state<Connection[]>([]);
  // null while closed, and without a connection when adding one
  let form = $state<{ connection?: Connection } | null>(null);
  let deleting = $state<Connection | null>(null);
  let testing = $state('');

  const isGuest = $derived($user.rank === 'GUEST');
  // listing and deleting stay open after a subscription ends, so that tokens can be removed
  const canUse = $derived(!isGuest && (!AppConfig.SubscriptionsEnabled || Boolean($user.subscribed)));

  const path = () => `/api/users/${$user.id}/connections`;

  function loadConnections() {
    xfetch(path())
      .then(res => res.json())
      .then(result => {
        connections = result.data;
      })
      .catch(() => notifications.danger($LL.connectionErrorLoading()));
  }

  function loadProviders() {
    xfetch('/api/integration-providers')
      .then(res => res.json())
      .then(result => {
        providers = result.data;
      })
      .catch(() => notifications.danger($LL.connectionErrorLoading()));
  }

  function testConnection(connection: Connection) {
    testing = connection.id;
    xfetch(`${path()}/${connection.id}/test`, { method: 'POST' })
      .then(res => res.json())
      .then(result => notifications.success($LL.connectionTestSuccess({ name: result.data.name })))
      .catch(async error => notifications.danger(await connectionErrorMessage(error, $LL)))
      .finally(() => {
        testing = '';
        // the test records the connection's status
        loadConnections();
      });
  }

  function deleteConnection() {
    const connection = deleting;
    deleting = null;
    if (!connection) {
      return;
    }
    xfetch(`${path()}/${connection.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.connectionDeleted());
        loadConnections();
      })
      .catch(() => notifications.danger($LL.connectionErrorDelete()));
  }

  function setAllowWrite(connection: Connection, allowWrite: boolean) {
    xfetch(`${path()}/${connection.id}/access`, { method: 'PUT', body: { allowWrite } })
      .catch(async error => notifications.danger(await connectionErrorMessage(error, $LL)))
      .finally(loadConnections);
  }

  const providerName = (id: string) => providers.find(p => p.id === id)?.name ?? id;
  const readOnly = (id: string) => providers.find(p => p.id === id)?.readOnly === true;

  function status(connection: Connection): { text: string; warning: boolean } {
    if (connection.status === 'reconnect') {
      return { text: $LL.connectionStatusReconnect(), warning: true };
    }
    if (connection.expiresAt) {
      const days = (new Date(connection.expiresAt).getTime() - Date.now()) / 86_400_000;
      if (days <= 0) {
        return { text: $LL.connectionStatusExpired(), warning: true };
      }
      if (days <= expiryWarningDays) {
        return { text: $LL.connectionStatusExpiring(), warning: true };
      }
    }

    return { text: $LL.connectionStatusOK(), warning: false };
  }

  onMount(() => {
    if (!isGuest) {
      loadProviders();
      loadConnections();
    }
  });
</script>

<div class="ms-8">
  <div class="flex w-full flex-wrap gap-2">
    <div class="flex-1">
      <h2 class="text-2xl md:text-3xl font-semibold font-rajdhani uppercase mb-2 dark:text-white">
        {$LL.connectionsTitle()}
      </h2>
    </div>
    {#if canUse}
      <div>
        <HollowButton onClick={() => (form = {})} testid="connection-add">{$LL.connectionsAdd()}</HollowButton>
      </div>
    {/if}
  </div>

  {#if isGuest}
    <p class="bg-sky-300 p-4 rounded text-gray-700 font-bold">{$LL.connectionsLoginRequired()}</p>
  {:else}
    <p class="mb-4 text-gray-600 dark:text-gray-400">{$LL.connectionsDescription()}</p>
    {#if !canUse}
      <FeatureSubscribeBanner salesPitch={$LL.connectionsSubscribePitch()} />
    {/if}

    {#if connections.length === 0}
      <p class="text-gray-600 dark:text-gray-400">{$LL.connectionsEmpty()}</p>
    {:else}
      <div class="overflow-x-auto shadow border-b border-gray-200 dark:border-gray-700 sm:rounded-lg">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-800">
            <tr class="text-start text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              <th scope="col" class="px-4 py-3 text-start">{$LL.connectionName()}</th>
              <th scope="col" class="px-4 py-3 text-start">{$LL.connectionTool()}</th>
              <th scope="col" class="px-4 py-3 text-start">{$LL.connectionStatus()}</th>
              <th scope="col" class="px-4 py-3"><span class="sr-only">{$LL.actions()}</span></th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-700 divide-y divide-gray-200 dark:divide-gray-800 dark:text-white">
            {#each connections as connection (connection.id)}
              {@const state = status(connection)}
              <tr data-testid="connection">
                <td class="px-4 py-4 break-words max-w-xs">
                  <div class="font-bold" data-testid="connection-name">{connection.name}</div>
                  <div class="text-sm text-gray-500 dark:text-gray-400">{connection.baseUrl}</div>
                  {#if connection.account}
                    <div class="text-sm text-gray-500 dark:text-gray-400">{connection.account}</div>
                  {/if}
                </td>
                <td class="px-4 py-4">{providerName(connection.provider)}</td>
                <td class="px-4 py-4" data-testid="connection-status">
                  <span class:text-red-700={state.warning} class:dark:text-red-300={state.warning}>{state.text}</span>
                  <div class="text-sm text-gray-500 dark:text-gray-400" data-testid="connection-access">
                    {connection.access === 'write' ? $LL.connectionAccessWrite() : $LL.connectionAccessRead()}
                  </div>
                </td>
                <td class="px-4 py-4 text-sm font-medium">
                  <div class="flex flex-wrap justify-end gap-2">
                    {#if canUse}
                      <HollowButton
                        color="teal"
                        onClick={() => testConnection(connection)}
                        disabled={testing === connection.id}
                        testid="connection-test"
                      >
                        {$LL.connectionTest()}
                      </HollowButton>
                      <HollowButton onClick={() => (form = { connection })} testid="connection-replace">
                        {$LL.connectionReplaceToken()}
                      </HollowButton>
                    {/if}
                    <!-- taking the permission away is possible without a subscription -->
                    {#if !readOnly(connection.provider) && (canUse || connection.access === 'write')}
                      <HollowButton
                        color="blue"
                        onClick={() => setAllowWrite(connection, connection.access !== 'write')}
                        testid="connection-write"
                      >
                        {connection.access === 'write' ? $LL.connectionMakeReadOnly() : $LL.connectionAllowUpdates()}
                      </HollowButton>
                    {/if}
                    <HollowButton color="red" onClick={() => (deleting = connection)} testid="connection-delete">
                      {$LL.delete()}
                    </HollowButton>
                  </div>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  {/if}
</div>

{#if form}
  <ConnectionForm
    {providers}
    connection={form.connection}
    handleSaved={loadConnections}
    toggleClose={() => (form = null)}
    {xfetch}
    {notifications}
  />
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = null)}
    handleDelete={deleteConnection}
    confirmText={$LL.connectionDeleteConfirm()}
    confirmBtnText={$LL.deleteConfirmButton()}
  />
{/if}
