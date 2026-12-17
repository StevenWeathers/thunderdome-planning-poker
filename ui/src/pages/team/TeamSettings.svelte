<script lang="ts">
  import { onMount } from 'svelte';

  import { ChevronRight } from '@lucide/svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import CreateTeam from '../../components/team/CreateTeam.svelte';
  import ScopeSettings from '../../components/settings/ScopeSettings.svelte';
  import ScopeFeatures from '../../components/settings/ScopeFeatures.svelte';
  import LogoUpload from '../../components/global/LogoUpload.svelte';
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

  let team = $state({ id: '', name: '', color: 'gray', logoVersion: 0, subscribed: false });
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

  let showDeleteTeam = $state(false);

  function toggleDeleteTeam() {
    showDeleteTeam = !showDeleteTeam;
  }

  function handleDeleteTeam() {
    xfetch(teamPrefix, { method: 'DELETE' })
      .then(function () {
        toggleDeleteTeam();
        notifications.success($LL.teamDeleteSuccess());
        router.route(appRoutes.teams);
      })
      .catch(function () {
        notifications.danger($LL.teamDeleteError());
      });
  }

  let showTeamUpdate = $state(false);

  function toggleUpdateTeam() {
    showTeamUpdate = !showTeamUpdate;
  }

  function updateTeamHandler(name: string, color: string) {
    xfetch(teamPrefix, { method: 'PUT', body: { name, color } })
      .then(res => res.json())
      .then(function () {
        toggleUpdateTeam();
        getTeam();
        notifications.success($LL.teamUpdateSuccess());
      })
      .catch(function () {
        notifications.danger($LL.teamUpdateError());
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
  <div class="flex mb-6 lg:mb-8">
    <div class="flex-1">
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
    {#if isAdmin}
      <div class="flex-1 text-right">
        <HollowButton onClick={toggleUpdateTeam} testid="team-edit">{$LL.edit()}</HollowButton>
      </div>
    {/if}
  </div>

  {#if showTeamUpdate}
    <CreateTeam teamName={team.name} color={team.color} toggleCreate={toggleUpdateTeam} handleCreate={updateTeamHandler} />
  {/if}

    <LogoUpload
      {xfetch}
      {notifications}
      apiPath={teamPrefix}
      name={team.name}
      color={team.color}
      bind:logoVersion={team.logoVersion}
      canEdit={isAdmin}
      subscribed={team.subscribed || organization.subscribed}
    />

  <ScopeFeatures {xfetch} {notifications} apiPrefix={teamPrefix} {isAdmin} />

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

  <!-- a team of an organization is deleted from the organization's teams -->
  {#if isAdmin && !organizationId && !departmentId}
    <div class="w-full text-center mt-8">
      <HollowButton onClick={toggleDeleteTeam} color="red" testid="team-delete">
        {$LL.deleteTeam()}
      </HollowButton>
    </div>
  {/if}

  {#if showDeleteTeam}
    <DeleteConfirmation
      toggleDelete={toggleDeleteTeam}
      handleDelete={handleDeleteTeam}
      confirmText={$LL.deleteTeamConfirmText()}
      confirmBtnText={$LL.deleteTeam()}
    />
  {/if}
</TeamPageLayout>
