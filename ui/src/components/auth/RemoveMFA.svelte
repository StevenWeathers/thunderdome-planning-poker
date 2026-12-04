<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { ShieldIcon } from '@lucide/svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    toggleRemove?: () => void;
    handleComplete?: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { toggleRemove = () => {}, handleComplete = () => {}, xfetch, notifications }: Props = $props();

  let password = $state('');
  let passcode = $state('');
  let busy = $state(false);

  /** The error code of a failed API response, which xfetch rejects with as [error, response] */
  async function errorCode(error: any): Promise<string> {
    try {
      return (await error?.[1]?.json())?.error ?? '';
    } catch {
      return '';
    }
  }

  async function onSubmit(e: Event) {
    e.preventDefault();
    if (busy || passcode === '') {
      return;
    }
    busy = true;

    // a session alone can't turn 2FA off, the password and a current code confirm it is the user
    try {
      await xfetch('/api/auth/mfa', { method: 'DELETE', body: { password, passcode } });
      notifications.success($LL.mfa2faRemoveSuccess());
      handleComplete();
    } catch (error: any) {
      const code = await errorCode(error);
      notifications.danger(
        code === 'REAUTH_FAILED'
          ? $LL.passkeyReauthFailed()
          : code === 'RATE_LIMITED'
            ? $LL.reauthRateLimited()
            : error?.[1]?.status === 429
              ? $LL.mfaTooManyAttempts()
            : $LL.mfa2faRemoveFailure(),
      );
      passcode = '';
    } finally {
      busy = false;
    }
  }
</script>

<Modal closeModal={toggleRemove} widthClasses="md:w-2/3 lg:w-1/2" ariaLabel={$LL.mfa2faRemove()}>
  <form onsubmit={onSubmit} name="removeMFA" class="pt-12">
    <p class="text-center text-gray-800 dark:text-gray-100 font-semibold text-lg mb-4">
      {$LL.mfa2faRemoveText()}
    </p>
    <p class="text-center text-sm text-gray-600 dark:text-gray-400 mb-6">{$LL.mfaRemoveConfirmIntro()}</p>

    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="removeMfaPassword">
        {$LL.passkeyPasswordLabel()}
      </label>
      <TextInput
        id="removeMfaPassword"
        name="removeMfaPassword"
        type="password"
        autocomplete="current-password"
        bind:value={password}
      />
    </div>
    <div class="mb-6">
      <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="removeMfaPasscode">
        {$LL.mfaTokenLabel()}
      </label>
      <TextInput
        id="removeMfaPasscode"
        name="removeMfaPasscode"
        bind:value={passcode}
        required
        icon={ShieldIcon}
        inputmode="numeric"
        pattern="[0-9]*"
        autocomplete="one-time-code"
      />
    </div>

    <div class="text-right">
      <SolidButton type="submit" color="red" disabled={busy || passcode === ''}>
        {$LL.remove()}
      </SolidButton>
    </div>
  </form>
</Modal>
