<script lang="ts">
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { validateUserIsRegistered } from '../../validationUtils';
  import SolidButton from '../global/SolidButton.svelte';
  import { refreshVerifiedEmail } from './verifiedEmail';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let { notifications, xfetch }: Props = $props();

  // only a password user whose email isn't verified, on an instance that asks for it. Those who signed up before it was
  // asked for can still sign in, and are asked to verify here.
  const show = $derived(
    !!AppConfig.RequireVerifiedEmail && !!$user?.id && validateUserIsRegistered($user) && $user.verified === false,
  );

  // what is kept in the cookie may be out of date, so it is checked once for each user before nagging them
  let checkedFor = '';
  $effect(() => {
    if (show && checkedFor !== $user.id) {
      checkedFor = $user.id;
      refreshVerifiedEmail(xfetch);
    }
  });

  let sending = $state(false);

  function requestVerifyEmail() {
    sending = true;

    xfetch(`/api/users/${$user.id}/request-verify`, { method: 'POST' })
      .then(function () {
        notifications.success($LL.requestVerifyEmailSuccess());
      })
      .catch(function () {
        notifications.danger($LL.requestVerifyEmailFailure());
      })
      .finally(function () {
        sending = false;
      });
  }
</script>

<!-- the live region stays in the page so that screen readers announce the message when it appears -->
<div role="status">
  {#if show}
    <div
      class="mb-8 rounded-2xl bg-yellow-50 dark:bg-yellow-900/20 p-6 ring-1 ring-yellow-200 dark:ring-yellow-700 flex items-center justify-between flex-wrap gap-4"
      data-testid="unverified-email-banner"
    >
      <p class="font-medium text-yellow-800 dark:text-yellow-200">{$LL.unverifiedEmailBanner()}</p>
      <SolidButton color="blue" disabled={sending} onClick={requestVerifyEmail} testid="unverified-email-resend">
        {$LL.requestVerifyEmail()}
      </SolidButton>
    </div>
  {/if}
</div>
