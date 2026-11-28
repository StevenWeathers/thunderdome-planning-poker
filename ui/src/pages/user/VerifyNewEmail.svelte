<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    token: string;
  }

  let { xfetch, notifications, token }: Props = $props();

  let confirming = $state(false);
  let emailChanged = $state(false);

  // waits for a click so that email scanners opening the link don't complete the change
  function confirm() {
    confirming = true;

    xfetch(`/api/users/${$user.id}/email-change/${token}/confirm`, { method: 'POST' })
      .then(res => res.json())
      .then(result => {
        user.update({ ...$user, email: result.data.email, verified: true });
        emailChanged = true;
      })
      .catch(() => {
        confirming = false;
        notifications.danger($LL.confirmNewEmailError());
      });
  }
</script>

<svelte:head>
  <title>{$LL.changeEmail()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="flex justify-center">
    <div class="w-full md:w-1/2 lg:w-1/3 bg-white dark:bg-gray-800 shadow-lg rounded-lg p-6 text-center">
      <h1 class="font-semibold font-rajdhani uppercase text-2xl md:text-3xl mb-4 dark:text-white">
        {$LL.changeEmail()}
      </h1>

      {#if emailChanged}
        <div class="text-green-700 dark:text-green-400" role="status">
          <p class="font-bold mb-2">{$LL.emailChanged()}</p>
          <p>{$LL.newEmailToLogin()}</p>
        </div>
      {:else if !$user.id}
        <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.confirmNewEmailLoginRequired()}</p>
        <a class="font-semibold text-indigo-600 dark:text-indigo-300" href={appRoutes.login}>{$LL.login()}</a>
      {:else}
        <SolidButton onClick={confirm} disabled={confirming} testid="confirm-new-email">
          {$LL.confirmNewEmail()}
        </SolidButton>
      {/if}
    </div>
  </div>
</PageLayout>
