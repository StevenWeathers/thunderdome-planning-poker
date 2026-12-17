<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface ConnectedApp {
    id: string;
    clientName: string;
    redirectUri: string;
    createdDate: string;
    lastUsedDate: string;
  }

  interface Props {
    /** where the apps are listed and disconnected, the person's own or an admin's view of a user's */
    endpoint: string;
    description: string;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { endpoint, description, xfetch, notifications }: Props = $props();

  let apps = $state<ConnectedApp[]>([]);
  let loaded = $state(false);
  let disconnecting = $state<ConnectedApp | null>(null);

  onMount(() => {
    xfetch(endpoint)
      .then(res => res.json())
      .then(result => {
        apps = result.data;
        loaded = true;
      })
      .catch(() => notifications.danger($LL.connectedAppsLoadError()));
  });

  function disconnect() {
    const app = disconnecting;
    if (!app) {
      return;
    }
    const forget = () => (apps = apps.filter(a => a.id !== app.id));

    xfetch(`${endpoint}/${app.id}`, { method: 'DELETE' })
      .then(() => {
        forget();
        notifications.success($LL.connectedAppsDisconnected());
      })
      .catch(error => {
        // already gone, such as when the app revoked its own tokens
        if (error?.[1]?.status === 404) {
          forget();
          return;
        }
        notifications.danger($LL.connectedAppsDisconnectError());
      })
      .finally(() => (disconnecting = null));
  }

  const date = (value: string) => new Date(value).toLocaleString();
</script>

<section data-testid="connected-apps">
  <h2 class="mb-2 text-2xl md:text-3xl font-semibold font-rajdhani uppercase dark:text-white">
    {$LL.connectedApps()}
  </h2>
  <p class="mb-4 text-gray-600 dark:text-gray-400">{description}</p>

  {#if loaded && apps.length === 0}
    <p
      class="rounded-lg border border-dashed border-gray-300 dark:border-gray-600 p-6 text-center text-gray-500 dark:text-gray-400"
      data-testid="connected-apps-empty"
    >
      {$LL.connectedAppsEmpty()}
    </p>
  {:else if apps.length > 0}
    <ul class="divide-y divide-gray-200 dark:divide-gray-700 border border-gray-200 dark:border-gray-700 rounded-lg">
      {#each apps as app (app.id)}
        <li class="flex flex-wrap items-center justify-between gap-3 p-4" data-testid="connected-app">
          <div class="min-w-0 flex-1 dark:text-gray-200">
            <p class="font-semibold break-words">{app.clientName}</p>
            <p class="text-sm text-gray-600 dark:text-gray-400">
              {$LL.connectedAppsRedirectsTo()} <span class="break-all" dir="ltr">{app.redirectUri}</span>
            </p>
            <p class="text-xs text-gray-500 dark:text-gray-400">
              {$LL.connectedAppsConnectedOn({ date: date(app.createdDate) })} ·
              {$LL.connectedAppsLastUsedOn({ date: date(app.lastUsedDate) })}
            </p>
          </div>
          <HollowButton color="red" onClick={() => (disconnecting = app)} testid="connected-app-disconnect">
            {$LL.connectedAppsDisconnect()}
          </HollowButton>
        </li>
      {/each}
    </ul>
  {/if}
</section>

{#if disconnecting}
  <DeleteConfirmation
    toggleDelete={() => (disconnecting = null)}
    handleDelete={disconnect}
    permanent={false}
    ariaLabel={$LL.connectedAppsDisconnect()}
    confirmText={$LL.connectedAppsDisconnectText({ name: disconnecting.clientName })}
    confirmBtnText={$LL.connectedAppsDisconnect()}
  />
{/if}
