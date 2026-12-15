<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import DigestView from '../../components/team/DigestView.svelte';
  import DigestChoice from '../../components/team/DigestChoice.svelte';
  import DigestSchedule from '../../components/team/DigestSchedule.svelte';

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

  let team = $state({ id: '', name: '' });
  let organizationRole = $state('');
  let departmentRole = $state('');
  let teamRole = $state('');
  let loaded = $state(false);
  const isAdmin = $derived(organizationRole === 'ADMIN' || departmentRole === 'ADMIN' || teamRole === 'ADMIN');

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(teamPrefix)
      .then(res => res.json())
      .then(function (result) {
        team = result.data.team;
        teamRole = result.data.teamRole;
        departmentRole = result.data.departmentRole ?? '';
        organizationRole = result.data.organizationRole ?? '';
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.teamGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.digest()} {team.name} | {$LL.appName()}</title>
</svelte:head>

<TeamPageLayout activePage="Digest" {teamId} {organizationId} {departmentId}>
  <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.team()}</span>
    <ChevronRight class="w-8 h-8 inline-block" />
    {team.name}
    <ChevronRight class="w-8 h-8 inline-block" />
    {$LL.digest()}
  </h1>

  {#if loaded}
    <DigestView {xfetch} {notifications} apiPrefix={teamPrefix} />
    {#if AppConfig.TeamDigests}
      <DigestChoice {xfetch} {notifications} apiPrefix={teamPrefix} />
      {#if isAdmin}
        <DigestSchedule {xfetch} {notifications} apiPrefix={teamPrefix} />
      {/if}
    {/if}
  {/if}
</TeamPageLayout>
