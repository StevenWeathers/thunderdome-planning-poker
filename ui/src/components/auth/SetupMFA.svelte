<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';

  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { ShieldIcon } from '@lucide/svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import { onMount } from 'svelte';

  interface Props {
    toggleSetup?: any;
    handleComplete?: any;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { toggleSetup = () => {}, handleComplete = () => {}, xfetch, notifications }: Props = $props();

  let qrCode = $state('');
  let secret = $state('');
  let password = $state('');
  let passcode = $state('');
  let focusInput: any = $state();

  onMount(() => {
    xfetch('/api/auth/mfa/setup/generate', { method: 'POST' })
      .then(res => res.json())
      .then(r => {
        qrCode = r.data.qrCode;
        secret = r.data.secret;
      })
      .catch(() => {
        notifications.danger($LL.mfaGenerateFailed());
      });

    focusInput?.focus();
  });

  /** The error code of a failed API response, which xfetch rejects with as [error, response] */
  async function errorCode(error: any): Promise<string> {
    try {
      return (await error?.[1]?.json())?.error ?? '';
    } catch {
      return '';
    }
  }

  function onSubmit(e: Event) {
    e.preventDefault();
    // a session alone can't turn 2FA on, the password confirms it is the user
    xfetch('/api/auth/mfa/setup/validate', { body: { secret, passcode, password } })
      .then(res => res.json())
      .then(r => {
        if (r.data.result === 'SUCCESS') {
          notifications.success($LL.mfaSetupSuccess());
          handleComplete();
        } else {
          notifications.danger(`${r.data.result}`);
        }
      })
      .catch(async error => {
        const code = await errorCode(error);
        notifications.danger(
          code === 'REAUTH_FAILED'
            ? $LL.passkeyReauthFailed()
            : code === 'REAUTH_PASSWORD_NOT_SET'
              ? $LL.mfaSetupNeedsPassword()
              : code === 'RATE_LIMITED'
                ? $LL.reauthRateLimited()
                : $LL.mfaSetupFailed(),
        );
        password = '';
      });
  }

  let submitDisabled = $derived(passcode === '' || password === '');

</script>

<Modal
  closeModal={toggleSetup}
  widthClasses="md:w-2/3 lg:w-1/2"
  ariaLabel={$LL.modalSetupMultifactorAuth()}
  ariaDescribedby="mfaIntro"
>
  <div class="pt-12">
    <div class="dark:text-gray-300 text-center">
      <p class="font-rajdhani text-lg mb-2" id="mfaIntro">
        {$LL.mfaSetupIntro()}
      </p>
      {#if qrCode !== ''}
        <img src="data:image/png;base64,{qrCode}" class="m-auto" alt="MFA QR Code" />

        <p class="mt-2 font-rajdhani text-xl text-red-500">
          {$LL.mfaSecretKeyLabel()}: {secret}
        </p>
      {/if}
    </div>
    <form onsubmit={onSubmit} name="validateMFAPasscode" class="mt-8">
      <p class="text-center text-sm text-gray-600 dark:text-gray-400 mb-4">{$LL.mfaSetupConfirmIntro()}</p>
      <div class="mb-4">
        <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="setupMfaPassword">
          {$LL.passkeyPasswordLabel()}
        </label>
        <TextInput
          id="setupMfaPassword"
          name="setupMfaPassword"
          type="password"
          required
          autocomplete="current-password"
          bind:value={password}
        />
      </div>
      <div class="mb-4">
        <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="otp">
          {$LL.mfaTokenLabel()}
        </label>
        <TextInput
          bind:value={passcode}
          bind:this={focusInput}
          placeholder={$LL.mfaTokenPlaceholder()}
          id="otp"
          name="otp"
          required
          icon={ShieldIcon}
          inputmode="numeric"
          pattern="[0-9]*"
          autocomplete="one-time-code"
        />
      </div>

      <div>
        <div class="text-right">
          <SolidButton type="submit" disabled={submitDisabled}>
            {$LL.mfaConfirmToken()}
          </SolidButton>
        </div>
      </div>
    </form>
  </div>
</Modal>
