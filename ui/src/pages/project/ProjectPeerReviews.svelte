<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ReviewCycles from '../../components/reviewCycle/ReviewCycles.svelte';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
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

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let ready = $state(false);
  // the release the review was started from
  const release = new URLSearchParams(window.location.search).get('release') ?? '';

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    xfetch(`/api/projects/${projectId}`)
      .then(res => res.json())
      .then(project => {
        projectName = project.data.name;
        meta = project.meta ?? {};
        ready = true;
      })
      .catch(() => notifications.danger($LL.reviewCyclesLoadError()));
  });
</script>

<svelte:head>
  <title>{$LL.projectReviews()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="peerReviews"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  <div class="container mx-auto max-w-4xl px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
      <span class="text-gray-500 dark:text-gray-400">{$LL.projectReviews()}</span>
    </h1>
    {#if ready}
      <ReviewCycles
        {xfetch}
        {notifications}
        apiPrefix="/api/projects/{projectId}"
        scope="project"
        subscribed={meta.paid !== false}
        initialName={release}
      />
    {/if}
  </div>
</ProjectPageLayout>
