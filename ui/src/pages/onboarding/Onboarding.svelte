<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import OnboardingTemplates from '../../components/onboarding/OnboardingTemplates.svelte';
  import OnboardingInProgress from '../../components/onboarding/OnboardingInProgress.svelte';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import { onboardingLocation } from '../../components/onboarding/onboarding';
  import { loadRoadmapOwner, roadmapOwner, type RoadmapOwnerInfo } from '../../components/roadmap/roadmapScope';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { OnboardingTemplate } from '../../types/onboarding';

  // the onboarding checklists of a team (checklists in progress and the templates it can use), a department or an
  // organization (their templates)
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
  }

  let { xfetch, router, notifications, teamId, departmentId, organizationId }: Props = $props();

  const location = $derived(onboardingLocation({ teamId, departmentId, organizationId }));
  const owner = $derived(roadmapOwner({ teamId, departmentId, organizationId }));

  let info = $state<RoadmapOwnerInfo>({ name: '', canManage: false });
  let templates = $state<OnboardingTemplate[]>([]);
  let viewOnly = $state(false);
  let ready = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(owner.apiPrefix)
      .then(res => res.json())
      .then(result => {
        viewOnly = owner.kind === 'team' && result.data?.teamRole === 'VIEWER' && !validateUserIsAdmin($user);
      })
      .catch(() => {});
    loadRoadmapOwner(xfetch, owner, validateUserIsAdmin($user))
      .then(loaded => {
        info = loaded;
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.onboardingError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.onboarding()} {info.name} | {$LL.appName()}</title>
</svelte:head>

{#snippet content()}
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      <span class="uppercase">{$LL[owner.kind]()}</span>
      <ChevronRight class="inline-block h-8 w-8" />
      {info.name}
      <ChevronRight class="inline-block h-8 w-8" />
      <span class="text-gray-500 dark:text-gray-400">{$LL.onboarding()}</span>
    </h1>
    <p class="mb-6 max-w-3xl text-gray-700 dark:text-gray-300">{$LL.onboardingIntro()}</p>

    {#if ready}
      {#if viewOnly}
        <ViewOnlyNotice />
      {/if}
      <div class="space-y-8">
        {#if owner.kind === 'team'}
          <OnboardingInProgress
            {xfetch}
            {notifications}
            teamApi={owner.apiPrefix}
            {templates}
            canManage={info.canManage}
            canWrite={!viewOnly}
          />
        {/if}
        <OnboardingTemplates
          {xfetch}
          {notifications}
          api={location.api}
          scope={owner.kind as 'team' | 'department' | 'organization'}
          canManage={info.canManage && !viewOnly}
          onLoaded={loaded => (templates = loaded)}
        />
      </div>
    {/if}
  </div>
{/snippet}

{#if owner.kind === 'team'}
  <TeamPageLayout activePage="Onboarding" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="Onboarding" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout activePage="Onboarding" organizationId={organizationId ?? ''} departmentId={departmentId ?? ''}>
    {@render content()}
  </DepartmentPageLayout>
{/if}
