<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../components/PageLayout.svelte';
  import QueryViews from '../components/work/QueryViews.svelte';
  import MyReviews from '../components/reviewCycle/MyReviews.svelte';
  import MyReviewResults from '../components/reviewCycle/MyReviewResults.svelte';
  import MyOnboarding from '../components/onboarding/MyOnboarding.svelte';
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
  }

  let { xfetch, router, notifications }: Props = $props();

  const registered = $derived(Boolean($user.id) && validateUserIsRegistered($user));

  onMount(() => {
    if (!registered) {
      router.route(appRoutes.login);
    }
  });
</script>

<svelte:head>
  <title>{$LL.myWork()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  {#if registered}
    <MyOnboarding {xfetch} {notifications} />
    <MyReviews {xfetch} {notifications} />
    <MyReviewResults {xfetch} {notifications} />
    <QueryViews {xfetch} {notifications} />
  {/if}
</PageLayout>
