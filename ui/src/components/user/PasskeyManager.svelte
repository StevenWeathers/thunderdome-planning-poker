<script lang="ts">
  import { onMount } from 'svelte';
  import { Fingerprint, KeyRound, Trash2 } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { createPasskey, passkeyPromptDismissed } from '../auth/passkey';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { Passkey } from '../../types/passkey';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** whether the user has 2FA, which adds their authenticator code to what they confirm */
    mfaEnabled?: boolean;
  }

  let { xfetch, notifications, mfaEnabled = false }: Props = $props();

  let passkeys: Passkey[] = $state([]);
  let name = $state('');
  let password = $state('');
  let passcode = $state('');
  let adding = $state(false);
  let removing: Passkey | null = $state(null);

  onMount(() => {
    xfetch('/api/auth/passkeys')
      .then(res => res.json())
      .then(result => {
        passkeys = result.data;
      })
      .catch(() => {
        notifications.danger($LL.passkeyAddFailed());
      });
  });

  function formatDate(date: string) {
    return new Date(date).toLocaleDateString();
  }

  async function addPasskey(e: Event) {
    e.preventDefault();
    if (adding || name.trim() === '' || (mfaEnabled && passcode === '')) {
      return;
    }
    adding = true;

    try {
      const begin = await xfetch('/api/auth/passkeys/register/begin', { body: { password, passcode } }).then(res => res.json());
      const credential = await createPasskey(begin.data.options);
      const finish = await xfetch('/api/auth/passkeys/register/finish', {
        body: { challengeId: begin.data.challengeId, name: name.trim(), credential },
      }).then(res => res.json());

      passkeys = [...passkeys, finish.data];
      name = '';
      password = '';
      passcode = '';
      notifications.success($LL.passkeyAdded());
    } catch (error: any) {
      if (passkeyPromptDismissed(error)) {
        // the person changed their mind
      } else if (error instanceof DOMException && error.name === 'InvalidStateError') {
        notifications.danger($LL.passkeyAlreadyRegistered());
      } else {
        const code = await errorCode(error);
        notifications.danger(
          code === 'REAUTH_FAILED'
            ? $LL.passkeyReauthFailed()
            : code === 'PASSKEY_PASSWORD_NOT_SET'
              ? $LL.passkeyNeedsPassword()
              : code === 'RATE_LIMITED'
                ? $LL.reauthRateLimited()
                : code === 'MFA_ATTEMPTS_EXCEEDED'
                ? $LL.mfaTooManyAttempts()
                : code === 'PASSKEY_ALREADY_REGISTERED'
            ? $LL.passkeyAlreadyRegistered()
            : code === 'PASSKEY_LIMIT_REACHED'
              ? $LL.passkeyLimitReached()
              : $LL.passkeyAddFailed(),
        );
      }
    } finally {
      adding = false;
    }
  }

  /** The error code of a failed API response, which xfetch rejects with as [error, response] */
  async function errorCode(error: any): Promise<string> {
    try {
      const body = await error?.[1]?.json();
      return body?.error ?? '';
    } catch {
      return '';
    }
  }

  function removePasskey() {
    const passkey = removing;
    if (!passkey) {
      return;
    }

    xfetch(`/api/auth/passkeys/${passkey.id}`, { method: 'DELETE' })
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

<div class="mb-4" data-testid="passkeys">
  <p class="block text-gray-700 dark:text-gray-400 font-bold mb-2">
    {$LL.passkeysLabel()}
  </p>
  <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">{$LL.passkeysDescription()}</p>

  {#if passkeys.length === 0}
    <p class="text-sm text-gray-500 dark:text-gray-400 mb-3">{$LL.passkeysEmpty()}</p>
  {:else}
    <ul class="mb-3 divide-y divide-gray-200 dark:divide-gray-700 border border-gray-200 dark:border-gray-700 rounded-lg">
      {#each passkeys as passkey (passkey.id)}
        <li class="flex items-center justify-between gap-3 p-3" data-testid="passkey">
          <div class="flex items-center gap-3 min-w-0">
            <KeyRound class="w-5 h-5 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
            <div class="min-w-0">
              <p class="font-semibold text-gray-800 dark:text-gray-200 truncate">{passkey.name}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {$LL.passkeyCreatedOn({ date: formatDate(passkey.createdDate) })} ·
                {passkey.lastUsedDate
                  ? $LL.passkeyLastUsedOn({ date: formatDate(passkey.lastUsedDate) })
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

  <p class="text-sm text-gray-600 dark:text-gray-400 mb-2">{$LL.passkeyConfirmIntro()}</p>
  <div class="flex flex-col sm:flex-row gap-3 mb-3">
    <div class="grow">
      <label class="block text-sm text-gray-700 dark:text-gray-400 mb-1" for="passkeyPassword">
        {$LL.passkeyPasswordLabel()}
      </label>
      <TextInput
        id="passkeyPassword"
        name="passkeyPassword"
        type="password"
        autocomplete="current-password"
        bind:value={password}
        onkeydown={(e: KeyboardEvent) => {
          if (e.key === 'Enter') {
            addPasskey(e);
          }
        }}
      />
    </div>
    {#if mfaEnabled}
      <div class="grow">
        <label class="block text-sm text-gray-700 dark:text-gray-400 mb-1" for="passkeyPasscode">
          {$LL.mfaTokenLabel()}
        </label>
        <TextInput
          id="passkeyPasscode"
          name="passkeyPasscode"
          bind:value={passcode}
          inputmode="numeric"
          autocomplete="one-time-code"
          onkeydown={(e: KeyboardEvent) => {
            if (e.key === 'Enter') {
              addPasskey(e);
            }
          }}
        />
      </div>
    {/if}
  </div>
  <div class="flex flex-col sm:flex-row gap-3 sm:items-end">
    <div class="grow">
      <label class="block text-sm text-gray-700 dark:text-gray-400 mb-1" for="passkeyName">
        {$LL.passkeyNameLabel()}
      </label>
      <TextInput
        id="passkeyName"
        name="passkeyName"
        bind:value={name}
        placeholder={$LL.passkeyNamePlaceholder()}
        maxlength={64}
        icon={Fingerprint}
        onkeydown={(e: KeyboardEvent) => {
          // the profile form around this must not be submitted
          if (e.key === 'Enter') {
            addPasskey(e);
          }
        }}
      />
    </div>
    <HollowButton color="teal" disabled={adding || name.trim() === '' || (mfaEnabled && passcode === '')} onClick={addPasskey}>
      {$LL.passkeyAdd()}
    </HollowButton>
  </div>
</div>

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = null)}
    handleDelete={(e: Event) => {
      // this sits inside the profile form, which the confirm button would otherwise submit
      e.preventDefault();
      removePasskey();
    }}
    confirmText={$LL.passkeyRemoveText({ name: removing.name })}
    confirmBtnText={$LL.remove()}
  />
{/if}
