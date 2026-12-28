<script lang="ts">
  import { onMount } from 'svelte';

  import PageLayout from '../../components/PageLayout.svelte';
  import CreateSprintReview from '../../components/sprintreview/CreateSprintReview.svelte';
  import SprintReviewList from '../../components/sprintreview/SprintReviewList.svelte';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    router: any;
  }

  let { xfetch, notifications, router }: Props = $props();

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
    }
  });
</script>

<svelte:head>
  <title>{$LL.sprintReviews()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <h1 class="mb-2 font-rajdhani text-4xl font-semibold uppercase dark:text-white">{$LL.sprintReviews()}</h1>
  <p class="mb-6 text-gray-600 dark:text-gray-300">{$LL.sprintReviewDescription()}</p>

  <div class="flex flex-wrap">
    <div class="mb-4 w-full md:w-1/2 md:pe-4 lg:w-3/5">
      {#if $user.id}
        <SprintReviewList {xfetch} {notifications} path="/api/users/{$user.id}/sprint-reviews" />
      {/if}
    </div>
    <div class="w-full md:w-1/2 md:ps-2 lg:w-2/5 xl:ps-4">
      <div class="rounded-lg bg-white p-6 shadow-lg dark:bg-gray-800 dark:text-white">
        <h2 class="mb-4 font-rajdhani text-3xl font-semibold uppercase leading-tight">{$LL.sprintReviewCreate()}</h2>
        <CreateSprintReview {xfetch} {notifications} {router} />
      </div>
    </div>
  </div>
</PageLayout>
