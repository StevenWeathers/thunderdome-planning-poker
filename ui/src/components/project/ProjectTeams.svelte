<script lang="ts">
  import { onMount } from 'svelte';
  import EntityTile from '../global/EntityTile.svelte';
  import { logoSrc } from '../global/entityColor';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ProjectTeam } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    isAdmin?: boolean;
  }

  let { xfetch, notifications, projectPrefix, isAdmin = false }: Props = $props();

  let teams = $state<ProjectTeam[]>([]);
  let available = $state<ProjectTeam[]>([]);
  let showAdd = $state(false);
  let removeTeamId = $state('');

  const teamLabel = (team: ProjectTeam) =>
    team.departmentName ? `${team.departmentName} / ${team.name}` : team.name;

  const fail = () => notifications.danger($LL.projectTeamsError());

  function getTeams() {
    xfetch(`${projectPrefix}/teams`)
      .then(res => res.json())
      .then(function (result) {
        teams = result.data;
      })
      .catch(fail);
  }

  function openAdd() {
    xfetch(`${projectPrefix}/available-teams`)
      .then(res => res.json())
      .then(function (result) {
        available = result.data;
        showAdd = true;
      })
      .catch(fail);
  }

  function addTeam(teamId: string) {
    xfetch(`${projectPrefix}/teams/${teamId}`, { method: 'POST' })
      .then(function () {
        available = available.filter(team => team.id !== teamId);
        getTeams();
      })
      .catch(fail);
  }

  function removeTeam() {
    xfetch(`${projectPrefix}/teams/${removeTeamId}`, { method: 'DELETE' })
      .then(function () {
        removeTeamId = '';
        getTeams();
      })
      .catch(fail);
  }

  onMount(getTeams);
</script>

<div class="w-full mb-6 lg:mb-8" data-testid="project-teams">
  <div class="flex items-center justify-between gap-4 mb-4">
    <h2 class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.teams()}</h2>
    {#if isAdmin}
      <SolidButton onClick={openAdd} testid="project-team-add">{$LL.projectTeamAdd()}</SolidButton>
    {/if}
  </div>

  {#if teams.length === 0}
    <p class="text-gray-600 dark:text-gray-400">{$LL.projectNoTeams()}</p>
  {/if}
  <ul class="flex flex-col gap-2">
    {#each teams as team (team.id)}
      <li class="flex items-center justify-between gap-4 rounded-lg bg-white dark:bg-gray-800 shadow p-3">
        <div class="flex min-w-0 items-center gap-3">
          <EntityTile name={team.name} color={team.color} logo={logoSrc(`/api/teams/${team.id}`, team.logoVersion)} size="xl" />
        <span class="min-w-0 break-words font-semibold dark:text-white" data-testid="project-team-name">
          {teamLabel(team)}
        </span>
        </div>
        {#if isAdmin}
          <HollowButton color="red" onClick={() => (removeTeamId = team.id)}>{$LL.remove()}</HollowButton>
        {/if}
      </li>
    {/each}
  </ul>
</div>

{#if showAdd}
  <Modal closeModal={() => (showAdd = false)} ariaLabel={$LL.projectTeamAdd()}>
    <h2 class="text-2xl font-semibold font-rajdhani mb-4 dark:text-white">{$LL.projectTeamAdd()}</h2>
    {#if available.length === 0}
      <p class="text-gray-600 dark:text-gray-400">{$LL.projectNoTeamsToAdd()}</p>
    {/if}
    <ul class="max-h-96 overflow-y-auto divide-y divide-gray-200 dark:divide-gray-700">
      {#each available as team (team.id)}
        <li class="flex items-center justify-between gap-4 py-2">
          <span class="min-w-0 break-words dark:text-white">{teamLabel(team)}</span>
          <HollowButton onClick={() => addTeam(team.id)}>{$LL.projectAddSession()}</HollowButton>
        </li>
      {/each}
    </ul>
  </Modal>
{/if}

{#if removeTeamId}
  <DeleteConfirmation
    toggleDelete={() => (removeTeamId = '')}
    handleDelete={removeTeam}
    permanent={false}
    confirmText={$LL.projectTeamRemoveConfirm()}
    confirmBtnText={$LL.projectTeamRemove()}
  />
{/if}
