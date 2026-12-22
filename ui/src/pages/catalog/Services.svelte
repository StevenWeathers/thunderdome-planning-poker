<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import ServicesList from '../../components/catalog/ServicesList.svelte';
  import ServiceDetail from '../../components/catalog/ServiceDetail.svelte';
  import ProjectServices from '../../components/catalog/ProjectServices.svelte';
  import { catalogOwner, loadCatalogTeams, type CatalogTeam } from '../../components/catalog/catalogScope';
  import { loadRoadmapOwner, type RoadmapOwnerInfo } from '../../components/roadmap/roadmapScope';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CatalogServiceDetail } from '../../types/catalog';

  // the services of a team, a department or an organization: the one the route names, and the services a project
  // works on. With a service ID the page shows that service, otherwise the list of them.
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId?: string;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
    serviceId?: string;
  }

  let { xfetch, router, notifications, projectId, teamId, departmentId, organizationId, serviceId }: Props = $props();

  const owner = $derived(catalogOwner({ projectId, teamId, departmentId, organizationId }));

  let info = $state<RoadmapOwnerInfo>({ name: '', canManage: false });
  let teams = $state<CatalogTeam[]>([]);
  let service = $state<CatalogServiceDetail | null>(null);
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
        notifications.danger($LL.servicesError());
      });
  });
</script>

<svelte:head>
  <title>{service?.name ?? $LL.services()} {info.name} | {$LL.appName()}</title>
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
      {#if serviceId}
        <a class="hover:underline" href={owner.route}>{$LL.services()}</a>
        <ChevronRight class="inline-block h-8 w-8" />
        {service?.name ?? ''}
      {:else}
        <span class="text-gray-500 dark:text-gray-400">{$LL.services()}</span>
      {/if}
    </h1>

    {#if ready}
      {#if owner.kind === 'project'}
        <ProjectServices {xfetch} {notifications} projectId={projectId ?? ''} />
      {:else if serviceId}
        {#key serviceId}
          <ServiceDetail
            {xfetch}
            {notifications}
            apiPrefix={owner.apiPrefix}
            route={owner.route}
            {serviceId}
            {teams}
            canManage={info.canManage}
            onLoaded={found => (service = found)}
          />
        {/key}
      {:else}
        <ServicesList
          {xfetch}
          {notifications}
          apiPrefix={owner.apiPrefix}
          route={owner.route}
          {teams}
          canManage={info.canManage}
        />
      {/if}
    {/if}
  </div>
  <GuideLink slug="service-ownership" label={$LL.serviceOwnershipGuideLink()} />
{/snippet}

{#if owner.kind === 'project'}
  <ProjectPageLayout
    activePage="services"
    projectId={projectId ?? ''}
    canManage={info.canManage}
    disabledFeatures={info.disabledFeatures}
  >
    {@render content()}
  </ProjectPageLayout>
{:else if owner.kind === 'team'}
  <TeamPageLayout activePage="services" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="services" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout activePage="services" organizationId={organizationId ?? ''} departmentId={departmentId ?? ''}>
    {@render content()}
  </DepartmentPageLayout>
{/if}
