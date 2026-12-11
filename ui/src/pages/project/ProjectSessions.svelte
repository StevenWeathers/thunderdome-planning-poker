<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ProjectSessionList from '../../components/project/ProjectSessionList.svelte';
  import { loadSessionTeams, type SessionKind, type SessionProject } from '../../components/project/projectSessions';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta, ProjectTeam } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    kind: SessionKind;
  }

  let { xfetch, router, notifications, projectId, kind }: Props = $props();

  let project = $state<SessionProject & { name: string }>({ name: '' });
  let meta = $state<Partial<ProjectMeta>>({});
  let teams = $state<ProjectTeam[]>([]);
  let ready = $state(false);

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const viewOnly = $derived(meta.role === 'VIEWER');
  provideViewOnly(() => viewOnly);
  const isAdmin = $derived(meta.role?.toUpperCase() === 'ADMIN' || validateUserIsAdmin($user));
  const title = $derived({ poker: $LL.battles(), retros: $LL.retros(), storyboards: $LL.storyboards() }[kind]);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(projectPrefix)
      .then(res => res.json())
      .then(result => {
        project = result.data;
        meta = result.meta ?? {};
        ready = true;
        loadSessionTeams(xfetch, projectPrefix, project)
          .then(found => (teams = found))
          .catch(() => notifications.danger($LL.projectTeamsError()));
      })
      .catch(function () {
        notifications.danger($LL.projectGetError());
      });
  });
</script>

<svelte:head>
  <title>{title} {project.name} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage={kind} {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <nav class="mb-4 text-sm">
      <a
        class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
        href="{appRoutes.projects}/{projectId}">{project.name}</a
      >
    </nav>
    {#if viewOnly}
      <ViewOnlyNotice />
    {/if}

    {#if ready}
      <!-- the same page serves each kind, so the list starts over when moving between them -->
      {#key kind}
        <ProjectSessionList
          {kind}
          {projectId}
          {project}
          {teams}
          {viewOnly}
          {isAdmin}
          {xfetch}
          {notifications}
          {router}
        />
      {/key}
    {/if}
  </div>
</ProjectPageLayout>
