<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import RiskRegister from '../../components/risk/RiskRegister.svelte';
  import { loadRoadmapOwner, roadmapOwner, type RoadmapOwnerInfo } from '../../components/roadmap/roadmapScope';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  // the risk register of a project, a team, a department or an organization: the one the route names. With a risk ID
  // the page opens on that risk.
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId?: string;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
    riskId?: string;
  }

  let { xfetch, router, notifications, projectId, teamId, departmentId, organizationId, riskId }: Props = $props();

  const owner = $derived(roadmapOwner({ projectId, teamId, departmentId, organizationId }));

  let info = $state<RoadmapOwnerInfo>({ name: '', canManage: false });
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
        notifications.danger($LL.risksError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.risks()} {info.name} | {$LL.appName()}</title>
</svelte:head>

{#snippet content()}
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      {#if owner.kind === 'project'}
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{info.name}</a>
      {:else}
        <span class="uppercase">{$LL[owner.kind]()}</span>
        <ChevronRight class="inline-block h-8 w-8 rtl:rotate-180" />
        {info.name}
      {/if}
      <ChevronRight class="inline-block h-8 w-8 rtl:rotate-180" />
      <span class="text-gray-500 dark:text-gray-400">{$LL.risks()}</span>
    </h1>

    {#if ready}
      {#key owner.apiPrefix}
        <RiskRegister {xfetch} {notifications} apiPrefix={owner.apiPrefix} {riskId} />
      {/key}
    {/if}
  </div>
{/snippet}

{#if owner.kind === 'project'}
  <ProjectPageLayout
    activePage="risks"
    projectId={projectId ?? ''}
    canManage={info.canManage}
    disabledFeatures={info.disabledFeatures}
  >
    {@render content()}
  </ProjectPageLayout>
{:else if owner.kind === 'team'}
  <TeamPageLayout activePage="risks" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="risks" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout activePage="risks" organizationId={organizationId ?? ''} departmentId={departmentId ?? ''}>
    {@render content()}
  </DepartmentPageLayout>
{/if}
