<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import SketchboardDetail from '../../components/sketchboard/SketchboardDetail.svelte';
  import SketchboardList from '../../components/sketchboard/SketchboardList.svelte';
  import { loadRoadmapOwner, roadmapOwner, type RoadmapOwnerInfo } from '../../components/roadmap/roadmapScope';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sketchboard } from '../../types/sketchboard';

  // the sketchboards of a project, a team, a department or an organization: the one the route names. With a sketchboard
  // ID the page shows that sketchboard, otherwise the list of them.
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId?: string;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
    sketchboardId?: string;
  }

  let { xfetch, router, notifications, projectId, teamId, departmentId, organizationId, sketchboardId }: Props =
    $props();

  const owner = $derived.by(() => {
    const found = roadmapOwner({ projectId, teamId, departmentId, organizationId });
    return { ...found, route: found.route.replace(/\/roadmaps$/, '/sketchboards') };
  });

  let info = $state<RoadmapOwnerInfo>({ name: '', canManage: false });
  let sketchboard = $state.raw<Sketchboard>();
  let ready = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadRoadmapOwner(xfetch, owner, validateUserIsAdmin($user))
      .then(loaded => {
        info = loaded;
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.sketchboardsError());
      });
  });
</script>

<svelte:head>
  <title>{(sketchboardId && sketchboard?.name) || $LL.sketchboards()} {info.name} | {$LL.appName()}</title>
</svelte:head>

{#snippet heading()}
  <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      {#if owner.kind === 'project'}
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{info.name}</a>
      {:else}
        <span class="uppercase">{$LL[owner.kind]()}</span>
        <ChevronRight class="inline-block h-8 w-8 rtl:rotate-180" />
        {info.name}
      {/if}
      <ChevronRight class="inline-block h-8 w-8 rtl:rotate-180" />
      {#if sketchboardId}
        <a class="hover:underline" href={owner.route}>{$LL.sketchboards()}</a>
        <ChevronRight class="inline-block h-8 w-8 rtl:rotate-180" />
        {sketchboard?.name ?? ''}
      {:else}
        <span class="text-gray-500 dark:text-gray-400">{$LL.sketchboards()}</span>
      {/if}
    </h1>
{/snippet}

{#snippet content()}
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    {#if sketchboardId}
      <div class="mb-4">{@render heading()}</div>
    {/if}

    {#if ready}
      {#if sketchboardId}
        {#key sketchboardId}
          <SketchboardDetail
            {xfetch}
            {notifications}
            apiPrefix={owner.apiPrefix}
            {sketchboardId}
            readOnly={info.readOnly}
            canManage={info.canManage}
            onLoaded={found => (sketchboard = found)}
          />
        {/key}
      {:else}
        <SketchboardList
          {xfetch}
          {router}
          {notifications}
          apiPrefix={owner.apiPrefix}
          route={owner.route}
          readOnly={info.readOnly}
          canManage={info.canManage}
          {heading}
        />
      {/if}
    {/if}
  </div>
{/snippet}

{#if owner.kind === 'project'}
  <ProjectPageLayout
    activePage="sketchboards"
    projectId={projectId ?? ''}
    canManage={info.canManage}
    disabledFeatures={info.disabledFeatures}
  >
    {@render content()}
  </ProjectPageLayout>
{:else if owner.kind === 'team'}
  <TeamPageLayout activePage="sketchboards" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="sketchboards" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout
    activePage="sketchboards"
    organizationId={organizationId ?? ''}
    departmentId={departmentId ?? ''}
  >
    {@render content()}
  </DepartmentPageLayout>
{/if}
