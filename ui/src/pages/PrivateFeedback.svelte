<script lang="ts">
  import GuideLink from '../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import PrivateFeedbackBoard from '../components/privateFeedback/PrivateFeedbackBoard.svelte';

  import type { NotificationService } from '../types/notifications';
  import type { ApiClient } from '../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const signedIn = $derived(!!$user.id && validateUserIsRegistered($user));
  // a notification of a request or of shared feedback opens its tab
  const tab = new URLSearchParams(window.location.search).get('tab');
  const initialTab = tab === 'requests' || tab === 'shared' ? tab : 'received';

  onMount(() => {
    if (!signedIn) {
      router.route(appRoutes.login);
    }
  });
</script>

<svelte:head>
  <title>{$LL.privateFeedback()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="mx-auto max-w-3xl">
    <h1 class="mb-2 text-3xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.privateFeedback()}</h1>
    {#if signedIn}
      <PrivateFeedbackBoard {xfetch} {notifications} {initialTab} />
    {/if}
  </div>
  <GuideLink slug="soia-feedback" label={$LL.soiaGuideLink()} />
  <GuideLink slug="receiving-feedback" label={$LL.receivingFeedbackGuideLink()} />
</PageLayout>
