<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import FeedbackPortalSettings from '../../components/feedback/FeedbackPortalSettings.svelte';
  import FeedbackModeration from '../../components/feedback/FeedbackModeration.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import { loadProjectItemContext } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { FeedbackPortalSettings as Portal } from '../../types/feedback';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let portal = $state<Portal | null>(null);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta } = context);
        return xfetch(`${projectPrefix}/feedback/portal`);
      })
      .then(res => res.json())
      .then(result => {
        portal = result.data;
      })
      .catch(() => {
        notifications.danger($LL.feedbackLoadError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.feedback()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="feedback"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  <div class="container mx-auto px-4 py-4 text-gray-800 md:py-6 lg:py-8 dark:text-gray-200">
    <h1 class="mb-4 min-w-0 break-words font-rajdhani text-3xl font-semibold dark:text-white">
      <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
      <span class="text-gray-500 dark:text-gray-400">{$LL.feedback()}</span>
    </h1>

    {#if AppConfig.SubscriptionsEnabled && meta.paid === false}
      <FeatureSubscribeBanner salesPitch={$LL.feedbackSubscribePitch()} />
    {/if}

    {#if portal}
      <FeedbackPortalSettings
        {xfetch}
        {notifications}
        {projectPrefix}
        {portal}
        onChange={updated => (portal = updated)}
      />
      <FeedbackModeration {xfetch} {notifications} {projectId} {projectPrefix} categories={portal.categories} />
    {/if}
  </div>
</ProjectPageLayout>
