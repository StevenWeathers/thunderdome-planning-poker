<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import Wiki from '../../components/wiki/Wiki.svelte';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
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
    pageId?: string;
  }

  let { xfetch, router, notifications, projectId, pageId }: Props = $props();

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta> | null>(null);

  const isAdmin = $derived(meta?.role === 'ADMIN' || validateUserIsAdmin($user));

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
      })
      .catch(() => notifications.danger($LL.wikiLoadError()));
  });
</script>

<svelte:head>
  <title>{$LL.wiki()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="wiki"
  {projectId}
  canManage={meta?.canManage}
  disabledFeatures={meta?.disabledFeatures}
  archivedAt={meta?.archivedAt}
  archivedByName={meta?.archivedByName}
>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <h1 class="mb-4 min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
      <span class="text-gray-500 dark:text-gray-400">{$LL.wiki()}</span>
    </h1>
    {#if meta}
      <Wiki
        apiPrefix="/api/projects/{projectId}"
        basePath="{appRoutes.projects}/{projectId}/wiki"
        {pageId}
        canWrite={meta.role !== 'VIEWER' && !meta.archivedAt}
        {isAdmin}
        {router}
        {xfetch}
        {notifications}
      />
    {/if}
    <GuideLink slug="decision-records" label={$LL.decisionRecordsGuideLink()} />
  </div>
</ProjectPageLayout>
