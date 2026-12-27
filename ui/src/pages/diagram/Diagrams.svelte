<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import DiagramDetail from '../../components/diagram/DiagramDetail.svelte';
  import DiagramList from '../../components/diagram/DiagramList.svelte';
  import { diagramsRoute } from '../../components/diagram/diagramScope';
  import { loadRoadmapOwner, roadmapOwner, type RoadmapOwnerInfo } from '../../components/roadmap/roadmapScope';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';

  // the diagrams of a project, a team, a department or an organization: the one the route names. With a diagram ID the
  // page shows that diagram, otherwise the list of them.
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId?: string;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
    diagramId?: string;
  }

  let { xfetch, router, notifications, projectId, teamId, departmentId, organizationId, diagramId }: Props = $props();

  const owner = $derived(roadmapOwner({ projectId, teamId, departmentId, organizationId }));
  const route = $derived(diagramsRoute({ projectId, teamId, departmentId, organizationId }));

  let name = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let info = $state<RoadmapOwnerInfo>({ name: '', canManage: false });
  let ready = $state(false);

  // everyone in a team, department or organization draws its diagrams, while a project has viewers and can be archived
  const canEdit = $derived(owner.kind !== 'project' || (meta.role !== 'VIEWER' && !meta.archivedAt));
  const isAdmin = $derived(
    owner.kind === 'project' ? meta.role === 'ADMIN' || validateUserIsAdmin($user) : info.canManage,
  );

  async function load() {
    if (owner.kind === 'project') {
      const project = await (await xfetch(owner.apiPrefix)).json();
      meta = project.meta ?? {};
      name = project.data.name;
    } else {
      info = await loadRoadmapOwner(xfetch, owner, validateUserIsAdmin($user));
      name = info.name;
    }
    ready = true;
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    load().catch(() => notifications.danger($LL.diagramLoadError()));
  });
</script>

<svelte:head>
  {#if !diagramId}
    <title>{$LL.diagrams()} {name} | {$LL.appName()}</title>
  {/if}
</svelte:head>

{#snippet heading()}
  <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
    {#if owner.kind === 'project'}
      <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{name}</a>
    {:else}
      <span class="uppercase">{$LL[owner.kind]()}</span>
      <ChevronRight class="inline-block h-8 w-8 rtl:rotate-180" />
      {name}
      <ChevronRight class="inline-block h-8 w-8 rtl:rotate-180" />
    {/if}
    <span class="text-gray-500 dark:text-gray-400">{$LL.diagrams()}</span>
  </h1>
{/snippet}

{#snippet content()}
  {#if ready}
    {#if diagramId}
      {#key diagramId}
        <DiagramDetail
          {xfetch}
          {router}
          {notifications}
          apiPrefix={owner.apiPrefix}
          {route}
          {diagramId}
          {canEdit}
          {isAdmin}
          archived={!!meta.archivedAt}
        />
      {/key}
    {:else}
      <DiagramList {xfetch} {router} {notifications} apiPrefix={owner.apiPrefix} {route} {canEdit} {isAdmin} {heading} />
    {/if}
  {/if}
{/snippet}

{#if owner.kind === 'project'}
  <ProjectPageLayout
    activePage="diagrams"
    projectId={projectId ?? ''}
    canManage={meta.canManage}
    disabledFeatures={meta.disabledFeatures}
    archivedAt={meta.archivedAt}
    archivedByName={meta.archivedByName}
  >
    {@render content()}
  </ProjectPageLayout>
{:else if owner.kind === 'team'}
  <TeamPageLayout activePage="diagrams" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="diagrams" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout activePage="diagrams" organizationId={organizationId ?? ''} departmentId={departmentId ?? ''}>
    {@render content()}
  </DepartmentPageLayout>
{/if}
