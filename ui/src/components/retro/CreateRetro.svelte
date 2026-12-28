<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import { user } from '../../stores';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import GenerateCodeButton from '../forms/GenerateCodeButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import ProjectTeamSelect from '../project/ProjectTeamSelect.svelte';
  import { teamDefaults, withOpenedTeam } from '../global/teamDefaults';
  import type { DefaultsTeam } from '../../types/team';
  import type { ProjectTeam } from '../../types/project';
  import Checkbox from '../forms/Checkbox.svelte';
  import PhaseFlowSettings from './PhaseFlowSettings.svelte';
  import AnonymousItemsSetting from './AnonymousItemsSetting.svelte';
  import DiscussionPhaseSetting from './DiscussionPhaseSetting.svelte';
  import SelectWithSubtext from '../forms/SelectWithSubtext.svelte';
  import { validateUserIsAdmin } from '../../validationUtils';
  import { Crown, Lock } from '@lucide/svelte';
  import { isUnsubscribedOrganization } from '../subscription/orgSubscription';
  import TemplateColumnPreview from './TemplateColumnPreview.svelte';
  import { orderTemplatesByRecent } from './retroTemplateOrder';
  import SprintPicker from './SprintPicker.svelte';
  import { likelySprint } from './sprintSuggestion';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { SprintChoice } from '../../types/sprint';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    router: any;
    apiPrefix?: string;
    scope?: 'user' | 'project';
    /** project teams the user can create the retro for */
    projectTeams?: ProjectTeam[];
    /** the team the retro is for unless another is picked: the team whose page or project this is */
    teamId?: string;
    /** the project the retro is created in, whose sprints are the ones offered */
    projectId?: string;
    /** the sprint to start with, that of the sprint page the form was opened on */
    sprintId?: string;
  }

  let {
    xfetch,
    notifications,
    router,
    apiPrefix = '/api',
    scope = 'user',
    projectTeams = [],
    teamId = '',
    projectId = '',
    sprintId: openedSprintId = '',
  }: Props = $props();

  let projectTeamId = $state('');
  const projectTeamQuery = () => (projectTeamId ? `?teamId=${projectTeamId}` : '');

  const maxPhaseTimeLimitMin = 59;

  let teams = $state<DefaultsTeam[]>([]);
  let retroTemplates = $state([]);
  // ids of the templates of the user's latest retros, newest first
  let recentTemplateIds = $state<string[]>([]);
  let publicTemplates = $state([]);
  let teamRetroTemplates = $state([]);
  let organizationRetroTemplates = $state([]);
  let defaultRetroSettings = {
    retroName: '',
    maxVotes: 3,
    brainstormVisibility: 'visible',
    phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, discuss: 0, action: 0 },
    facilitatorCode: '',
    joinCode: '',
    selectedTeam: '',
    phaseAutoAdvance: true,
    allowCumulativeVoting: false,
    hideVotesDuringVoting: false,
    anonymousItems: true,
    discussionPhase: true,
    skipPrimeDirective: false,
  };
  let retroSettings = $state({ ...defaultRetroSettings });
  // the form's settings that a team, its department or organization can set defaults for
  const { retroName: _, selectedTeam: __, ...builtInSettings } = defaultRetroSettings;
  const loadDefaultSettings = teamDefaults({
    xfetch: untrack(() => xfetch),
    kind: 'retro-settings',
    builtIn: builtInSettings,
    isAdmin: () => validateUserIsAdmin($user),
    onError: () => notifications.danger($LL.defaultSettingsError()),
    apply: (update, settings) => {
      retroSettings = update(retroSettings);
      settingsTemplateId = (settings.templateId as string | undefined) ?? '';
    },
  });

  // the template is the one picked, else the settings' default, else the one marked as default, of those offered
  let pickedTemplateId = $state('');
  let settingsTemplateId = $state('');
  let flaggedTemplateId = $state('');
  let templateId = $derived(
    [pickedTemplateId, settingsTemplateId, flaggedTemplateId].find(id => retroTemplates.some(t => t.id === id)) ?? '',
  );

  /** @type {TextInput} */
  let retroNameTextInput = $state();

  // that of the sprint page is sent even before the list has loaded
  let sprintId = $state(untrack(() => openedSprintId));
  let loadingSprints = $state(false);
  // the name given for the last sprint picked, which the next one may replace
  let suggestedName = '';

  const sprintTeamId = $derived(scope === 'project' ? projectTeamId : retroSettings.selectedTeam);
  const suggestSprint = $derived.by(() => {
    if (openedSprintId) {
      return () => openedSprintId;
    }
    const team = scope === 'project' ? projectTeamId || teamId : retroSettings.selectedTeam;
    const filtered = sprintTeamId !== '';

    return (choices: SprintChoice[]) =>
      team ? likelySprint(filtered ? choices : choices.filter(c => c.teamId === team)) : '';
  });

  function sprintPicked(sprint: SprintChoice | undefined) {
    if (sprint) {
      selectSprintTeam(sprint.teamId ?? '');
    }
    if (retroSettings.retroName === '' || retroSettings.retroName === suggestedName) {
      suggestedName = sprint ? $LL.retroSprintName({ name: sprint.name }) : '';
      retroSettings.retroName = suggestedName;
    }
  }

  // picking a sprint picks its team, when none has been
  function selectSprintTeam(sprintTeam: string) {
    if (scope === 'project') {
      if (!projectTeamId && sprintTeam !== teamId && projectTeams.some(t => t.id === sprintTeam && t.canUse)) {
        projectTeamId = sprintTeam;
        handleProjectTeamChange();
      }
    } else if (!retroSettings.selectedTeam && teams.some(t => t.id === sprintTeam)) {
      retroSettings.selectedTeam = sprintTeam;
      teamSelected();
    }
  }

  const brainstormVisibilityOptions = [
    {
      label: $LL.brainstormVisibilityLabelVisible(),
      value: 'visible',
    },
    {
      label: $LL.brainstormVisibilityLabelHidden(),
      value: 'hidden',
    },
  ];

  function createRetro(e: Event) {
    e.preventDefault();
    let endpoint = scope === 'project' ? `${apiPrefix}/retros${projectTeamQuery()}` : `${apiPrefix}/users/${$user.id}/retros`;

    if (templateId === '') {
      notifications.danger('Must select a retrospective template.');
      return;
    }

    // the inputs hand back strings when they are edited
    const phaseTimeLimits = {
      brainstorm: Number(retroSettings.phaseTimeLimits.brainstorm) || 0,
      group: Number(retroSettings.phaseTimeLimits.group) || 0,
      vote: Number(retroSettings.phaseTimeLimits.vote) || 0,
      discuss: Number(retroSettings.phaseTimeLimits.discuss) || 0,
      action: Number(retroSettings.phaseTimeLimits.action) || 0,
    };
    if (Object.values(phaseTimeLimits).some(limit => limit > maxPhaseTimeLimitMin || limit < 0)) {
      notifications.danger('Phase Time Limit minutes must be between 0-59');
      return;
    }

    const body = {
      retroName: retroSettings.retroName,
      joinCode: retroSettings.joinCode,
      facilitatorCode: retroSettings.facilitatorCode,
      maxVotes: retroSettings.maxVotes,
      brainstormVisibility: retroSettings.brainstormVisibility,
      phaseTimeLimits,
      phaseAutoAdvance: retroSettings.phaseAutoAdvance,
      allowCumulativeVoting: retroSettings.allowCumulativeVoting,
      templateId,
      hideVotesDuringVoting: retroSettings.hideVotesDuringVoting,
      anonymousItems: retroSettings.anonymousItems,
      discussionPhase: retroSettings.discussionPhase,
      skipPrimeDirective: retroSettings.skipPrimeDirective,
      ...(sprintId ? { sprintId } : {}),
    };

    if (scope !== 'project' && retroSettings.selectedTeam !== '') {
      endpoint = `/api/teams/${retroSettings.selectedTeam}/users/${$user.id}/retros`;
    }

    xfetch(endpoint, { body })
      .then(res => res.json())
      .then(function ({ data }) {
        router.route(`${appRoutes.retro}/${data.id}`);
      })
      .catch(function (error) {
        if (Array.isArray(error)) {
          error[1].json().then(function (result: any) {
            notifications.danger(`${$LL.createRetroErrorMessage()} : ${result.error}`);
          });
        } else {
          notifications.danger($LL.createRetroErrorMessage());
        }
      });
  }

  function getTeams() {
    xfetch(`/api/users/${$user.id}/teams?limit=100`)
      .then(res => res.json())
      .then(function (result) {
        // sessions can't be added to a team that is only viewed
        teams = result.data.filter((team: { role?: string }) => team.role !== 'VIEWER');
        if (teamId) {
          selectOpenedTeam(result.data);
        }
      })
      .catch(function () {
        notifications.danger($LL.getTeamsError());
      });
  }

  // picks the team whose page the form was opened on
  async function selectOpenedTeam(memberships: DefaultsTeam[]) {
    teams = await withOpenedTeam(xfetch, teams, memberships, teamId);
    if (retroSettings.selectedTeam === '' && teams.some(t => t.id === teamId)) {
      retroSettings.selectedTeam = teamId;
      teamSelected();
    }
  }

  function getTemplatesPublic() {
    xfetch(`/api/retro-templates/public`)
      .then(res => res.json())
      .then(function (result) {
        publicTemplates = result.data;
        combineRetroTemplates();
      })
      .catch(function () {
        notifications.danger('error getting public templates');
      });
  }

  // a project offers the templates of its team and organization, including to members who belong to neither
  function getProjectRetroTemplates() {
    teamRetroTemplates = [];
    combineRetroTemplates();

    xfetch(`${apiPrefix}/retro-templates${projectTeamQuery()}`)
      .then(res => res.json())
      .then(function (result) {
        teamRetroTemplates = result.data;
        combineRetroTemplates();
      })
      .catch(function () {
        notifications.danger($LL.projectTemplatesError());
      });
  }

  function getPrivateRetroTemplates() {
    teamRetroTemplates = [];
    organizationRetroTemplates = [];
    combineRetroTemplates();

    // don't get private templates if a team isn't selected
    if (retroSettings.selectedTeam === '') {
      return;
    }
    const team = teams.find(t => t.id === retroSettings.selectedTeam);
    // if subscriptions are enabled and the team (or its parent org) isn't subscribed
    // don't attempt to get private templates
    if (AppConfig.SubscriptionsEnabled && !validateUserIsAdmin($user) && !team.subscribed) {
      return;
    }
    const orgPrefix = team.organization_id !== '' ? `/api/organizations/${team.organization_id}` : `/api`;
    const teamPrefix = team.department_id !== '' ? `${orgPrefix}/departments/${team.department_id}` : `/api`;

    xfetch(`${teamPrefix}/teams/${team.id}/retro-templates`)
      .then(res => res.json())
      .then(function (result) {
        teamRetroTemplates = result.data;
        combineRetroTemplates();
      })
      .catch(function () {
        notifications.danger('Failed to get team retro templates');
      });

    if (team.organization_id !== '') {
      xfetch(`${orgPrefix}/retro-templates`)
        .then(res => res.json())
        .then(function (result) {
          organizationRetroTemplates = result.data;
          combineRetroTemplates();
        })
        .catch(async function (error) {
          if (!(await isUnsubscribedOrganization(error))) {
            notifications.danger('Failed to get organization retro templates');
          }
        });
    }
  }

  const combineRetroTemplates = () => {
    // templates priority order (Team -> Organization -> Public)
    const prioritized = [...teamRetroTemplates, ...organizationRetroTemplates, ...publicTemplates];
    retroTemplates = orderTemplatesByRecent(prioritized, recentTemplateIds);
    flaggedTemplateId = prioritized.find(temp => temp.defaultTemplate)?.id ?? '';
  };

  // what the user picked their templates from lately, which only reorders the list so a failure is of no matter
  function getRecentTemplates() {
    xfetch(`/api/users/${$user.id}/retros?limit=20&offset=0`)
      .then(res => res.json())
      .then(result => {
        recentTemplateIds = (result.data ?? []).map((r: { template_id?: string }) => r.template_id).filter(Boolean);
        // not combined again, which would put back the default template over what was picked meanwhile
        retroTemplates = orderTemplatesByRecent(retroTemplates, recentTemplateIds);
      })
      .catch(() => {});
  }

  const updateSelectedTemplate = (event: Event) => {
    pickedTemplateId = event.detail.id;
  };

  function teamSelected() {
    loadDefaultSettings(teams.find(t => t.id === retroSettings.selectedTeam));
    getPrivateRetroTemplates();
  }

  const loadProjectDefaults = () => loadDefaultSettings(projectTeamId || teamId || undefined);

  function handleProjectTeamChange() {
    loadProjectDefaults();
    getProjectRetroTemplates();
  }

  // a project's own team may only be known once the project has loaded
  $effect(() => {
    if (scope === 'project' && teamId) {
      untrack(loadProjectDefaults);
    }
  });

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.register);
    }
    if (scope === 'project') {
      getProjectRetroTemplates();
    } else {
      getTeams();
    }
    getTemplatesPublic();
    getRecentTemplates();

    // Focus the retro name input field
    retroNameTextInput.focus();
  });
</script>

<form onsubmit={createRetro} name="createRetro">
  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="retroName">
      {$LL.retroName()}
    </label>
    <div class="control">
      <TextInput
        name="retroName"
        bind:value={retroSettings.retroName}
        bind:this={retroNameTextInput}
        placeholder={$LL.retroNamePlaceholder()}
        id="retroName"
        required
      />
    </div>
  </div>

  {#if scope === 'project'}
    <ProjectTeamSelect teams={projectTeams} bind:value={projectTeamId} onchange={handleProjectTeamChange} />
  {/if}

  {#if scope !== 'project' && $user.rank !== 'GUEST'}
    <div class="mb-4">
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2" for="selectedTeam">
        {$LL.associateTeam()}
        {#if !AppConfig.RequireTeams}{$LL.optional()}
        {/if}
      </label>
      <SelectInput
        bind:value={retroSettings.selectedTeam}
        onchange={teamSelected}
        id="selectedTeam"
        name="selectedTeam"
      >
        <option value="" disabled>{$LL.selectTeam()}</option>
        {#each teams as team}
          <option value={team.id}>
            {team.name}
          </option>
        {/each}
      </SelectInput>
    </div>
  {/if}

  <SprintPicker
    bind:value={sprintId}
    bind:loading={loadingSprints}
    teamId={sprintTeamId}
    {projectId}
    suggest={suggestSprint}
    onchange={sprintPicked}
    {xfetch}
    {notifications}
  />

  <div class="mb-4">
    <div class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2">Retro Template</div>
    <SelectWithSubtext
      on:change={updateSelectedTemplate}
      items={retroTemplates}
      label="Select a retro template..."
      selectedItemId={templateId}
      itemType="retro_template"
    />
    <TemplateColumnPreview columns={retroTemplates.find(t => t.id === templateId)?.format?.columns} />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="joinCode" id="joinCodeLabel">
      {$LL.joinCodeLabelOptional()}
    </label>
    <div class="control">
      <TextInput
        name="joinCode"
        bind:value={retroSettings.joinCode}
        placeholder={$LL.joinCodePlaceholder()}
        id="joinCode"
        icon={Lock}
      />
    </div>
    <GenerateCodeButton describedBy="joinCodeLabel" onGenerate={code => (retroSettings.joinCode = code)} />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="facilitatorCode" id="facilitatorCodeLabel">
      {$LL.facilitatorCodeOptional()}
    </label>
    <div class="control">
      <TextInput
        name="facilitatorCode"
        bind:value={retroSettings.facilitatorCode}
        placeholder={$LL.facilitatorCodePlaceholder()}
        id="facilitatorCode"
        icon={Crown}
      />
    </div>
    <GenerateCodeButton describedBy="facilitatorCodeLabel" onGenerate={code => (retroSettings.facilitatorCode = code)} />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="maxVotes">
      {$LL.retroMaxVotesPerUserLabel()}
    </label>
    <div class="control">
      <TextInput
        name="maxVotes"
        bind:value={retroSettings.maxVotes}
        id="maxVotes"
        type="number"
        min="1"
        max="10"
        required
      />
    </div>
  </div>

  <div class="mb-4">
    <Checkbox
      bind:checked={retroSettings.allowCumulativeVoting}
      id="allowCumulativeVoting"
      name="allowCumulativeVoting"
      label={$LL.allowCumulativeVotingLabel()}
    />
  </div>

  <div class="mb-4">
    <label class="text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="brainstormVisibility">
      {$LL.brainstormPhaseFeedbackVisibility()}
    </label>
    <SelectInput bind:value={retroSettings.brainstormVisibility} id="brainstormVisibility" name="brainstormVisibility">
      {#each brainstormVisibilityOptions as item}
        <option value={item.value}>
          {item.label}
        </option>
      {/each}
    </SelectInput>
  </div>

  <div class="mb-4">
    <AnonymousItemsSetting bind:checked={retroSettings.anonymousItems} />
  </div>

  <div class="mb-4">
    <DiscussionPhaseSetting bind:checked={retroSettings.discussionPhase} />
  </div>

  <PhaseFlowSettings
    bind:phaseTimeLimits={retroSettings.phaseTimeLimits}
    discussion={retroSettings.discussionPhase}
  />

  <div class="mb-4">
    <Checkbox
      bind:checked={retroSettings.phaseAutoAdvance}
      id="phaseAutoAdvance"
      name="phaseAutoAdvance"
      label={$LL.phaseAutoAdvanceLabel()}
    />
    <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.phaseAutoAdvanceHelp()}</p>
  </div>

  <div class="mb-4">
    <Checkbox
      bind:checked={retroSettings.hideVotesDuringVoting}
      id="hideVotesDuringVoting"
      name="hideVotesDuringVoting"
      label={`Hide Votes During Voting Phase`}
    />
  </div>

  <div class="mb-4">
    <Checkbox
      bind:checked={retroSettings.skipPrimeDirective}
      id="skipPrimeDirective"
      name="skipPrimeDirective"
      label={`Skip Prime Directive phase`}
    />
  </div>

  <div class="text-right">
    <SolidButton type="submit" disabled={loadingSprints}>{$LL.createRetro()}</SolidButton>
  </div>
</form>
