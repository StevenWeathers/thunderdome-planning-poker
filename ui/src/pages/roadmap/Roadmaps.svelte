<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import RoadmapsList from '../../components/roadmap/RoadmapsList.svelte';
  import RoadmapDetail from '../../components/roadmap/RoadmapDetail.svelte';
  import { loadRoadmapOwner, roadmapOwner, type RoadmapOwnerInfo } from '../../components/roadmap/roadmapScope';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Roadmap } from '../../types/roadmap';

  // the roadmaps of a project, a team, a department or an organization: the one the route names. With a roadmap ID
  // the page shows that roadmap, otherwise the list of them.
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId?: string;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
    roadmapId?: string;
  }

  let { xfetch, router, notifications, projectId, teamId, departmentId, organizationId, roadmapId }: Props = $props();

  const owner = $derived(roadmapOwner({ projectId, teamId, departmentId, organizationId }));

  let info = $state<RoadmapOwnerInfo>({ name: '', canManage: false });
  let roadmap = $state<Roadmap | null>(null);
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
        notifications.danger($LL.roadmapsError());
      });
  });
</script>

<svelte:head>
  <title>{roadmap?.name ?? $LL.roadmaps()} {info.name} | {$LL.appName()}</title>
</svelte:head>

{#snippet content()}
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      {#if owner.kind === 'project'}
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{info.name}</a>
      {:else}
        <span class="uppercase">{$LL[owner.kind]()}</span>
        <ChevronRight class="inline-block h-8 w-8" />
        {info.name}
      {/if}
      <ChevronRight class="inline-block h-8 w-8" />
      {#if roadmapId}
        <a class="hover:underline" href={owner.route}>{$LL.roadmaps()}</a>
        <ChevronRight class="inline-block h-8 w-8" />
        {roadmap?.name ?? ''}
      {:else}
        <span class="text-gray-500 dark:text-gray-400">{$LL.roadmaps()}</span>
      {/if}
    </h1>

    {#if ready}
      {#if roadmapId}
        {#key roadmapId}
          <RoadmapDetail
            {xfetch}
            {notifications}
            apiPrefix={owner.apiPrefix}
            {roadmapId}
            canManage={info.canManage}
            onLoaded={found => (roadmap = found)}
          />
        {/key}
      {:else}
        <RoadmapsList
          {xfetch}
          {notifications}
          apiPrefix={owner.apiPrefix}
          route={owner.route}
          canManage={info.canManage}
        />
      {/if}
    {/if}
  </div>
  <GuideLink slug="release-planning" label={$LL.releaseGuideLink()} />
{/snippet}

{#if owner.kind === 'project'}
  <ProjectPageLayout
    activePage="roadmaps"
    projectId={projectId ?? ''}
    canManage={info.canManage}
    disabledFeatures={info.disabledFeatures}
  >
    {@render content()}
  </ProjectPageLayout>
{:else if owner.kind === 'team'}
  <TeamPageLayout activePage="roadmaps" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="roadmaps" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout activePage="roadmaps" organizationId={organizationId ?? ''} departmentId={departmentId ?? ''}>
    {@render content()}
  </DepartmentPageLayout>
{/if}
