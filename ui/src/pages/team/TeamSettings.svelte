<script lang="ts">
  import { onMount } from 'svelte';

  import { ChevronRight } from '@lucide/svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import ScopeSettings from '../../components/settings/ScopeSettings.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: any;
    departmentId: any;
    teamId: any;
  }

  let { xfetch, router, notifications, organizationId, departmentId, teamId }: Props = $props();

  let team = $state({ id: '', name: '', subscribed: false });
  let organization = $state({ id: '', name: '', subscribed: false });
  let department = $state({ id: '', name: '' });

  let organizationRole = $state('');
  let departmentRole = $state('');
  let teamRole = $state('');
  const isAdmin = $derived(organizationRole === 'ADMIN' || departmentRole === 'ADMIN' || teamRole === 'ADMIN');

  const apiPrefix = '/api';
  const orgPrefix = $derived(
    departmentId
      ? `${apiPrefix}/organizations/${organizationId}/departments/${departmentId}`
      : `${apiPrefix}/organizations/${organizationId}`,
  );
  const teamPrefix = $derived(organizationId ? `${orgPrefix}/teams/${teamId}` : `${apiPrefix}/teams/${teamId}`);

  function getTeam() {
    xfetch(teamPrefix)
      .then(res => res.json())
      .then(function (result) {
        team = result.data.team;
        teamRole = result.data.teamRole;

        if (departmentId) {
          department = result.data.department;
          departmentRole = result.data.departmentRole;
        }
        if (organizationId) {
          organization = result.data.organization;
          organizationRole = result.data.organizationRole;
        }
      })
      .catch(function () {
        notifications.danger($LL.teamGetError());
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    getTeam();
  });
</script>

<svelte:head>
  <title>{$LL.settings()} {team.name} | {$LL.appName()}</title>
</svelte:head>

<TeamPageLayout activePage="settings" {teamId} {organizationId} {departmentId}>
  <div class="mb-6 lg:mb-8">
    <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">
      <span class="uppercase">{$LL.team()}</span>
      <ChevronRight class="w-8 h-8 inline-block" />
      {team.name}
      <ChevronRight class="w-8 h-8 inline-block" />
      {$LL.settings()}
    </h1>

    {#if organizationId}
      <div class="text-xl font-semibold font-rajdhani dark:text-white">
        <span class="uppercase">{$LL.organization()}</span>
        <ChevronRight class="inline-block" />
        <a
          class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
          href="{appRoutes.organization}/{organization.id}"
        >
          {organization.name}
        </a>
        {#if departmentId}
          &nbsp;
          <ChevronRight class="inline-block" />
          <span class="uppercase">{$LL.department()}</span>
          <ChevronRight class="inline-block" />
          <a
            class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href="{appRoutes.organization}/{organization.id}/department/{department.id}"
          >
            {department.name}
          </a>
        {/if}
      </div>
    {/if}
  </div>

  <ScopeSettings
    {xfetch}
    {notifications}
    scope="team"
    {isAdmin}
    subscribed={team.subscribed || organization.subscribed}
    apiPrefix={teamPrefix}
    settingsPrefix="{apiPrefix}/teams/{teamId}"
    {organizationId}
    {departmentId}
    {teamId}
  />
</TeamPageLayout>
