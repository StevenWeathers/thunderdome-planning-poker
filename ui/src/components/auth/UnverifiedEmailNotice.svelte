<script lang="ts">
  import { Mail } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** The email they tried to sign in with, when known */
    initialEmail?: string;
  }

  let { xfetch, notifications, initialEmail = '' }: Props = $props();

  // svelte-ignore state_referenced_locally
  let email = $state(initialEmail);
  let sending = $state(false);

  function handleSubmit(e: Event) {
    e.preventDefault();
    sending = true;

    xfetch('/api/auth/verify/resend', { body: { email }, skip401Redirect: true })
      .then(function () {
        // the same answer whether or not an account is waiting, so it can't be used to find accounts
        notifications.success($LL.verifyEmailResendSuccess());
      })
      .catch(function () {
        notifications.danger($LL.requestVerifyEmailFailure());
      })
      .finally(function () {
        sending = false;
      });
  }
</script>

<div
  class="space-y-4 mb-6 p-4 rounded-lg bg-yellow-100 text-yellow-900 dark:bg-yellow-900/40 dark:text-yellow-100"
  role="alert"
  data-testid="email-not-verified"
>
  <p>{$LL.emailNotVerified()}</p>
  <form onsubmit={handleSubmit} class="space-y-4" name="resendVerification">
    <TextInput
      id="verifyResendEmail"
      name="verifyResendEmail"
      data-testid="verify-resend-email"
      type="email"
      autocomplete="email"
      placeholder={$LL.enterYourEmail()}
      aria-label={$LL.enterYourEmail()}
      required
      bind:value={email}
      icon={Mail}
    />
    <button
      type="submit"
      disabled={sending}
      data-testid="verify-resend"
      class="w-full flex justify-center py-2 px-4 border border-transparent text-lg font-medium rounded-lg text-white transition-all duration-300 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500 bg-gradient-to-r from-purple-500 to-indigo-500 hover:from-purple-600 hover:to-indigo-600 disabled:opacity-50 disabled:cursor-not-allowed"
    >
      {$LL.requestVerifyEmail()}
    </button>
  </form>
</div>
