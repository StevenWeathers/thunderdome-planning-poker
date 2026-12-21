<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import Workload from '../../components/project/Workload.svelte';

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

  const orgPrefix = $derived(
    departmentId
      ? `/api/organizations/${organizationId}/departments/${departmentId}`
      : `/api/organizations/${organizationId}`,
  );
  const teamPrefix = $derived(organizationId ? `${orgPrefix}/teams/${teamId}` : `/api/teams/${teamId}`);

  let team = $state({ id: '', name: '', subscribed: false });
  let organization = $state({ subscribed: false });
  let loaded = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(teamPrefix)
      .then(res => res.json())
      .then(function (result) {
        const { teamRole, departmentRole, organizationRole } = result.data;
        const isAdmin = [teamRole, departmentRole, organizationRole].includes('ADMIN');
        if (!isAdmin && !validateUserIsAdmin($user)) {
          router.route(`${appRoutes.team}/${teamId}/projects`);
          return;
        }
        team = result.data.team;
        organization = result.data.organization ?? { subscribed: false };
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.teamGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.workload()} {team.name} | {$LL.appName()}</title>
</svelte:head>

<TeamPageLayout activePage="projects" {teamId} {organizationId} {departmentId}>
  <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.team()}</span>
    <ChevronRight class="w-8 h-8 inline-block" />
    {team.name}
    <ChevronRight class="w-8 h-8 inline-block" />
    {$LL.workload()}
  </h1>

  {#if loaded}
    <Workload {xfetch} {notifications} apiPrefix={teamPrefix} subscribed={team.subscribed || organization.subscribed} />
  {/if}
  <GuideLink slug="capacity-planning" label={$LL.capacityGuideLink()} />
</TeamPageLayout>
