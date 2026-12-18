<script lang="ts">
  import { featureEnabled } from '../../components/project/projectFeatures';
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes, AppConfig } from '../../config';
  import ProjectReviewPrompt from '../../components/reviewCycle/ProjectReviewPrompt.svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ProjectDetails from '../../components/project/ProjectDetails.svelte';
  import ProjectOverviewWork from '../../components/project/ProjectOverviewWork.svelte';
  import ProjectHealth from '../../components/project/ProjectHealth.svelte';
  import ProjectFavoriteButton from '../../components/project/ProjectFavoriteButton.svelte';
  import ProjectIntakeForms from '../../components/project/ProjectIntakeForms.svelte';
  import ProjectSessionList from '../../components/project/ProjectSessionList.svelte';
  import { loadSessionTeams, type SessionKind } from '../../components/project/projectSessions';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import LL from '../../i18n/i18n-svelte';
  import ProjectKeyTag from '../../components/global/ProjectKeyTag.svelte';
  import { logoSrc } from '../../components/global/entityColor';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta, ProjectTeam } from '../../types/project';

  const { FeaturePoker, FeatureRetro, FeatureStoryboard } = AppConfig;
  const kinds: SessionKind[] = [
    ...(FeaturePoker ? (['poker'] as const) : []),
    ...(FeatureRetro ? (['retros'] as const) : []),
    ...(FeatureStoryboard ? (['storyboards'] as const) : []),
  ];

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  let project = $state({
    name: '',
    description: '',
    organizationId: '',
    departmentId: '',
    teamId: '',
  });
  let meta = $state<Partial<ProjectMeta>>({});
  let teams = $state<ProjectTeam[]>([]);
  let ready = $state(false);

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const viewOnly = $derived(meta.role === 'VIEWER');
  provideViewOnly(() => viewOnly);
  const isAdmin = $derived(meta.role?.toUpperCase() === 'ADMIN' || validateUserIsAdmin($user));

  function getProject() {
    xfetch(projectPrefix)
      .then(res => res.json())
      .then(result => {
        project = { ...project, ...result.data };
        meta = result.meta ?? {};
        ready = true;
        loadSessionTeams(xfetch, projectPrefix, project)
          .then(found => (teams = found))
          .catch(() => notifications.danger($LL.projectTeamsError()));
      })
      .catch(function () {
        notifications.danger($LL.projectGetError());
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    getProject();
  });
</script>

<svelte:head>
  <title>{$LL.project()} {project.name} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="project" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-2 text-3xl font-semibold font-rajdhani dark:text-white break-words" data-testid="project-title">
      {$LL.project()}
      <ProjectKeyTag projectKey={project.projectKey} color={project.color} logo={logoSrc(`/api/projects/${projectId}`, project.logoVersion)} class="align-middle text-base" testid="project-title-key" />
      {project.name}
      {#if ready}
        <ProjectFavoriteButton {xfetch} {notifications} {projectId} projectName={project.name} />
      {/if}
    </h1>
    <ProjectDetails {meta} description={project.description} />
    {#if viewOnly}
      <ViewOnlyNotice />
    {/if}

    {#if ready}
      {#if meta.archivedAt && (meta.canManage || isAdmin) && featureEnabled(meta.disabledFeatures, 'reviews')}
        <ProjectReviewPrompt {xfetch} {projectId} />
      {/if}
      <ProjectHealth {projectId} {xfetch} {notifications} canManage={(meta.canManage || isAdmin) && !meta.archivedAt} />
      <ProjectOverviewWork {projectId} {xfetch} {notifications} />
      {#if meta.paid !== false}
        <ProjectIntakeForms {projectId} {xfetch} {notifications} />
      {/if}

      {#each kinds.filter(kind => featureEnabled(meta.disabledFeatures, kind)) as kind (kind)}
        <ProjectSessionList
          {kind}
          {projectId}
          {project}
          {teams}
          {viewOnly}
          {isAdmin}
          preview
          {xfetch}
          {notifications}
          {router}
        />
      {/each}
    {/if}
  </div>
</ProjectPageLayout>
