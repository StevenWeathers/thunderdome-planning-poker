<script lang="ts">
  import { onMount } from 'svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import MyReviewResults from '../components/reviewCycle/MyReviewResults.svelte';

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
  <title>{$LL.reviewResultsTitle()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  {#if registered}
    <div class="mx-auto max-w-3xl">
      <a class="text-blue-600 hover:underline dark:text-sky-400" href={appRoutes.myGrowth}>{$LL.myGrowthBack()}</a>
      <div class="mt-4">
        <MyReviewResults {xfetch} {notifications} />
      </div>
    </div>
  {/if}
</PageLayout>
