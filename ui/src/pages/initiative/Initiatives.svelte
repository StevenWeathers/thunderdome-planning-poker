<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import InitiativesList from '../../components/initiative/InitiativesList.svelte';
  import InitiativeDetail from '../../components/initiative/InitiativeDetail.svelte';
  import { initiativeOwner } from '../../components/initiative/initiativeScope';
  import { loadCatalogTeams, type CatalogTeam } from '../../components/catalog/catalogScope';
  import { loadRoadmapOwner, type RoadmapOwnerInfo } from '../../components/roadmap/roadmapScope';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { InitiativeDetail as InitiativeDetailType } from '../../types/initiative';

  // the initiatives of a team, a department or an organization: the one the route names. With an initiative ID the page
  // shows that initiative, otherwise the list, planning board and roadmap of them.
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
    initiativeId?: string;
  }

  let { xfetch, router, notifications, teamId, departmentId, organizationId, initiativeId }: Props = $props();

  const owner = $derived(initiativeOwner({ teamId, departmentId, organizationId }));

  let info = $state<RoadmapOwnerInfo>({ name: '', canManage: false });
  let teams = $state<CatalogTeam[]>([]);
  let initiative = $state<InitiativeDetailType | null>(null);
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
        notifications.danger($LL.initiativesError());
      });
  });
</script>

<svelte:head>
  <title>{initiative?.title ?? $LL.initiatives()} {info.name} | {$LL.appName()}</title>
</svelte:head>

{#snippet content()}
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      <span class="uppercase">{$LL[owner.kind]()}</span>
      <ChevronRight class="inline-block h-8 w-8" />
      {info.name}
      <ChevronRight class="inline-block h-8 w-8" />
      {#if initiativeId}
        <a class="hover:underline" href={owner.route}>{$LL.initiatives()}</a>
        <ChevronRight class="inline-block h-8 w-8" />
        {initiative?.title ?? ''}
      {:else}
        <span class="text-gray-500 dark:text-gray-400">{$LL.initiatives()}</span>
      {/if}
    </h1>

    {#if ready}
      {#if initiativeId}
        {#key initiativeId}
          <InitiativeDetail
            {xfetch}
            {notifications}
            apiPrefix={owner.apiPrefix}
            {initiativeId}
            {teams}
            canManage={info.canManage}
            onLoaded={found => (initiative = found)}
          />
        {/key}
      {:else}
        <InitiativesList {xfetch} {notifications} apiPrefix={owner.apiPrefix} canManage={info.canManage} />
      {/if}
    {/if}
  </div>
{/snippet}

{#if owner.kind === 'team'}
  <TeamPageLayout activePage="Initiatives" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="Initiatives" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout activePage="Initiatives" organizationId={organizationId ?? ''} departmentId={departmentId ?? ''}>
    {@render content()}
  </DepartmentPageLayout>
{/if}
