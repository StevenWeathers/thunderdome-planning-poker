<script lang="ts" module>
  import { AppConfig } from '../../config';

  /** whether people manage their own password here, rather than through an identity provider */
  export function securityPasswordAvailable() {
    const { LdapEnabled, HeaderAuthEnabled, OIDCAuthEnabled, MagicLinkRequired } = AppConfig;
    return !LdapEnabled && !HeaderAuthEnabled && !OIDCAuthEnabled && !MagicLinkRequired;
  }
</script>

<script lang="ts">
  import { KeyRound, ShieldCheck } from '@lucide/svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import UpdatePasswordForm from './UpdatePasswordForm.svelte';
  import PasskeyManager from './PasskeyManager.svelte';
  import SetupMFA from '../auth/SetupMFA.svelte';
  import RemoveMFA from '../auth/RemoveMFA.svelte';
  import { passkeysSupported } from '../auth/passkey';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    /** the user's password credential, which holds whether 2FA is on; null when they have none */
    credential: { mfa_enabled?: boolean } | null;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { credential = $bindable(), xfetch, notifications }: Props = $props();

  const canChangePassword = securityPasswordAvailable();
  const canUsePasskeys = AppConfig.PasskeyEnabled && passkeysSupported();

  let updatingPassword = $state(false);
  let showMfaSetup = $state(false);
  let showMfaRemove = $state(false);

  const mfaEnabled = $derived(!!credential?.mfa_enabled);

  function toggleUpdatePassword() {
    updatingPassword = !updatingPassword;
  }

  function updateUserPassword(password1: string, password2: string, currentPassword: string) {
    xfetch('/api/auth/update-password', { body: { currentPassword, password1, password2 }, method: 'PATCH' })
      .then(function () {
        notifications.success($LL.passwordUpdated(), 1500);
        updatingPassword = false;
      })
      .catch(async function (error) {
        const messages: Record<string, () => string> = {
          INVALID_CURRENT_PASSWORD: $LL.currentPasswordIncorrect,
          PASSWORD_NOT_SET: $LL.passwordNotSet,
          RATE_LIMITED: $LL.passwordChangeTooManyAttempts,
        };
        const message = messages[await apiErrorCode(error)] ?? $LL.passwordUpdateError;
        notifications.danger(message());
      });
  }

  function toggleMfaSetup() {
    showMfaSetup = !showMfaSetup;
  }

  function toggleMfaRemove() {
    showMfaRemove = !showMfaRemove;
  }

  function setMfaEnabled(enabled: boolean) {
    if (credential) {
      credential = { ...credential, mfa_enabled: enabled };
    }
  }
</script>

<div class="bg-white dark:bg-gray-800 shadow-lg rounded-lg divide-y divide-gray-200 dark:divide-gray-700">
  {#if canChangePassword}
    <section class="p-4 md:p-6" aria-labelledby="security-password">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="flex-1 min-w-[12rem]">
          <h3 id="security-password" class="flex items-center gap-2 text-lg font-semibold dark:text-white">
            <KeyRound class="h-5 w-5 text-gray-500 dark:text-gray-400" />
            {$LL.password()}
          </h3>
          <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.securityPasswordDescription()}</p>
        </div>
        {#if !updatingPassword}
          <HollowButton onClick={toggleUpdatePassword} testid="toggle-updatepassword">
            {$LL.updatePassword()}
          </HollowButton>
        {/if}
      </div>

      {#if updatingPassword}
        <div class="mt-4 max-w-lg">
          <UpdatePasswordForm
            handleUpdate={updateUserPassword}
            toggleForm={toggleUpdatePassword}
            {notifications}
            requireCurrent
            note={AppConfig.PasskeyEnabled ? $LL.passwordUpdatePasskeyNote() : ''}
          />
        </div>
      {/if}
    </section>
  {/if}

  {#if credential}
    <section class="p-4 md:p-6" aria-labelledby="security-mfa">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="flex-1 min-w-[12rem]">
          <h3 id="security-mfa" class="flex flex-wrap items-center gap-2 text-lg font-semibold dark:text-white">
            <ShieldCheck class="h-5 w-5 text-gray-500 dark:text-gray-400" />
            {$LL.mfa2faLabel()}
            <span
              class="rounded-full px-2 py-0.5 text-xs font-bold uppercase {mfaEnabled
                ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200'
                : 'bg-gray-200 text-gray-700 dark:bg-gray-700 dark:text-gray-300'}"
              data-testid="mfa-status"
            >
              {mfaEnabled ? $LL.profileOn() : $LL.profileOff()}
            </span>
          </h3>
          <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.securityMfaDescription()}</p>
        </div>
        {#if !mfaEnabled}
          <HollowButton color="teal" onClick={toggleMfaSetup} testid="mfa-setup">{$LL.mfa2faSetup()}</HollowButton>
        {:else}
          <HollowButton color="red" onClick={toggleMfaRemove} testid="mfa-remove">{$LL.mfa2faRemove()}</HollowButton>
        {/if}
      </div>
    </section>

    {#if canUsePasskeys}
      <section class="p-4 md:p-6">
        <PasskeyManager {xfetch} {notifications} {mfaEnabled} />
      </section>
    {/if}
  {/if}
</div>

{#if showMfaSetup}
  <SetupMFA
    {notifications}
    {xfetch}
    toggleSetup={toggleMfaSetup}
    handleComplete={() => {
      setMfaEnabled(true);
      toggleMfaSetup();
    }}
  />
{/if}

{#if showMfaRemove}
  <RemoveMFA
    toggleRemove={toggleMfaRemove}
    handleComplete={() => {
      setMfaEnabled(false);
      toggleMfaRemove();
    }}
    {xfetch}
    {notifications}
  />
{/if}
