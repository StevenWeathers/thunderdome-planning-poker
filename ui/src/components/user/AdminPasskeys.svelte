<script lang="ts">
  import { onMount } from 'svelte';
  import { KeyRound, Trash2 } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { Passkey } from '../../types/passkey';

  interface Props {
    userId: string;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { userId, xfetch, notifications }: Props = $props();

  let passkeys: Passkey[] = $state([]);
  let removing: Passkey | null = $state(null);

  onMount(() => {
    xfetch(`/api/admin/users/${userId}/passkeys`)
      .then(res => res.json())
      .then(result => {
        passkeys = result.data;
      })
      .catch(() => {
        notifications.danger($LL.passkeyAddFailed());
      });
  });

  function removePasskey() {
    const passkey = removing;
    if (!passkey) {
      return;
    }

    xfetch(`/api/admin/users/${userId}/passkeys/${passkey.id}`, { method: 'DELETE' })
      .then(() => {
        passkeys = passkeys.filter(p => p.id !== passkey.id);
        notifications.success($LL.passkeyRemoved());
      })
      .catch(() => {
        notifications.danger($LL.passkeyRemoveFailed());
      })
      .finally(() => {
        removing = null;
      });
  }
</script>

<div class="mb-8" data-testid="admin-passkeys">
  <h2 class="text-2xl font-semibold font-rajdhani uppercase mb-2 dark:text-white">{$LL.passkeysLabel()}</h2>

  {#if passkeys.length === 0}
    <p class="text-gray-500 dark:text-gray-400">{$LL.passkeysEmpty()}</p>
  {:else}
    <ul class="divide-y divide-gray-200 dark:divide-gray-700 border border-gray-200 dark:border-gray-700 rounded-lg">
      {#each passkeys as passkey (passkey.id)}
        <li class="flex items-center justify-between gap-3 p-3" data-testid="admin-passkey">
          <div class="flex items-center gap-3 min-w-0 dark:text-gray-200">
            <KeyRound class="w-5 h-5 shrink-0" aria-hidden="true" />
            <div class="min-w-0">
              <p class="font-semibold truncate">{passkey.name}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {$LL.passkeyCreatedOn({ date: new Date(passkey.createdDate).toLocaleDateString() })} ·
                {passkey.lastUsedDate
                  ? $LL.passkeyLastUsedOn({ date: new Date(passkey.lastUsedDate).toLocaleDateString() })
                  : $LL.passkeyNeverUsed()}
              </p>
            </div>
          </div>
          <button
            type="button"
            class="p-2 text-red-600 dark:text-red-400 hover:text-red-800 dark:hover:text-red-300"
            aria-label="{$LL.remove()} {passkey.name}"
            onclick={() => (removing = passkey)}
          >
            <Trash2 class="w-5 h-5" aria-hidden="true" />
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = null)}
    handleDelete={removePasskey}
    confirmText={$LL.passkeyAdminRemoveText({ name: removing.name })}
    confirmBtnText={$LL.remove()}
  />
{/if}
