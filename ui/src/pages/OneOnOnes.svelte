<script lang="ts">
  import GuideLink from '../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import OneOnOneList from '../components/oneOnOne/OneOnOneList.svelte';
  import OneOnOneMeetings from '../components/oneOnOne/OneOnOneMeetings.svelte';

  import type { NotificationService } from '../types/notifications';
  import type { ApiClient } from '../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    oneOnOneId?: string;
  }

  let { xfetch, router, notifications, oneOnOneId = '' }: Props = $props();

  const signedIn = $derived(!!$user.id && validateUserIsRegistered($user));

  onMount(() => {
    if (!signedIn) router.route(appRoutes.login);
  });
</script>

<svelte:head>
  <title>{$LL.oneOnOnes()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="mx-auto max-w-3xl">
    {#if signedIn}
      {#if oneOnOneId}
        {#key oneOnOneId}
          <OneOnOneMeetings {xfetch} {notifications} {oneOnOneId} />
        {/key}
      {:else}
        <h1 class="mb-2 text-3xl font-semibold font-rajdhani dark:text-white">{$LL.oneOnOnes()}</h1>
        <OneOnOneList {xfetch} {notifications} open={id => router.route(`${appRoutes.oneOnOnes}/${id}`)} />
      {/if}
    {/if}
  </div>
  <GuideLink slug="one-on-ones" label={$LL.oneOnOnesGuideLink()} />
</PageLayout>
