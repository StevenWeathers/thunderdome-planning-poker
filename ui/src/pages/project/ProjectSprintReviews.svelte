<script lang="ts">
  import { onMount } from 'svelte';

  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SprintReviewList from '../../components/sprintreview/SprintReviewList.svelte';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  let project = $state({ name: '' });
  let meta = $state<Partial<ProjectMeta>>({});

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(`/api/projects/${projectId}`)
      .then(res => res.json())
      .then(result => {
        project = result.data;
        meta = result.meta ?? {};
      })
      .catch(() => notifications.danger($LL.projectGetError()));
  });
</script>

<svelte:head>
  <title>{$LL.sprintReviews()} {project.name} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="sprint-reviews"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-6 font-rajdhani text-3xl font-semibold dark:text-white">{$LL.sprintReviews()}</h1>
    <SprintReviewList {xfetch} {notifications} path="/api/projects/{projectId}/sprint-reviews" />
  </div>
</ProjectPageLayout>
