<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import ObjectivesList from '../../components/objective/ObjectivesList.svelte';
  import ObjectiveDetail from '../../components/objective/ObjectiveDetail.svelte';
  import { objectiveOwner } from '../../components/objective/objectiveScope';
  import { loadCatalogTeams, type CatalogTeam } from '../../components/catalog/catalogScope';
  import { loadRoadmapOwner, type RoadmapOwnerInfo } from '../../components/roadmap/roadmapScope';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ObjectiveDetail as ObjectiveDetailType } from '../../types/objective';

  // the objectives of a team, a department or an organization: the one the route names. With an objective ID the page
  // shows that objective, otherwise the tree of them.
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
    objectiveId?: string;
  }

  let { xfetch, router, notifications, teamId, departmentId, organizationId, objectiveId }: Props = $props();

  const owner = $derived(objectiveOwner({ teamId, departmentId, organizationId }));

  let info = $state<RoadmapOwnerInfo>({ name: '', canManage: false });
  let teams = $state<CatalogTeam[]>([]);
  let objective = $state<ObjectiveDetailType | null>(null);
  let ready = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadRoadmapOwner(xfetch, owner, validateUserIsAdmin($user))
      .then(async loaded => {
        info = loaded;
        teams = await loadCatalogTeams(xfetch, owner, teamId ? { id: teamId, name: loaded.name } : undefined);
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.objectivesError());
      });
  });
</script>

<svelte:head>
  <title>{objective?.title ?? $LL.objectives()} {info.name} | {$LL.appName()}</title>
</svelte:head>

{#snippet content()}
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      <span class="uppercase">{$LL[owner.kind]()}</span>
      <ChevronRight class="inline-block h-8 w-8" />
      {info.name}
      <ChevronRight class="inline-block h-8 w-8" />
      {#if objectiveId}
        <a class="hover:underline" href={owner.route}>{$LL.objectives()}</a>
        <ChevronRight class="inline-block h-8 w-8" />
        {objective?.title ?? ''}
      {:else}
        <span class="text-gray-500 dark:text-gray-400">{$LL.objectives()}</span>
      {/if}
    </h1>

    {#if ready}
      {#if objectiveId}
        {#key objectiveId}
          <ObjectiveDetail
            {xfetch}
            {notifications}
            apiPrefix={owner.apiPrefix}
            {objectiveId}
            canManage={info.canManage}
            onLoaded={found => (objective = found)}
          />
        {/key}
      {:else}
        <ObjectivesList {xfetch} {notifications} apiPrefix={owner.apiPrefix} {teams} canManage={info.canManage} />
      {/if}
    {/if}
  </div>
  <GuideLink slug="objectives-and-key-results" label={$LL.objectivesGuideLink()} />
{/snippet}

{#if owner.kind === 'team'}
  <TeamPageLayout activePage="Objectives" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="Objectives" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout activePage="Objectives" organizationId={organizationId ?? ''} departmentId={departmentId ?? ''}>
    {@render content()}
  </DepartmentPageLayout>
{/if}
