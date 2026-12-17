<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { savePendingAuthorization, takePendingAuthorization } from '../../components/auth/pendingAuthorization';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    requestId: string;
    /** leaves the app for the one being connected */
    redirect?: (url: string) => void;
  }

  interface ConnectRequest {
    clientName: string;
    clientHost: string;
    redirectUri: string;
    redirectHost: string;
    blockedReason: string;
  }

  let { xfetch, router, notifications, requestId, redirect = url => window.location.assign(url) }: Props = $props();

  let request = $state<ConnectRequest | null>(null);
  let failure = $state('');
  let answering = $state(false);

  let blocked = $derived.by(() => {
    switch (request?.blockedReason) {
      case '':
      case undefined:
        return '';
      case 'ADMIN_NOT_ALLOWED':
        return $LL.authorizeAppAdminNotAllowed();
      case 'REQUIRES_VERIFIED_USER':
        return $LL.authorizeAppRequiresVerified();
      case 'REQUIRES_SUBSCRIBED_USER':
        return $LL.authorizeAppRequiresSubscription();
      default:
        return $LL.authorizeAppFailed();
    }
  });

  // an address on the person's own device, where any program there could be listening
  let onDevice = $derived(/^http:\/\/(localhost|127\.0\.0\.1|\[::1\])[:/?]/.test(request?.redirectUri ?? ''));

  const endpoint = () => `/api/oauth-requests/${requestId}`;

  function signIn() {
    savePendingAuthorization(requestId);
    router.route(`${appRoutes.login}/authorize-app/${requestId}`, true);
  }

  function fail(error: any) {
    const status = error?.[1]?.status;
    if (status === 401 || status === 403) {
      signIn();
      return;
    }
    failure = status === 404 || status === 400 ? $LL.authorizeAppInvalid() : $LL.authorizeAppFailed();
  }

  function answer(choice: 'approve' | 'deny') {
    answering = true;

    xfetch(`${endpoint()}/${choice}`, { method: 'POST', skip401Redirect: true })
      .then(res => res.json())
      .then(result => redirect(result.data.redirectUrl))
      .catch(error => {
        answering = false;
        if (error?.[1]?.status === 403) {
          notifications.danger($LL.authorizeAppFailed());
          return;
        }
        fail(error);
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      signIn();
      return;
    }
    takePendingAuthorization();

    xfetch(endpoint(), { skip401Redirect: true })
      .then(res => res.json())
      .then(result => (request = result.data))
      .catch(fail);
  });
</script>

<svelte:head>
  <title>{$LL.authorizeAppTitle()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="flex justify-center">
    <div class="w-full md:w-2/3 lg:w-1/2 bg-white dark:bg-gray-800 shadow-lg rounded-lg p-6">
      <h1 class="font-semibold font-rajdhani uppercase text-2xl md:text-3xl mb-4 dark:text-white">
        {$LL.authorizeAppTitle()}
      </h1>

      {#if failure}
        <p class="text-red-600 dark:text-red-400" role="alert" data-testid="authorize-app-error">{failure}</p>
      {:else if request}
        <div class="space-y-4 text-gray-700 dark:text-gray-300">
          <p class="text-lg font-semibold break-words dark:text-white">
            {$LL.authorizeAppQuestion({ client: request.clientName })}
          </p>
          <p class="text-sm">{$LL.authorizeAppNameNotVerified()}</p>
          <dl class="text-sm space-y-2">
            {#if request.clientHost}
              <div>
                <dt class="font-semibold">{$LL.authorizeAppPublishedBy()}</dt>
                <dd class="break-all" dir="ltr">{request.clientHost}</dd>
              </div>
            {/if}
            <div>
              <dt class="font-semibold">{$LL.authorizeAppRedirectsTo()}</dt>
              <dd class="break-all" dir="ltr" data-testid="authorize-app-redirect">{request.redirectUri}</dd>
            </div>
          </dl>
          {#if !request.clientHost}
            <p class="text-sm" data-testid="authorize-app-self-registered">{$LL.authorizeAppSelfRegistered()}</p>
          {/if}
          {#if onDevice}
            <p class="text-sm font-semibold" data-testid="authorize-app-on-device">{$LL.authorizeAppOnDevice()}</p>
          {/if}
          <div>
            <p class="font-semibold">{$LL.authorizeAppAbilities()}</p>
            <ul class="list-disc ms-5">
              <li>{$LL.authorizeAppCanRead()}</li>
              {#if AppConfig.FeatureProject}
                <li>{$LL.authorizeAppCanChangeWorkItems()}</li>
              {/if}
              {#if AppConfig.FeatureWiki}
                <li>{$LL.authorizeAppCanChangeWiki()}</li>
              {/if}
            </ul>
          </div>

          {#if blocked}
            <p class="text-red-600 dark:text-red-400" role="alert">{blocked}</p>
          {/if}

          <div class="flex flex-wrap justify-end gap-2">
            <HollowButton onClick={() => answer('deny')} disabled={answering} testid="authorize-app-deny">
              {$LL.authorizeAppDeny()}
            </HollowButton>
            {#if !blocked}
              <SolidButton onClick={() => answer('approve')} disabled={answering} testid="authorize-app-approve">
                {$LL.authorizeAppApprove()}
              </SolidButton>
            {/if}
          </div>
        </div>
      {/if}
    </div>
  </div>
</PageLayout>
