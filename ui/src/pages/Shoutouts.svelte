<script lang="ts">
  import GuideLink from '../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import ShoutoutBoard from '../components/shoutout/ShoutoutBoard.svelte';

  import type { NotificationService } from '../types/notifications';
  import type { ApiClient } from '../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const signedIn = $derived(!!$user.id && validateUserIsRegistered($user));

  onMount(() => {
    if (!signedIn) {
      router.route(appRoutes.login);
    }
  });
</script>

<svelte:head>
  <title>{$LL.shoutouts()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="mx-auto max-w-3xl">
    <h1 class="mb-2 text-3xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.shoutouts()}</h1>
    {#if signedIn}
      <ShoutoutBoard {xfetch} {notifications} />
    {/if}
  </div>
  <GuideLink slug="peer-feedback" label={$LL.peerFeedbackGuideLink()} />
</PageLayout>
