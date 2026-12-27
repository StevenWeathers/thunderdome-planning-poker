<script lang="ts">
  import { importIssues } from '../integration/importIssues';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import type { ExternalIssue } from '../../types/integration';
  import { onMount, untrack } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import TextInput from '../forms/TextInput.svelte';
  import GenerateCodeButton from '../forms/GenerateCodeButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import ProjectTeamSelect from '../project/ProjectTeamSelect.svelte';
  import type { ProjectTeam } from '../../types/project';
  import Checkbox from '../forms/Checkbox.svelte';
  import VoteTimerFields from './VoteTimerFields.svelte';
  import ImportModal from './ImportModal.svelte';
  import SelectWithSubtext from '../forms/SelectWithSubtext.svelte';
  import { validateUserIsAdmin } from '../../validationUtils';
  import { Crown, Lock } from '@lucide/svelte';
  import { isUnsubscribedOrganization } from '../subscription/orgSubscription';
  import { applyDefaults, fetchTeam, fetchTeamDefaults, mayHaveDefaults } from '../global/teamDefaults';
  import type { DefaultsTeam } from '../global/teamDefaults';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    notifications: NotificationService;
    router: any;
    xfetch: ApiClient;
    apiPrefix?: string;
    scope?: 'user' | 'project';
    /** project teams the user can create the game for */
    projectTeams?: ProjectTeam[];
    /** the team the game is for unless another is picked: the team whose page or project this is */
    teamId?: string;
    /** the project's work items the game's stories are made from, instead of ones entered here */
    workItemIds?: string[];
    /** a suggested name */
    name?: string;
  }

  let {
    notifications,
    router,
    xfetch,
    apiPrefix = '/api',
    scope = 'user',
    projectTeams = [],
    teamId = '',
    workItemIds,
    name = '',
  }: Props = $props();

  let projectTeamId = $state('');
  const projectTeamQuery = () => (projectTeamId ? `?teamId=${projectTeamId}` : '');

  const allowedPointAverages = ['ceil', 'round', 'floor'];

  let allowedPointValues = $state([]);
  let points = $state([]);
  let plans = $state([]);
  let teams = $state<DefaultsTeam[]>([]);
  let publicEstimationScales = [];
  let teamEstimationScales = [];
  let organizationEstimationScales = [];
  let estimateScales = $state([]);
  let selectedEstimationScale = $state('');
  let defaultSettings = {
    battleName: '',
    autoFinishVoting: true,
    voteTimeLimitSec: 0,
    voteTimeAutoEnd: false,
    pointAverageRounding: AppConfig.DefaultPointAverageRounding || 'ceil',
    hideVoterIdentity: false,
    joinCode: '',
    leaderCode: '',
    selectedTeam: '',
    votingMode: 'sync',
    affinitySortStyle: 'free',
  };
  let pokerSettings = $state({ ...defaultSettings, battleName: untrack(() => name) });
  // the form's settings that a team, its department or organization can set defaults for
  const { battleName: _, selectedTeam: __, ...builtInSettings } = defaultSettings;
  let appliedSettings: Partial<typeof builtInSettings> = {};
  // counts the teams asked for, so a late answer for an earlier one is dropped
  let settingsRequest = 0;

  let battleNameTextInput: TextInput | null = $state(null);

  let checkedPointColor =
    'border-green-500 bg-green-50 text-green-700 dark:bg-lime-50 dark:text-lime-700 dark:border-lime-500';
  let uncheckedPointColor =
    'border-gray-300 bg-white text-gray-700 dark:bg-gray-900 dark:border-gray-500 dark:text-gray-300';

  function addPlan() {
    plans.unshift({
      name: '',
      type: $LL.planTypeStory(),
      referenceId: '',
      link: '',
      description: '',
      acceptanceCriteria: '',
    });
    plans = plans;
  }

  function handlePlanImport(newPlan) {
    const plan = {
      name: newPlan.planName,
      type: newPlan.type,
      referenceId: newPlan.referenceId,
      link: newPlan.link,
      description: newPlan.description,
      acceptanceCriteria: newPlan.acceptanceCriteria,
    };
    plans.unshift(plan);
    plans = plans;
  }

  // issues of other tools are imported by the server once there is a game
  let pendingIssues = $state<(ExternalIssue & { connectionId: string; includeImages: boolean })[]>([]);

  function addIssues(connectionId: string, issues: ExternalIssue[], includeImages: boolean) {
    const chosen = new Set(pendingIssues.map(issue => `${issue.connectionId}/${issue.key}`));
    pendingIssues = [
      ...pendingIssues,
      ...issues
        .filter(issue => !chosen.has(`${connectionId}/${issue.key}`))
        .map(issue => ({ ...issue, connectionId, includeImages })),
    ];
    return Promise.resolve();
  }

  async function importPendingIssues(gameId: string) {
    // issues chosen with and without images are asked for apart
    const groups = [
      ...new Set(pendingIssues.map(issue => `${issue.connectionId}/${issue.includeImages ? 'images' : 'plain'}`)),
    ];
    try {
      for (const group of groups) {
        const [connectionId, kind] = group.split('/');
        const keys = pendingIssues
          .filter(issue => issue.connectionId === connectionId && issue.includeImages === (kind === 'images'))
          .map(issue => issue.key);
        await importIssues(xfetch, gameId, connectionId, keys, kind === 'images');
      }
    } catch (error) {
      // the game exists, so it is opened with what could be added
      notifications.danger($LL.jiraImportCreateFailed({ reason: await connectionErrorMessage(error, $LL) }));
    }
  }

  function removePlan(i) {
    return function remove() {
      plans.splice(i, 1);
      plans = plans;
    };
  }

  function createBattle(e) {
    e.preventDefault();
    let endpoint = scope === 'project' ? `${apiPrefix}/poker${projectTeamQuery()}` : `${apiPrefix}/users/${$user.id}/battles`;

    if (selectedEstimationScale === '' || allowedPointValues.length === 0) {
      notifications.danger('Must select an estimation scale and allowed point values.');
      return;
    }

    if (workItemIds?.length === 0) {
      notifications.danger($LL.gameItemsRequired());
      return;
    }

    const pointValuesAllowed = allowedPointValues.filter(pv => {
      return points.includes(pv);
    });

    const body = {
      name: pokerSettings.battleName,
      pointValuesAllowed,
      plans,
      autoFinishVoting: pokerSettings.autoFinishVoting,
      voteTimeLimitSec: pokerSettings.voteTimeLimitSec,
      voteTimeAutoEnd: pokerSettings.voteTimeAutoEnd,
      pointAverageRounding: pokerSettings.pointAverageRounding,
      hideVoterIdentity: pokerSettings.hideVoterIdentity,
      joinCode: pokerSettings.joinCode,
      leaderCode: pokerSettings.leaderCode,
      estimationScaleId: selectedEstimationScale,
      votingMode: pokerSettings.votingMode,
      affinitySortStyle: pokerSettings.affinitySortStyle,
      workItemIds,
    };

    if (scope !== 'project' && pokerSettings.selectedTeam !== '') {
      endpoint = `/api/teams/${pokerSettings.selectedTeam}/users/${$user.id}/battles`;
    }

    xfetch(endpoint, { body })
      .then(res => res.json())
      .then(async function (result) {
        const battle = result.data;
        await importPendingIssues(battle.id);
        router.route(`${appRoutes.game}/${battle.id}`);
      })
      .catch(function (error) {
        if (Array.isArray(error)) {
          error[1].json().then(function (result) {
            notifications.danger(`${$LL.createBattleError()} : ${result.error}`);
          });
        } else {
          notifications.danger($LL.createBattleError());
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

  // picks the team whose page the form was opened on, including for an admin who isn't a member of it
  async function selectOpenedTeam(memberships: DefaultsTeam[]) {
    if (!memberships.some(t => t.id === teamId)) {
      const team = await fetchTeam(xfetch, teamId).catch(() => undefined);
      if (team) {
        teams = [...teams, team];
      }
    }
    if (pokerSettings.selectedTeam === '' && teams.some(t => t.id === teamId)) {
      pokerSettings.selectedTeam = teamId;
      handleTeamChange();
    }
  }

  function getPublicEstimateScales() {
    xfetch(`/api/estimation-scales/public`)
      .then(res => res.json())
      .then(function (result) {
        publicEstimationScales = result.data;
        combineEstimationScales();
      })
      .catch(function () {
        notifications.danger('Failed to get public estimation scales');
      });
  }

  // a project offers the scales of its team and organization, including to members who belong to neither
  function getProjectEstimationScales() {
    teamEstimationScales = [];
    selectedEstimationScale = '';
    allowedPointValues = [];
    points = [];
    combineEstimationScales();

    xfetch(`${apiPrefix}/estimation-scales${projectTeamQuery()}`)
      .then(res => res.json())
      .then(function (result) {
        teamEstimationScales = result.data;
        combineEstimationScales();
      })
      .catch(function () {
        notifications.danger($LL.projectScalesError());
      });
  }

  function getPrivateEstimationScales() {
    teamEstimationScales = [];
    organizationEstimationScales = [];
    combineEstimationScales();

    // don't get private scales if a team isn't selected
    if (pokerSettings.selectedTeam === '') {
      return;
    }
    const team = teams.find(t => t.id === pokerSettings.selectedTeam);
    // if subscriptions are enabled and the team (or its parent org) isn't subscribed
    // don't attempt to get private scales
    if (AppConfig.SubscriptionsEnabled && !validateUserIsAdmin($user) && !team.subscribed) {
      return;
    }
    const orgPrefix = team.organization_id !== '' ? `/api/organizations/${team.organization_id}` : `/api`;
    const teamPrefix = team.department_id !== '' ? `${orgPrefix}/departments/${team.department_id}` : `/api`;

    xfetch(`${teamPrefix}/teams/${team.id}/estimation-scales`)
      .then(res => res.json())
      .then(function (result) {
        teamEstimationScales = result.data;
        combineEstimationScales();
      })
      .catch(function () {
        notifications.danger('Failed to get team estimation scales');
      });

    if (team.organization_id !== '') {
      xfetch(`${orgPrefix}/estimation-scales`)
        .then(res => res.json())
        .then(function (result) {
          organizationEstimationScales = result.data;
          combineEstimationScales();
        })
        .catch(async function (error) {
          if (!(await isUnsubscribedOrganization(error))) {
            notifications.danger('Failed to get organization estimation scales');
          }
        });
    }
  }

  const combineEstimationScales = () => {
    // scales priority order (Team -> Organization -> Public)
    let defaultFound = false;
    estimateScales = [...teamEstimationScales, ...organizationEstimationScales, ...publicEstimationScales];

    estimateScales.map(scale => {
      // Find default scale with priority order (Team -> Organization -> Public)
      if (!defaultFound && scale.defaultScale) {
        allowedPointValues = scale.values;
        points = scale.values;
        selectedEstimationScale = scale.id;
        defaultFound = true;
      }
    });
  };

  function useSettings(next: Partial<typeof builtInSettings>) {
    pokerSettings = applyDefaults(pokerSettings, builtInSettings, appliedSettings, next);
    appliedSettings = next;
  }

  async function loadDefaultSettings(team: DefaultsTeam | string | undefined) {
    const request = ++settingsRequest;
    useSettings({});
    if (!team) {
      return;
    }

    const known = typeof team === 'string' ? await fetchTeam(xfetch, team).catch(() => undefined) : team;
    if (!known || !mayHaveDefaults(known, validateUserIsAdmin($user))) {
      return;
    }
    const messages = {
      team: 'Failed to get team poker settings',
      organization: 'Failed to get organization poker settings',
      department: 'Failed to get department poker settings',
    };
    const settings = await fetchTeamDefaults(xfetch, known, 'poker-settings', level =>
      notifications.danger(messages[level]),
    );
    if (request === settingsRequest) {
      // the form calls the facilitator code by its older name
      useSettings({ ...settings, leaderCode: settings.facilitatorCode } as Partial<typeof builtInSettings>);
    }
  }

  const updatePointValues = (event: CustomEvent) => {
    const scale = event.detail;
    selectedEstimationScale = scale.id;
    allowedPointValues = scale.values;
    points = scale.values;
  };

  let showImport = $state(false);

  const toggleImport = () => {
    showImport = !showImport;
  };

  function handleTeamChange() {
    // get custom poker settings before estimation scales
    loadDefaultSettings(teams.find(t => t.id === pokerSettings.selectedTeam));
    getPrivateEstimationScales();
  }

  const loadProjectDefaults = () => loadDefaultSettings(projectTeamId || teamId || undefined);

  function handleProjectTeamChange() {
    loadProjectDefaults();
    getProjectEstimationScales();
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
      getProjectEstimationScales();
    } else {
      getTeams();
    }
    getPublicEstimateScales();

    // Focus the battle name input field
    battleNameTextInput?.focus();
  });
</script>

<form onsubmit={createBattle} name="createBattle">
  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="battleName">
      {$LL.battleName()}
    </label>
    <div class="control">
      <TextInput
        name="battleName"
        bind:this={battleNameTextInput}
        bind:value={pokerSettings.battleName}
        placeholder={$LL.battleNamePlaceholder()}
        id="battleName"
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
        {#if !AppConfig.RequireTeams}{$LL.optional()}{/if}
      </label>
      <SelectInput
        bind:value={pokerSettings.selectedTeam}
        onchange={handleTeamChange}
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

  <div class="mb-4">
    <div class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2">Estimation Scale</div>
    <SelectWithSubtext
      on:change={updatePointValues}
      items={estimateScales}
      label="Select an estimation scale..."
      selectedItemId={selectedEstimationScale}
      itemType="estimation_scale"
    />
  </div>

  <div class="mb-4">
    <h3 class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2">
      {$LL.pointValuesAllowed()}
    </h3>
    <div class="control relative flex flex-wrap gap-1">
      {#each allowedPointValues as point, pi}
        <label
          class="{points.includes(point) ? checkedPointColor : uncheckedPointColor}
                    cursor-pointer font-bold border p-2 rounded inline-block"
        >
          <input type="checkbox" bind:group={points} value={point} class="hidden" />
          {point}
        </label>
      {/each}
    </div>
  </div>

  <div class="mb-4" class:hidden={workItemIds !== undefined}>
    <h3 class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2">
      {$LL.plans()}
    </h3>
    <div class="control mb-4">
      <HollowButton onClick={toggleImport} color="blue">
        {$LL.importPlans()}
      </HollowButton>
      <HollowButton onClick={addPlan}>
        {$LL.addPlan()}
      </HollowButton>
      {#if showImport}
        <ImportModal
          {notifications}
          {toggleImport}
          handlePlanAdd={handlePlanImport}
          handleIssues={addIssues}
          {xfetch}
        />
      {/if}
    </div>

    {#if pendingIssues.length > 0}
      <div class="mb-4" data-testid="pending-issues">
        <p class="text-sm text-gray-600 dark:text-gray-400 mb-2">{$LL.jiraImportPending()}</p>
        <ul class="space-y-1">
          {#each pendingIssues as issue (`${issue.connectionId}/${issue.key}`)}
            <li class="flex justify-between items-center gap-2 rounded bg-gray-200 dark:bg-gray-700 p-2">
              <span class="dark:text-white">[{issue.key}] {issue.title}</span>
              <HollowButton
                color="red"
                onClick={() => (pendingIssues = pendingIssues.filter(other => other !== issue))}
                options={{ 'aria-label': $LL.jiraImportRemove({ key: issue.key }) }}
              >
                {$LL.remove()}
              </HollowButton>
            </li>
          {/each}
        </ul>
      </div>
    {/if}

    {#each plans as plan, i}
      <div class="flex flex-wrap mb-2">
        <div class="w-3/4">
          <TextInput bind:value={plan.name} placeholder={$LL.planNamePlaceholder()} required />
        </div>
        <div class="w-1/4">
          <div class="ps-2">
            <HollowButton onClick={removePlan(i)} color="red">
              {$LL.remove()}
            </HollowButton>
          </div>
        </div>
      </div>
    {/each}
  </div>

  <div class="mb-4">
    <label class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2" for="votingMode">
      {$LL.votingModeLabel()}
    </label>
    <SelectInput bind:value={pokerSettings.votingMode} id="votingMode" name="votingMode">
      <option value="sync">{$LL.votingModeSync()}</option>
      <option value="async">{$LL.votingModeAsync()}</option>
      <option value="affinity">{$LL.votingModeAffinity()}</option>
    </SelectInput>
    {#if pokerSettings.votingMode === 'async'}
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.votingModeAsyncHelp()}</p>
    {:else if pokerSettings.votingMode === 'affinity'}
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.votingModeAffinityHelp()}</p>
    {/if}
  </div>

  {#if pokerSettings.votingMode === 'affinity'}
    <div class="mb-4">
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2" for="affinitySortStyle">
        {$LL.affinityStyle()}
      </label>
      <SelectInput bind:value={pokerSettings.affinitySortStyle} id="affinitySortStyle" name="affinitySortStyle">
        <option value="free">{$LL.affinityStyleFree()}</option>
        <option value="turns">{$LL.affinityStyleTurns()}</option>
      </SelectInput>
    </div>
  {/if}

  <div class="mb-4">
    <label class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2" for="averageRounding">
      {$LL.pointAverageRounding()}
    </label>
    <SelectInput bind:value={pokerSettings.pointAverageRounding} id="averageRounding" name="averageRounding">
      {#each allowedPointAverages as item}
        <option value={item}>
          {$LL.averageRoundingOptions[item as keyof typeof $LL.averageRoundingOptions]()}
        </option>
      {/each}
    </SelectInput>
  </div>

  <div class="mb-4">
    <Checkbox
      bind:checked={pokerSettings.autoFinishVoting}
      id="autoFinishVoting"
      name="autoFinishVoting"
      label={$LL.autoFinishVotingLabel()}
    />
  </div>

  {#if pokerSettings.votingMode !== 'async'}
    <VoteTimerFields bind:limitSec={pokerSettings.voteTimeLimitSec} bind:autoEnd={pokerSettings.voteTimeAutoEnd} />
  {/if}

  <div class="mb-4">
    <Checkbox
      bind:checked={pokerSettings.hideVoterIdentity}
      id="hideVoterIdentity"
      name="hideVoterIdentity"
      label={$LL.hideVoterIdentity()}
    />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="joinCode" id="joinCodeLabel">
      {$LL.joinCodeLabelOptional()}
    </label>
    <div class="control">
      <TextInput
        name="joinCode"
        bind:value={pokerSettings.joinCode}
        placeholder={$LL.optionalPasscodePlaceholder()}
        id="joinCode"
        icon={Lock}
      />
    </div>
    <GenerateCodeButton describedBy="joinCodeLabel" onGenerate={code => (pokerSettings.joinCode = code)} />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="leaderCode" id="leaderCodeLabel">
      {$LL.facilitatorCodeOptional()}
    </label>
    <div class="control">
      <TextInput
        name="leaderCode"
        bind:value={pokerSettings.leaderCode}
        placeholder={$LL.facilitatorCodePlaceholder()}
        id="leaderCode"
        icon={Crown}
      />
    </div>
    <GenerateCodeButton describedBy="leaderCodeLabel" onGenerate={code => (pokerSettings.leaderCode = code)} />
  </div>

  <div class="text-right">
    <SolidButton type="submit">{$LL.battleCreate()}</SolidButton>
  </div>
</form>
