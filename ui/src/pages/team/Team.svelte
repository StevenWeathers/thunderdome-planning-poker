<script lang="ts">
  import { onMount } from 'svelte';

  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import { ChevronRight, CircleCheck, CircleParking, Pencil, UsersRound } from '@lucide/svelte';
  import CreateBattle from '../../components/poker/CreatePokerGame.svelte';
  import CreateRetro from '../../components/retro/CreateRetro.svelte';
  import CreateStoryboard from '../../components/storyboard/CreateStoryboard.svelte';
  import UserAvatar from '../../components/user/UserAvatar.svelte';
  import ActionComments from '../../components/retro/ActionComments.svelte';
  import ActionItemAssignees from '../../components/retro/ActionItemAssignees.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import EntityTile from '../../components/global/EntityTile.svelte';
  import { logoSrc } from '../../components/global/entityColor';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import { AppConfig, appRoutes, TEAM_PREVIEW_LIMIT } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import Modal from '../../components/global/Modal.svelte';
  import ActionItemEdit from '../../components/retro/ActionItemEdit.svelte';
  import { actionPath, assigneeBody } from '../../components/retro/actionPaths';
  import ActionItemMeta from '../../components/retro/ActionItemMeta.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import BoxList from '../../components/BoxList.svelte';
  import TableFooter from '../../components/table/TableFooter.svelte';
  import Toggle from '../../components/forms/Toggle.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import RetroTrendsView from '../../components/retro/RetroTrends.svelte';
  import RetroFollowThrough from '../../components/retro/RetroFollowThrough.svelte';
  import type { RetroAction, RetroTrends } from '../../types/retro';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import { scopeApiPrefix, useScopeFeatures } from '../../components/settings/featureVisibility.svelte';
  import WorkingAgreementCard from '../../components/team/WorkingAgreementCard.svelte';
  import { agreementLocation } from '../../components/team/agreement';
  import { severityClasses, severityLabel } from '../../components/checkin/parkingLotView';
  import type { ParkingLotSummary } from '../../types/parkinglot';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: any;
    departmentId: any;
    teamId: any;
  }

  let { xfetch, router, notifications, organizationId, departmentId, teamId }: Props = $props();

  const { FeaturePoker, FeatureRetro, FeatureStoryboard } = AppConfig;
  const visible = useScopeFeatures(() => scopeApiPrefix({ organizationId, departmentId, teamId }));

  const previewLimit = TEAM_PREVIEW_LIMIT;
  const retroActionsPageLimit = 5;
  const usersPageLimit = 1000;

  let team = $state({
    id: '',
    name: '',
    subscribed: false,
  });
  let organization = $state({
    id: '',
    name: '',
    subscribed: false,
  });
  let department = $state({
    id: '',
    name: '',
  });

  $effect(() => {
    team.id = teamId;
    organization.id = organizationId;
    department.id = departmentId;
  });

  let users = $state([]);
  let battles = $state([]);
  let retros = $state([]);
  let retroActions = $state<RetroAction[]>([]);
  let retroTrends = $state<RetroTrends | null>(null);
  let storyboards = $state([]);
  let battleCount = $state(0);
  let retroCount = $state(0);
  let storyboardCount = $state(0);
  let showCreateBattle = $state(false);
  let showCreateRetro = $state(false);
  let showCreateStoryboard = $state(false);
  let showRemoveBattle = $state(false);
  let showRemoveRetro = $state(false);
  let showRemoveStoryboard = $state(false);
  let removeBattleId = $state<string | null>(null);
  let removeRetroId = $state<string | null>(null);
  let removeStoryboardId = $state<string | null>(null);
  let usersPage = $state(1);
  let retroActionsPage = $state(1);
  let totalRetroActions = $state(0);
  let completedActionItems = $state(false);

  let organizationRole = $state('');
  let departmentRole = $state('');
  let teamRole = $state('');
  let isAdmin = $state(false);
  let isTeamMember = $state(false);
  let viewOnly = $state(false);
  // what the team's parking lot comes to, which is shown once it is read
  let parkingLot = $state<ParkingLotSummary | null>(null);
  provideViewOnly(() => viewOnly);

  const apiPrefix = '/api';
  let orgPrefix = $derived(
    departmentId
      ? `${apiPrefix}/organizations/${organizationId}/departments/${departmentId}`
      : `${apiPrefix}/organizations/${organizationId}`,
  );
  let teamPrefix = $derived(organizationId ? `${orgPrefix}/teams/${teamId}` : `${apiPrefix}/teams/${teamId}`);

  let currentPageUrl = $derived(
    teamPrefix
      .replace('/api/', '')
      .replace('organizations', 'organization')
      .replace('departments', 'department')
      .replace('teams', 'team'),
  );

  function toggleCreateBattle() {
    showCreateBattle = !showCreateBattle;
  }

  function toggleCreateRetro() {
    showCreateRetro = !showCreateRetro;
  }

  function toggleCreateStoryboard() {
    showCreateStoryboard = !showCreateStoryboard;
  }

  const toggleRemoveBattle = (battleId: string | null) => () => {
    showRemoveBattle = !showRemoveBattle;
    removeBattleId = battleId;
  };

  const toggleRemoveRetro = (retroId: string | null) => () => {
    showRemoveRetro = !showRemoveRetro;
    removeRetroId = retroId;
  };

  const toggleRemoveStoryboard = (storyboardId: string | null) => () => {
    showRemoveStoryboard = !showRemoveStoryboard;
    removeStoryboardId = storyboardId;
  };

  let showRetroActionComments = $state(false);
  let selectedRetroAction = $state<string | null>(null);
  const toggleRetroActionComments = (id: string | null) => () => {
    showRetroActionComments = !showRetroActionComments;
    selectedRetroAction = id;
  };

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

        isAdmin = organizationRole === 'ADMIN' || departmentRole === 'ADMIN' || teamRole === 'ADMIN';
        viewOnly = !isAdmin && teamRole === 'VIEWER';
        isTeamMember = !viewOnly && (organizationRole === 'ADMIN' || departmentRole === 'ADMIN' || teamRole !== '');

        getBattles();
        getRetros();
        getRetroTrends();
        getRetrosActions();
        getStoryboards();
        getParkingLot();
        getUsers();
      })
      .catch(function () {
        notifications.danger($LL.teamGetError());
      });
  }

  // only the team's people have a parking lot to see
  function getParkingLot() {
    if (teamRole === '' && !isAdmin) {
      return;
    }

    xfetch(`${teamPrefix}/parking-lot/summary`)
      .then(res => res.json())
      .then(result => {
        parkingLot = result.data;
      })
      .catch(() => {
        // the count is a pointer to the check-ins, which are still there
        parkingLot = null;
      });
  }

  function getUsers() {
    const usersOffset = (usersPage - 1) * usersPageLimit;
    xfetch(`${teamPrefix}/users?limit=${usersPageLimit}&offset=${usersOffset}`)
      .then(res => res.json())
      .then(function (result) {
        users = result.data;
      })
      .catch(function () {
        notifications.danger($LL.teamGetUsersError());
      });
  }

  function getBattles() {
    if (FeaturePoker) {
      xfetch(`${teamPrefix}/battles?limit=${previewLimit}&offset=0`)
        .then(res => res.json())
        .then(function (result) {
          battles = result.data;
          battleCount = result.meta?.count ?? battles.length;
        })
        .catch(function () {
          notifications.danger($LL.teamGetBattlesError());
        });
    }
  }

  function getRetros() {
    if (FeatureRetro) {
      xfetch(`${teamPrefix}/retros?limit=${previewLimit}&offset=0`)
        .then(res => res.json())
        .then(function (result) {
          retros = result.data;
          retroCount = result.meta?.count ?? retros.length;
        })
        .catch(function () {
          notifications.danger($LL.teamGetRetrosError());
        });
    }
  }

  function getRetroTrends() {
    if (FeatureRetro) {
      xfetch(`${teamPrefix}/retro-trends`)
        .then(res => res.json())
        .then(function (result) {
          retroTrends = Array.isArray(result.data?.retros) ? result.data : null;
        })
        .catch(function () {
          notifications.danger($LL.retroTrendsError());
        });
    }
  }

  function getRetrosActions() {
    if (FeatureRetro) {
      const offset = (retroActionsPage - 1) * retroActionsPageLimit;
      xfetch(
        `${teamPrefix}/retro-actions?limit=${retroActionsPageLimit}&offset=${offset}&completed=${completedActionItems}`,
      )
        .then(res => res.json())
        .then(function (result) {
          retroActions = result.data;
          totalRetroActions = result.meta.count;
          const currentId = selectedAction?.id;
          selectedAction = currentId ? (retroActions.find(r => r.id === currentId) ?? null) : null;
        })
        .catch(function () {
          notifications.danger($LL.teamGetRetroActionsError());
        });
    }
  }

  function getStoryboards() {
    if (FeatureStoryboard) {
      xfetch(`${teamPrefix}/storyboards?limit=${previewLimit}&offset=0`)
        .then(res => res.json())
        .then(function (result) {
          storyboards = result.data;
          storyboardCount = result.meta?.count ?? storyboards.length;
        })
        .catch(function () {
          notifications.danger($LL.teamGetStoryboardsError());
        });
    }
  }

  function handleBattleRemove() {
    xfetch(`${teamPrefix}/battles/${removeBattleId}`, { method: 'DELETE' })
      .then(function () {
        toggleRemoveBattle(null)();
        notifications.success($LL.battleRemoveSuccess());
        getBattles();
      })
      .catch(function () {
        notifications.danger($LL.battleRemoveError());
      });
  }

  function handleRetroRemove() {
    xfetch(`${teamPrefix}/retros/${removeRetroId}`, { method: 'DELETE' })
      .then(function () {
        toggleRemoveRetro(null)();
        notifications.success($LL.retroRemoveSuccess());
        getRetros();
        getRetroTrends();
      })
      .catch(function () {
        notifications.danger($LL.retroRemoveError());
      });
  }

  function handleStoryboardRemove() {
    xfetch(`${teamPrefix}/storyboards/${removeStoryboardId}`, {
      method: 'DELETE',
    })
      .then(function () {
        toggleRemoveStoryboard(null)();
        notifications.success($LL.storyboardRemoveSuccess());
        getStoryboards();
      })
      .catch(function () {
        notifications.danger($LL.storyboardRemoveError());
      });
  }

  const changeRetroActionPage = (evt: CustomEvent) => {
    retroActionsPage = evt.detail;
    getRetrosActions();
  };

  const changeRetroActionCompletedToggle = () => {
    retroActionsPage = 1;
    getRetrosActions();
  };

  let showRetroActionEdit = $state(false);
  let selectedAction = $state<RetroAction | null>(null);
  let showRetroActionAssignees = $state(false);
  const toggleRetroActionEdit = (retroId: string | null, id?: string) => () => {
    showRetroActionEdit = !showRetroActionEdit;
    selectedAction = retroId !== null && id ? (retroActions.find(r => r.id === id) ?? null) : null;
  };

  const toggleRetroActionAssignees = (retroId: string | null, id?: string) => () => {
    showRetroActionAssignees = !showRetroActionAssignees;
    selectedAction = retroId !== null && id ? (retroActions.find(r => r.id === id) ?? null) : null;
  };

  function handleRetroActionEdit(action: RetroAction) {
    xfetch(actionPath(action), {
      method: 'PUT',
      body: {
        content: action.content,
        completed: action.completed,
        dueDate: action.dueDate,
      },
    })
      .then(function () {
        getRetrosActions();
        toggleRetroActionEdit(null)();
        notifications.success($LL.updateActionItemSuccess());
      })
      .catch(function () {
        notifications.danger($LL.updateActionItemError());
      });
  }

  function handleRetroActionDelete(action: RetroAction) {
    return () => {
      xfetch(actionPath(action), {
        method: 'DELETE',
      })
        .then(function () {
          getRetrosActions();
          toggleRetroActionEdit(null)();
          notifications.success($LL.deleteActionItemSuccess());
        })
        .catch(function () {
          notifications.danger($LL.deleteActionItemError());
        });
    };
  }

  function handleRetroActionAssigneeAdd(_retroId: string, _actionId: string, userId: string, action: RetroAction) {
    xfetch(`${actionPath(action)}/assignees`, {
      method: 'POST',
      body: assigneeBody(action, userId),
    }).then(function () {
      getRetrosActions();
    });
  }

  function handleRetroActionAssigneeRemove(_retroId: string, _actionId: string, userId: string, action: RetroAction) {
    return () => {
      xfetch(`${actionPath(action)}/assignees`, {
        method: 'DELETE',
        body: assigneeBody(action, userId),
      }).then(function () {
        getRetrosActions();
      });
    };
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
  <title>{$LL.team()} {team.name} | {$LL.appName()}</title>
</svelte:head>

<TeamPageLayout activePage="team" {teamId} {organizationId} {departmentId}>
  <div class="flex mb-6 lg:mb-8">
    <div class="flex-1">
      <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">
        <span class="uppercase">{$LL.team()}</span>
        <ChevronRight class="w-8 h-8 inline-block" />
        <EntityTile name={team.name} color={team.color} logo={logoSrc(`/api/teams/${team.id}`, team.logoVersion)} size="2xl" class="align-middle me-2" />{team.name}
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
    <div class="flex flex-1 flex-wrap items-center justify-end gap-3 text-right">
      {#if parkingLot && visible('checkin')}
        <a
          class="inline-flex items-center gap-2 rounded-full border border-slate-200 bg-white px-3 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:border-gray-600 dark:bg-gray-800 dark:text-slate-200 dark:hover:bg-gray-700"
          href={`${AppConfig.PathPrefix}/${currentPageUrl}/checkin`}
          data-testid="team-parking-lot"
        >
          <CircleParking class="h-4 w-4" aria-hidden="true" />
          {$LL.parkingLot()}
          <span data-testid="team-parking-lot-count">{$LL.parkingLotOpenCount({ count: parkingLot.openCount })}</span>
          {#if parkingLot.highestSeverity}
            <span
              class="rounded-full border px-2 py-0.5 text-xs font-bold uppercase tracking-wide {severityClasses[
                parkingLot.highestSeverity
              ]}"
              data-testid="team-parking-lot-severity"
            >
              {severityLabel($LL, parkingLot.highestSeverity)}
            </span>
          {/if}
        </a>
      {/if}
      {#if visible('checkin')}
        <SolidButton
          additionalClasses="font-rajdhani uppercase text-2xl"
          href={`${AppConfig.PathPrefix}/${currentPageUrl}/checkin`}
          >{$LL.checkins()}
        </SolidButton>
      {/if}
    </div>
  </div>

  {#if viewOnly}
    <ViewOnlyNotice />
  {/if}

  {#if (teamRole !== '' || isAdmin) && visible('workingAgreement')}
    {@const agreement = agreementLocation({ teamId, organizationId, departmentId })}
    <WorkingAgreementCard {xfetch} api={agreement.api} path={agreement.path} canWrite={!viewOnly} />
  {/if}

  {#if visible('retro') && retros.length}
    <div class="w-full mb-6 lg:mb-8" data-testid="team-action-items">
      <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
        <h2 class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
          {$LL.retroActionItems()}
        </h2>
        <Toggle
          name="completedActionItems"
          id="completedActionItems"
          bind:checked={completedActionItems}
          changeHandler={changeRetroActionCompletedToggle}
          label={$LL.showCompletedActionItems()}
        />
      </div>
      {#each retroActions as item (item.id)}
        <div
          class="mb-2 p-2 bg-white dark:bg-gray-800 shadow border-s-4 {item.completed
            ? 'border-green-500 dark:border-green-400'
            : 'border-indigo-500 dark:border-violet-400'}"
          data-testid="team-action-item"
        >
          <div class="flex items-start">
            {#if !viewOnly}
              <div class="flex-shrink flex flex-col gap-1 pe-2">
                <button
                  type="button"
                  class="rounded-md p-1.5 text-gray-600 hover:bg-gray-200 hover:text-indigo-600 dark:text-gray-300 dark:hover:bg-gray-700 dark:hover:text-violet-400 transition-colors"
                  title={$LL.edit()}
                  aria-label={$LL.edit()}
                  onclick={toggleRetroActionEdit(item.retroId, item.id)}
                  data-testid="action-edit"
                >
                  <Pencil class="w-5 h-5" aria-hidden="true" />
                </button>
                <button
                  type="button"
                  class="rounded-md p-1.5 text-gray-600 hover:bg-gray-200 hover:text-indigo-600 dark:text-gray-300 dark:hover:bg-gray-700 dark:hover:text-violet-400 transition-colors"
                  title={$LL.assignees()}
                  aria-label={$LL.assignees()}
                  onclick={toggleRetroActionAssignees(item.retroId, item.id)}
                  data-testid="action-assignees"
                >
                  <UsersRound class="w-5 h-5" aria-hidden="true" />
                </button>
              </div>
            {/if}
            <div class="flex-grow dark:text-white">
              <div class="pe-2">
                {#each item.assignees as assignee}
                  <UserAvatar
                    warriorId={assignee.id}
                    gravatarHash={assignee.gravatarHash}
                    avatar={assignee.avatar}
                    userName={assignee.name}
                    width={24}
                    class="inline-block me-2"
                  />
                {/each}
                <span class="whitespace-pre-wrap break-words {item.completed ? 'line-through opacity-70' : ''}"
                  >{item.content}</span
                >
                <ActionItemMeta
                  action={item}
                  onComments={item.sprintReviewId ? undefined : toggleRetroActionComments(item.id)}
                />
              </div>
            </div>
            {#if item.completed}
              <div class="flex-shrink pt-1 text-green-600 dark:text-green-400" data-testid="action-completed">
                <CircleCheck class="w-6 h-6 me-2" aria-hidden="true" />
                <span class="sr-only">{$LL.completed()}</span>
              </div>
            {/if}
          </div>
        </div>
      {/each}
      <TableFooter
        bind:current={retroActionsPage}
        num_items={totalRetroActions}
        per_page={retroActionsPageLimit}
        on:navigate={changeRetroActionPage}
      />
    </div>
  {/if}

  {#if visible('poker')}
    <div class="w-full mb-6 lg:mb-8">
      <div class="flex w-full">
        <div class="flex-1">
          <h2 class="text-2xl font-semibold font-rajdhani uppercase mb-4 dark:text-white">
            {$LL.battles()}
          </h2>
        </div>
        <div class="flex-1 text-right">
          {#if isTeamMember}
            <SolidButton onClick={toggleCreateBattle}>{$LL.battleCreate()}</SolidButton>
          {/if}
        </div>
      </div>

      <div class="flex flex-wrap">
        <BoxList
          items={battles}
          itemType="battle"
          pageRoute={appRoutes.game}
          joinBtnText={$LL.battleJoin()}
          {isAdmin}
          toggleRemove={toggleRemoveBattle}
        />
        {#if battleCount > previewLimit}
          <div class="w-full px-4 pt-2">
            <a
              href={`${AppConfig.PathPrefix}/${currentPageUrl}/games`}
              data-testid="team-view-all-games"
              class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600 font-semibold"
            >
              {$LL.viewAllPokerSessions()}
            </a>
          </div>
        {/if}
      </div>
    </div>

    {#if showCreateBattle}
      <Modal closeModal={toggleCreateBattle}>
        <CreateBattle apiPrefix={teamPrefix} {teamId} {notifications} {router} {xfetch} />
      </Modal>
    {/if}
  {/if}

  {#if visible('retro')}
    <div class="w-full mb-6 lg:mb-8">
      <div class="flex w-full">
        <div class="flex-1">
          <h2 class="text-2xl font-semibold font-rajdhani uppercase mb-4 dark:text-white">
            {$LL.retros()}
          </h2>
        </div>
        <div class="flex-1 text-right">
          {#if isTeamMember}
            <SolidButton onClick={toggleCreateRetro}>{$LL.createRetro()}</SolidButton>
          {/if}
        </div>
      </div>

      <div class="flex flex-wrap">
        <BoxList
          items={retros}
          itemType="retro"
          pageRoute={appRoutes.retro}
          joinBtnText={$LL.joinRetro()}
          {isAdmin}
          toggleRemove={toggleRemoveRetro}
          showOwner={false}
        />
        {#if retroCount > previewLimit}
          <div class="w-full px-4 pt-2">
            <a
              href={`${AppConfig.PathPrefix}/${currentPageUrl}/retros`}
              data-testid="team-view-all-retros"
              class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600 font-semibold"
            >
              {$LL.viewAllRetros()}
            </a>
          </div>
        {/if}
      </div>

      {#if retroTrends}
        <div class="w-full pt-4 px-4">
          <h3 class="text-xl font-semibold font-rajdhani uppercase mb-4 dark:text-white">{$LL.retroTrends()}</h3>
          <RetroTrendsView trends={retroTrends} />
        </div>
      {/if}

      <div class="w-full pt-4 px-4">
        <RetroFollowThrough {xfetch} {notifications} {teamPrefix} workItems={AppConfig.FeatureProject && visible('projects')} />
      </div>
    </div>

    {#if showCreateRetro}
      <Modal closeModal={toggleCreateRetro}>
        <CreateRetro apiPrefix={teamPrefix} {teamId} {notifications} {router} {xfetch} />
      </Modal>
    {/if}
  {/if}

  {#if visible('storyboard')}
    <div class="w-full mb-6 lg:mb-8">
      <div class="flex w-full">
        <div class="flex-1">
          <h2 class="text-2xl font-semibold font-rajdhani uppercase mb-4 dark:text-white">
            {$LL.storyboards()}
          </h2>
        </div>
        <div class="flex-1 text-right">
          {#if isTeamMember}
            <SolidButton onClick={toggleCreateStoryboard}>{$LL.createStoryboard()}</SolidButton>
          {/if}
        </div>
      </div>

      <div class="flex flex-wrap">
        <BoxList
          items={storyboards}
          itemType="storyboard"
          pageRoute={appRoutes.storyboard}
          joinBtnText={$LL.joinStoryboard()}
          {isAdmin}
          toggleRemove={toggleRemoveStoryboard}
          showOwner={false}
        />
        {#if storyboardCount > previewLimit}
          <div class="w-full px-4 pt-2">
            <a
              href={`${AppConfig.PathPrefix}/${currentPageUrl}/storyboards`}
              data-testid="team-view-all-storyboards"
              class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600 font-semibold"
            >
              {$LL.viewAllStoryboards()}
            </a>
          </div>
        {/if}
      </div>
    </div>

    {#if showCreateStoryboard}
      <Modal closeModal={toggleCreateStoryboard}>
        <CreateStoryboard
          apiPrefix={teamPrefix}
          scope={'team'}
          {teamId}
          organizationId={organization.id}
          subscribed={team.subscribed || organization.subscribed}
          {notifications}
          {router}
          {xfetch}
        />
      </Modal>
    {/if}
  {/if}

  {#if showRemoveBattle}
    <DeleteConfirmation
      toggleDelete={toggleRemoveBattle(null)}
      handleDelete={handleBattleRemove}
      permanent={false}
      confirmText={$LL.removeBattleConfirmText()}
      confirmBtnText={$LL.removeBattle()}
    />
  {/if}

  {#if showRemoveRetro}
    <DeleteConfirmation
      toggleDelete={toggleRemoveRetro(null)}
      handleDelete={handleRetroRemove}
      permanent={false}
      confirmText={$LL.removeRetroConfirmText()}
      confirmBtnText={$LL.removeRetro()}
    />
  {/if}

  {#if showRemoveStoryboard}
    <DeleteConfirmation
      toggleDelete={toggleRemoveStoryboard(null)}
      handleDelete={handleStoryboardRemove}
      permanent={false}
      confirmText={$LL.removeStoryboardConfirmText()}
      confirmBtnText={$LL.removeStoryboard()}
    />
  {/if}

  {#if showRetroActionEdit}
    <ActionItemEdit
      toggleEdit={toggleRetroActionEdit(null)}
      handleEdit={handleRetroActionEdit}
      handleDelete={handleRetroActionDelete}
      action={selectedAction}
    />
  {/if}

  {#if showRetroActionAssignees}
    <ActionItemAssignees
      {xfetch}
      {notifications}
      toggleAssignees={toggleRetroActionAssignees(null)}
      assignableUsers={users}
      action={selectedAction}
      handleAssigneeAdd={handleRetroActionAssigneeAdd}
      handleAssigneeRemove={handleRetroActionAssigneeRemove}
    />
  {/if}

  {#if showRetroActionComments}
    <ActionComments
      toggleComments={toggleRetroActionComments(null)}
      actions={retroActions}
      {users}
      selectedActionId={selectedRetroAction ?? ''}
      {getRetrosActions}
      {xfetch}
      {notifications}
      {isAdmin}
    />
  {/if}
</TeamPageLayout>
