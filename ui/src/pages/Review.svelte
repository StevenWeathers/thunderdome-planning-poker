<script lang="ts">
  import GuideLink from '../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';

  import PageLayout from '../components/PageLayout.svelte';
  import ReviewWriter from '../components/reviewCycle/ReviewWriter.svelte';
  import { user } from '../stores';
  import { validateUserIsRegistered } from '../validationUtils';
  import { appRoutes } from '../config';
  import LL from '../i18n/i18n-svelte';

  import type { ApiClient } from '../types/apiclient';
  import type { NotificationService } from '../types/notifications';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    pairingId: string;
  }

  let { xfetch, router, notifications, pairingId }: Props = $props();

  const registered = $derived(Boolean($user.id) && validateUserIsRegistered($user));

  onMount(() => {
    if (!registered) {
      router.route(appRoutes.login);
    }
  });
</script>

<svelte:head>
  <title>{$LL.reviewsMine()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  {#if registered}
    <div class="mx-auto w-full max-w-3xl">
      {#key pairingId}
        <ReviewWriter {xfetch} {notifications} {pairingId} />
      {/key}
    </div>
  {/if}
  <GuideLink slug="reviews-and-growth" label={$LL.reviewsGuideLink()} />
</PageLayout>
