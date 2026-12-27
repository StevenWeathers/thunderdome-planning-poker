<script lang="ts">
  import { onMount } from 'svelte';
  import { Crown, Lock } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import GenerateCodeButton from '../forms/GenerateCodeButton.svelte';
  import ItemSources from './ItemSources.svelte';
  import { itemsToAdd } from './addItems';
  import { AppConfig, appRoutes } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sprint } from '../../types/sprint';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    router: any;
    /** the team the review is for unless another is picked: the team whose page this is */
    teamId?: string;
  }

  let { xfetch, notifications, router, teamId = '' }: Props = $props();

  let name = $state('');
  let selectedTeam = $state('');
  let joinCode = $state('');
  let facilitatorCode = $state('');
  let typed = $state('');
  let workItemIds = $state<string[]>([]);
  let teams = $state<{ id: string; name: string; role?: string }[]>([]);
  let projects = $state<{ id: string; name: string }[]>([]);
  let projectId = $state('');
  let sprints = $state<Sprint[]>([]);
  let sprintId = $state('');

  const projectsOn = $derived(AppConfig.FeatureProject && $user.rank !== 'GUEST');

  function getSprints() {
    sprintId = '';
    sprints = [];
    const chosen = projectId;
    if (!chosen) {
      return;
    }
    xfetch(`/api/projects/${chosen}/sprints`)
      .then(res => res.json())
      .then(result => {
        if (chosen === projectId) {
          // only a started sprint has finished items to show
          sprints = (result.data ?? []).filter((sprint: Sprint) => sprint.state !== 'planned');
        }
      })
      .catch(() => notifications.danger($LL.sprintReviewGetError()));
  }

  function create(e: Event) {
    e.preventDefault();
    const team = selectedTeam;
    const endpoint = team ? `/api/teams/${team}/users/${$user.id}/sprint-reviews` : `/api/users/${$user.id}/sprint-reviews`;

    xfetch(endpoint, {
      body: {
        name,
        joinCode,
        facilitatorCode,
        sprintId,
        // listed on the project's page whether or not a sprint was picked
        projectIds: projectId ? [projectId] : [],
        ...itemsToAdd(typed, workItemIds),
      },
    })
      .then(res => res.json())
      .then(({ data }) => router.route(`${appRoutes.sprintReview}/${data.id}`))
      .catch(() => notifications.danger($LL.sprintReviewCreateError()));
  }

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.register);
      return;
    }
    if ($user.rank !== 'GUEST') {
      xfetch(`/api/users/${$user.id}/teams?limit=100`)
        .then(res => res.json())
        .then(result => {
          // sessions can't be added to a team that is only viewed
          teams = (result.data ?? []).filter((team: { role?: string }) => team.role !== 'VIEWER');
          if (teamId && teams.some(team => team.id === teamId)) {
            selectedTeam = teamId;
          }
        })
        .catch(() => notifications.danger($LL.getTeamsError()));
    }
    if (AppConfig.FeatureProject && $user.rank !== 'GUEST') {
      xfetch(`/api/users/${$user.id}/projects?limit=100`)
        .then(res => res.json())
        .then(result => {
          projects = result.data ?? [];
        })
        .catch(() => notifications.danger($LL.myProjectsError()));
    }
  });

  const labelClass = 'mb-2 block text-sm font-bold text-gray-700 dark:text-gray-400';
</script>

<form onsubmit={create} name="createSprintReview" class="space-y-4">
  <div>
    <label class={labelClass} for="sprintReviewName">{$LL.sprintReviewName()}</label>
    <TextInput id="sprintReviewName" name="sprintReviewName" bind:value={name} maxlength="256" required />
  </div>

  {#if $user.rank !== 'GUEST'}
    <div>
      <label class={labelClass} for="sprintReviewTeam">
        {$LL.associateTeam()}
        {#if !AppConfig.RequireTeams}{$LL.optional()}{/if}
      </label>
      <SelectInput bind:value={selectedTeam} id="sprintReviewTeam" name="sprintReviewTeam">
        <option value="" disabled={AppConfig.RequireTeams}>{$LL.selectTeam()}</option>
        {#each teams as team (team.id)}
          <option value={team.id}>{team.name}</option>
        {/each}
      </SelectInput>
    </div>
  {/if}

  {#if projectsOn && projects.length}
    <div>
      <label class={labelClass} for="sprintReviewProject">{$LL.project()} {$LL.optional()}</label>
      <SelectInput bind:value={projectId} onchange={getSprints} id="sprintReviewProject" name="sprintReviewProject">
        <option value="">{$LL.selectProject()}</option>
        {#each projects as project (project.id)}
          <option value={project.id}>{project.name}</option>
        {/each}
      </SelectInput>
    </div>
    {#if projectId}
      <div>
        <label class={labelClass} for="sprintReviewSprint">{$LL.sprintReviewSprint()}</label>
        <SelectInput bind:value={sprintId} id="sprintReviewSprint" name="sprintReviewSprint">
          <option value="">{$LL.sprintReviewNoSprint()}</option>
          {#each sprints as sprint (sprint.id)}
            <option value={sprint.id}>{sprint.name}</option>
          {/each}
        </SelectInput>
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.sprintReviewSprintHelp()}</p>
      </div>
    {/if}
  {/if}

  <ItemSources {xfetch} {notifications} bind:typed bind:selected={workItemIds} workItems={projectsOn} />

  <div>
    <label class={labelClass} for="sprintReviewJoinCode" id="sprintReviewJoinCodeLabel">
      {$LL.joinCodeLabelOptional()}
    </label>
    <TextInput id="sprintReviewJoinCode" name="joinCode" bind:value={joinCode} icon={Lock} />
    <GenerateCodeButton describedBy="sprintReviewJoinCodeLabel" onGenerate={code => (joinCode = code)} />
  </div>

  <div>
    <label class={labelClass} for="sprintReviewFacilitatorCode" id="sprintReviewFacilitatorCodeLabel">
      {$LL.facilitatorCodeOptional()}
    </label>
    <TextInput id="sprintReviewFacilitatorCode" name="facilitatorCode" bind:value={facilitatorCode} icon={Crown} />
    <GenerateCodeButton
      describedBy="sprintReviewFacilitatorCodeLabel"
      onGenerate={code => (facilitatorCode = code)}
    />
  </div>

  <div class="text-right">
    <SolidButton type="submit">{$LL.sprintReviewCreate()}</SolidButton>
  </div>
</form>
