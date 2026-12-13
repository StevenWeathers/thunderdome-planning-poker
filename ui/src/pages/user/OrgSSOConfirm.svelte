<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import { startSession, toSessionUser } from '../../components/auth/session';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    token: string;
  }

  let { xfetch, router, notifications, token }: Props = $props();

  let confirming = $state(false);
  let failure = $state('');

  // waits for a click so that email scanners opening the link don't use up the token, which works only once
  function confirm() {
    confirming = true;

    xfetch('/api/auth/sso/confirm', { body: { token }, skip401Redirect: true })
      .then(res => res.json())
      .then(function (result) {
        if (result.data.purpose === 'link') {
          notifications.success($LL.orgSSOLinked());
          router.route(`${appRoutes.profile}?tab=connections`, true);
          return;
        }
        startSession(toSessionUser(result.data), result.data.user.theme);
        router.route(appRoutes.dashboard, true);
      })
      .catch(function (error) {
        confirming = false;
        const status = error?.[1]?.status;
        if (status === 400) {
          failure = $LL.orgSSOConfirmInvalid();
        } else if (status === 409) {
          failure = $LL.orgSSOAccountExists();
        } else {
          failure = $LL.orgSSOLoginFailed();
        }
      });
  }
</script>

<svelte:head>
  <title>{$LL.orgSSOConfirmTitle()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="flex justify-center">
    <div class="w-full md:w-1/2 lg:w-1/3 bg-white dark:bg-gray-800 shadow-lg rounded-lg p-6 text-center">
      <h1 class="font-semibold font-rajdhani uppercase text-2xl md:text-3xl mb-4 dark:text-white">
        {$LL.orgSSOConfirmTitle()}
      </h1>

      {#if failure}
        <p class="mb-4 text-red-600 dark:text-red-400" role="alert" data-testid="org-sso-confirm-error">{failure}</p>
        <a class="font-semibold text-indigo-600 dark:text-indigo-300" href={appRoutes.login}>
          {$LL.returnToLogin()}
        </a>
      {:else}
        <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.orgSSOConfirmText()}</p>
        <SolidButton onClick={confirm} disabled={confirming} testid="org-sso-confirm">
          {$LL.orgSSOConfirmButton()}
        </SolidButton>
      {/if}
    </div>
  </div>
</PageLayout>
