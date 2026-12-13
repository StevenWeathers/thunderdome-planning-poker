<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import OtpForm from '../../components/auth/OtpForm.svelte';
  import { startSession, toSessionUser } from '../../components/auth/session';
  import { takeTargetPage } from '../../components/auth/magicLinkTarget';
  import { appRoutes, PathPrefix } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { isSSORequired } from '../../components/auth/orgSSO';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { SessionUser } from '../../types/user';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    token: string;
  }

  let { xfetch, router, notifications, token }: Props = $props();

  let loggingIn = $state(false);
  let invalidLink = $state(false);
  let tooManyAttempts = $state(false);
  let mfa: { sessionId: string; user: SessionUser; theme: string } | null = $state(null);

  function finishLogin(sessionUser: SessionUser, theme: string) {
    startSession(sessionUser, theme);
    router.route(takeTargetPage(PathPrefix, appRoutes.dashboard), true);
  }

  // waits for a click so that email scanners opening the link don't use up the token
  function login() {
    loggingIn = true;

    xfetch('/api/auth/magic-link/login', { body: { token }, skip401Redirect: true })
      .then(res => res.json())
      .then(function (result) {
        const sessionUser = toSessionUser(result.data);
        const theme = result.data.user.theme;
        if (result.data.mfaRequired) {
          mfa = { sessionId: result.data.sessionId, user: sessionUser, theme };
        } else {
          finishLogin(sessionUser, theme);
        }
      })
      .catch(async function (error) {
        loggingIn = false;
        if (error?.[1]?.status === 401) {
          invalidLink = true;
        } else if (await isSSORequired(error)) {
          notifications.danger($LL.orgSSORequired());
        } else {
          notifications.danger($LL.authError());
        }
      });
  }

  function authMfa(passcode: string) {
    const pending = mfa!;

    xfetch('/api/auth/mfa', { body: { passcode, sessionId: pending.sessionId }, skip401Redirect: true })
      .then(function () {
        finishLogin(pending.user, pending.theme);
      })
      .catch(function (error) {
        if (error?.[1]?.status === 429) {
          tooManyAttempts = true;
        } else {
          notifications.danger($LL.mfaAuthError());
        }
      });
  }
</script>

<svelte:head>
  <title>{$LL.login()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="flex justify-center">
    <div class="w-full md:w-1/2 lg:w-1/3 bg-white dark:bg-gray-800 shadow-lg rounded-lg p-6 text-center">
      <h1 class="font-semibold font-rajdhani uppercase text-2xl md:text-3xl mb-4 dark:text-white">
        {$LL.login()}
      </h1>

      {#if invalidLink || tooManyAttempts}
        <p class="mb-4 text-red-600 dark:text-red-400" role="alert">
          {tooManyAttempts ? $LL.mfaTooManyAttempts() : $LL.magicLinkInvalid()}
        </p>
        <a class="font-semibold text-indigo-600 dark:text-indigo-300" href={appRoutes.login}>
          {$LL.returnToLogin()}
        </a>
      {:else if mfa}
        <div class="text-start">
          <OtpForm {authMfa} />
        </div>
      {:else}
        <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.magicLinkConfirmText()}</p>
        <SolidButton onClick={login} disabled={loggingIn} testid="magic-link-login">{$LL.login()}</SolidButton>
      {/if}
    </div>
  </div>
</PageLayout>
