<script lang="ts">
  import { onMount } from 'svelte';

  import PageLayout from '../components/PageLayout.svelte';
  import ReviewResults from '../components/reviewCycle/ReviewResults.svelte';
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
    cycleId: string;
    subjectId: string;
  }

  let { xfetch, router, notifications, cycleId, subjectId }: Props = $props();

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
    <div class="mx-auto w-full max-w-3xl">
      {#key `${cycleId}/${subjectId}`}
        <ReviewResults {xfetch} {notifications} {cycleId} {subjectId} />
      {/key}
    </div>
  {/if}
</PageLayout>
