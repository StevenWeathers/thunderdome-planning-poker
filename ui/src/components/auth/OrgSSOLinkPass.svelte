<script lang="ts">
  import { Link } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import OtpForm from './OtpForm.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    // whether the account's two-factor passcode is needed before linking can start
    mfaRequired: boolean;
    // called when the pass can no longer be used, to sign in again
    onDone: () => void;
    // where the browser goes to sign in at the identity provider, replaced in tests
    navigate?: (url: string) => void;
  }

  let {
    xfetch,
    notifications,
    mfaRequired,
    onDone,
    navigate = (url: string) => {
      window.location.href = url;
    },
  }: Props = $props();

  // starts from the pass as issued, then tracks the passcode given here
  // svelte-ignore state_referenced_locally
  let mfaPending = $state(mfaRequired);
  let busy = $state(false);

  function expired() {
    notifications.danger($LL.orgSSOLinkPassExpired());
    onDone();
  }

  function submitPasscode(passcode: string) {
    xfetch('/api/auth/sso/link-pass/mfa', { body: { passcode }, skip401Redirect: true })
      .then(res => res.json())
      .then(() => {
        mfaPending = false;
      })
      .catch(error => {
        const status = error?.[1]?.status;
        if (status === 429) {
          notifications.danger($LL.mfaTooManyAttempts());
          onDone();
        } else if (status === 400) {
          expired();
        } else {
          notifications.danger($LL.mfaAuthError());
        }
      });
  }

  function startLink() {
    busy = true;
    xfetch('/api/auth/sso/link-pass/start', { method: 'POST', skip401Redirect: true })
      .then(res => res.json())
      .then(result => navigate(result.data.authorizeUrl))
      .catch(error => {
        busy = false;
        if (error?.[1]?.status === 400) {
          expired();
        } else {
          notifications.danger($LL.orgSSOLoginFailed());
        }
      });
  }
</script>

<div class="space-y-6" data-testid="org-sso-link-pass">
  <div class="space-y-2">
    <h2 class="text-lg font-semibold dark:text-white">{$LL.orgSSOLinkPassTitle()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.orgSSOLinkPassDescription()}</p>
  </div>
  {#if mfaPending}
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.orgSSOLinkPassMFA()}</p>
    <OtpForm authMfa={submitPasscode} />
  {:else}
    <button
      type="button"
      data-testid="org-sso-link-pass-start"
      disabled={busy}
      class="w-full flex justify-center items-center gap-2 py-3 px-4 rounded-lg border border-transparent text-lg font-medium text-white bg-gradient-to-r from-purple-500 to-indigo-500 hover:from-purple-600 hover:to-indigo-600 focus:outline-none focus:ring-2 focus:ring-purple-500 disabled:opacity-50 disabled:cursor-not-allowed"
      onclick={startLink}
    >
      <Link class="h-5 w-5" aria-hidden="true" />
      {$LL.orgSSOLinkPassStart()}
    </button>
  {/if}
  <button
    type="button"
    class="w-full text-sm font-medium text-purple-600 dark:text-purple-400 hover:text-purple-500"
    onclick={onDone}
  >
    {$LL.orgSSOLinkPassCancel()}
  </button>
</div>
