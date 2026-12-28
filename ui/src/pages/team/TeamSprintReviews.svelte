<script lang="ts">
  import { onMount } from 'svelte';

  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import CreateSprintReview from '../../components/sprintreview/CreateSprintReview.svelte';
  import SprintReviewList from '../../components/sprintreview/SprintReviewList.svelte';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    teamId: string;
    organizationId?: string;
    departmentId?: string;
  }

  let { xfetch, router, notifications, teamId, organizationId, departmentId }: Props = $props();

  let isAdmin = $state(false);

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    xfetch(`/api/teams/${teamId}`)
      .then(res => res.json())
      .then(({ data }) => {
        isAdmin = [data.organizationRole, data.departmentRole, data.teamRole].includes('ADMIN');
      })
      .catch(() => notifications.danger($LL.getTeamsError()));
  });
</script>

<svelte:head>
  <title>{$LL.sprintReviews()} | {$LL.appName()}</title>
</svelte:head>

<TeamPageLayout activePage="sprint-reviews" {teamId} {organizationId} {departmentId}>
  <h1 class="mb-6 font-rajdhani text-3xl font-semibold dark:text-white">{$LL.sprintReviews()}</h1>
  <div class="flex flex-wrap">
    <div class="mb-4 w-full lg:w-3/5 lg:pe-4">
      <SprintReviewList {xfetch} {notifications} path="/api/teams/{teamId}/sprint-reviews" canDelete={isAdmin} />
    </div>
    <div class="w-full lg:w-2/5">
      <div class="rounded-lg bg-white p-6 shadow-lg dark:bg-gray-800 dark:text-white">
        <h2 class="mb-4 font-rajdhani text-2xl font-semibold uppercase">{$LL.sprintReviewCreate()}</h2>
        <CreateSprintReview {xfetch} {notifications} {router} {teamId} />
      </div>
    </div>
  </div>
</TeamPageLayout>
