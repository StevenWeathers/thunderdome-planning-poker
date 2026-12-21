<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import WorkingAgreement from '../../components/team/WorkingAgreement.svelte';
  import { agreementLocation } from '../../components/team/agreement';
  import { roadmapOwner } from '../../components/roadmap/roadmapScope';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId?: string;
    departmentId?: string;
    teamId: string;
  }

  let { xfetch, router, notifications, organizationId, departmentId, teamId }: Props = $props();

  const ids = $derived({ organizationId, departmentId, teamId });

  let team = $state({ id: '', name: '' });
  let isAdmin = $state(false);
  let viewOnly = $state(false);
  let loaded = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(roadmapOwner(ids).apiPrefix)
      .then(res => res.json())
      .then(function (result) {
        const { teamRole, departmentRole, organizationRole } = result.data;
        isAdmin = [teamRole, departmentRole, organizationRole].includes('ADMIN') || validateUserIsAdmin($user);
        viewOnly = !isAdmin && teamRole === 'VIEWER';
        team = result.data.team;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.teamGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.workingAgreement()} {team.name} | {$LL.appName()}</title>
</svelte:head>

<TeamPageLayout activePage="agreement" {teamId} {organizationId} {departmentId}>
  <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.team()}</span>
    <ChevronRight class="w-8 h-8 inline-block" />
    {team.name}
    <ChevronRight class="w-8 h-8 inline-block" />
    {$LL.workingAgreement()}
  </h1>

  {#if viewOnly}
    <ViewOnlyNotice />
  {/if}

  {#if loaded}
    <WorkingAgreement
      {xfetch}
      {notifications}
      api={agreementLocation(ids).api}
      canWrite={!viewOnly}
      canManage={isAdmin}
    />
  {/if}
  <GuideLink slug="team-agreements" label={$LL.agreementsGuideLink()} />
</TeamPageLayout>
