<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes, AppConfig } from '../../config';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import CreateBattle from '../../components/poker/CreatePokerGame.svelte';
  import CreateRetro from '../../components/retro/CreateRetro.svelte';
  import CreateStoryboard from '../../components/storyboard/CreateStoryboard.svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import BoxList from '../../components/BoxList.svelte';
  import LL from '../../i18n/i18n-svelte';
  import Modal from '../../components/global/Modal.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import AddExistingSession from '../../components/project/AddExistingSession.svelte';
  import type { ProjectMeta, ProjectTeam } from '../../types/project';
  import ProjectDetails from '../../components/project/ProjectDetails.svelte';
  import CreateProject from '../../components/project/CreateProject.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';

  const { FeaturePoker, FeatureRetro, FeatureStoryboard } = AppConfig;

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  // Basic project state
  let project = $state({
    id: '',
    projectKey: '',
    name: '',
    description: '',
    organizationId: '',
    departmentId: '',
    teamId: '',
    isPublic: false,
  });

  const apiPrefix = '/api';

  const battlesPageLimit = 1000;
  const retrosPageLimit = 1000;
  const storyboardsPageLimit = 1000;

  let projectPrefix = $derived(`${apiPrefix}/projects/${projectId}`);
  let isProjectAdmin = $state(false);

  $effect(() => {
    project.id = projectId;
  });
  let showCreateBattle = $state(false);
  let showCreateRetro = $state(false);
  let showCreateStoryboard = $state(false);
  let showRemoveBattle = $state(false);
  let showRemoveRetro = $state(false);
  let showRemoveStoryboard = $state(false);
  let removeBattleId = $state<string | null>(null);
  let removeRetroId = $state<string | null>(null);
  let removeStoryboardId = $state<string | null>(null);
  let battles = $state([]);
  let retros = $state([]);
  let storyboards = $state([]);
  let battlesPage = $state(1);
  let retrosPage = $state(1);
  let storyboardsPage = $state(1);

  // set when the project can't be used without a subscription, invited members don't need one of their own
  let subscriptionRequired = $state(false);
  let addExisting = $state<'poker' | 'retros' | 'storyboards' | null>(null);

  const refreshSessions = { poker: getBattles, retros: getRetros, storyboards: getStoryboards };

  function toggleAddExisting(kind: typeof addExisting) {
    addExisting = kind;
  }

  function handleSessionAdded() {
    if (addExisting) {
      refreshSessions[addExisting]();
    }
    addExisting = null;
  }

  let projectTeams = $state<ProjectTeam[]>([]);
  const usableTeams = $derived(projectTeams.filter(team => team.canUse));

  // organization and department projects offer their teams when creating a session
  function getProjectTeams() {
    if (project.teamId || !(project.organizationId || project.departmentId)) {
      return;
    }
    xfetch(`${projectPrefix}/teams`)
      .then(res => res.json())
      .then(function (result) {
        projectTeams = result.data;
      })
      .catch(function () {
        notifications.danger($LL.projectTeamsError());
      });
  }

  let meta = $state<Partial<ProjectMeta>>({});
  let showSettings = $state(false);

  // a project is edited through the entity that owns it
  const ownerPrefix = $derived.by(() => {
    if (project.teamId) {
      return `${apiPrefix}/teams/${project.teamId}`;
    }
    const organizationPrefix = `${apiPrefix}/organizations/${meta.organization?.id}`;

    return project.departmentId ? `${organizationPrefix}/departments/${project.departmentId}` : organizationPrefix;
  });

  function toggleSettings() {
    showSettings = !showSettings;
  }

  function handleSettingsSaved() {
    showSettings = false;
    getProject();
  }

  function getProject() {
    xfetch(projectPrefix)
      .then(res => res.json())
      .then(result => {
        const data = result?.data || result;
        if (data) {
          project = { ...project, ...data };
          isProjectAdmin = result?.meta?.role.toLowerCase() === 'admin' || validateUserIsAdmin($user);
          meta = result?.meta ?? {};
        }
        getProjectTeams();
        getBattles();
        getRetros();
        getStoryboards();
      })
      .catch(async error => {
        const reason = await error?.[1]?.json?.().catch(() => null);
        if (reason?.error?.includes('SUBSCRIPTION_REQUIRED')) {
          subscriptionRequired = true;
          return;
        }
        notifications.danger($LL.projectGetError());
      });
  }

  function getBattles() {
    if (FeaturePoker) {
      const battlesOffset = (battlesPage - 1) * battlesPageLimit;
      xfetch(`${projectPrefix}/poker?limit=${battlesPageLimit}&offset=${battlesOffset}`)
        .then(res => res.json())
        .then(function (result) {
          battles = result.data;
        })
        .catch(function () {
          notifications.danger($LL.teamGetBattlesError());
        });
    }
  }

  function getRetros() {
    if (FeatureRetro) {
      const retrosOffset = (retrosPage - 1) * retrosPageLimit;
      xfetch(`${projectPrefix}/retros?limit=${retrosPageLimit}&offset=${retrosOffset}`)
        .then(res => res.json())
        .then(function (result) {
          retros = result.data;
        })
        .catch(function () {
          notifications.danger($LL.teamGetRetrosError());
        });
    }
  }

  function getStoryboards() {
    if (FeatureStoryboard) {
      const storyboardsOffset = (storyboardsPage - 1) * storyboardsPageLimit;
      xfetch(`${projectPrefix}/storyboards?limit=${storyboardsPageLimit}&offset=${storyboardsOffset}`)
        .then(res => res.json())
        .then(function (result) {
          storyboards = result.data;
        })
        .catch(function () {
          notifications.danger($LL.teamGetStoryboardsError());
        });
    }
  }

  function handleBattleRemove() {
    xfetch(`${projectPrefix}/poker/${removeBattleId}`, { method: 'DELETE' })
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
    xfetch(`${projectPrefix}/retros/${removeRetroId}`, { method: 'DELETE' })
      .then(function () {
        toggleRemoveRetro(null)();
        notifications.success($LL.retroRemoveSuccess());
        getRetros();
      })
      .catch(function () {
        notifications.danger($LL.retroRemoveError());
      });
  }

  function handleStoryboardRemove() {
    xfetch(`${projectPrefix}/storyboards/${removeStoryboardId}`, {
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

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    getProject();
  });
</script>

<svelte:head>
  <title>{$LL.project()} {project.name} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="project" {projectId}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <div class="flex flex-wrap items-start justify-between gap-4 mb-2">
      <h1 class="text-3xl font-semibold font-rajdhani dark:text-white break-words" data-testid="project-title">
        {$LL.project()}
        {project.name}
      </h1>
      {#if meta.canManage}
        <HollowButton onClick={toggleSettings} testid="project-settings">{$LL.projectSettings()}</HollowButton>
      {/if}
    </div>
    <ProjectDetails {meta} description={project.description} />

    {#if showSettings}
      <CreateProject
        toggleUpdate={toggleSettings}
        handleUpdate={handleSettingsSaved}
        projectId={project.id}
        projectKey={project.projectKey}
        projectName={project.name}
        description={project.description}
        isPublic={project.isPublic}
        organizationId={project.teamId ? '' : (meta.organization?.id ?? '')}
        departmentId={project.departmentId ?? ''}
        teamId={project.teamId ?? ''}
        apiPrefix={ownerPrefix}
        {xfetch}
        {notifications}
      />
    {/if}

    <!-- Subscription Required if enabled -->
    {#if subscriptionRequired}
      <FeatureSubscribeBanner salesPitch={$LL.projectSubscriptionRequired()} />
    {:else}
      {#if FeaturePoker}
        <div class="w-full mb-6 lg:mb-8">
          <div class="flex w-full">
            <div class="flex-1">
              <h2 class="text-2xl font-semibold font-rajdhani uppercase mb-4 dark:text-white">
                {$LL.battles()}
              </h2>
            </div>
            <div class="flex-1 text-right">
              <HollowButton onClick={() => toggleAddExisting('poker')} testid="poker-add-existing">
                {$LL.projectAddExisting()}
              </HollowButton>
              <SolidButton onClick={toggleCreateBattle}>{$LL.battleCreate()}</SolidButton>
            </div>
          </div>

          <div class="flex flex-wrap">
            <BoxList
              items={battles}
              itemType="battle"
              pageRoute={appRoutes.game}
              joinBtnText={$LL.battleJoin()}
              isAdmin={isProjectAdmin}
              toggleRemove={toggleRemoveBattle}
            />
          </div>
        </div>

        {#if showCreateBattle}
          <Modal closeModal={toggleCreateBattle}>
            <CreateBattle apiPrefix={projectPrefix} scope={'project'} projectTeams={usableTeams} {notifications} {router} {xfetch} />
          </Modal>
        {/if}
      {/if}

      {#if FeatureRetro}
        <div class="w-full mb-6 lg:mb-8">
          <div class="flex w-full">
            <div class="flex-1">
              <h2 class="text-2xl font-semibold font-rajdhani uppercase mb-4 dark:text-white">
                {$LL.retros()}
              </h2>
            </div>
            <div class="flex-1 text-right">
              <HollowButton onClick={() => toggleAddExisting('retros')} testid="retros-add-existing">
                {$LL.projectAddExisting()}
              </HollowButton>
              <SolidButton onClick={toggleCreateRetro}>{$LL.createRetro()}</SolidButton>
            </div>
          </div>

          <div class="flex flex-wrap">
            <BoxList
              items={retros}
              itemType="retro"
              pageRoute={appRoutes.retro}
              joinBtnText={$LL.joinRetro()}
              isAdmin={isProjectAdmin}
              toggleRemove={toggleRemoveRetro}
              showOwner={false}
            />
          </div>
        </div>
        {#if showCreateRetro}
          <Modal closeModal={toggleCreateRetro}>
            <CreateRetro apiPrefix={projectPrefix} scope={'project'} projectTeams={usableTeams} {notifications} {router} {xfetch} />
          </Modal>
        {/if}
      {/if}

      {#if FeatureStoryboard}
        <div class="w-full mb-6 lg:mb-8">
          <div class="flex w-full">
            <div class="flex-1">
              <h2 class="text-2xl font-semibold font-rajdhani uppercase mb-4 dark:text-white">
                {$LL.storyboards()}
              </h2>
            </div>
            <div class="flex-1 text-right">
              <HollowButton onClick={() => toggleAddExisting('storyboards')} testid="storyboards-add-existing">
                {$LL.projectAddExisting()}
              </HollowButton>
              <SolidButton onClick={toggleCreateStoryboard}>{$LL.createStoryboard()}</SolidButton>
            </div>
          </div>

          <div class="flex flex-wrap">
            <BoxList
              items={storyboards}
              itemType="storyboard"
              pageRoute={appRoutes.storyboard}
              joinBtnText={$LL.joinStoryboard()}
              isAdmin={isProjectAdmin}
              toggleRemove={toggleRemoveStoryboard}
              showOwner={false}
            />
          </div>
        </div>

        {#if showCreateStoryboard}
          <Modal closeModal={toggleCreateStoryboard}>
            <CreateStoryboard
              apiPrefix={projectPrefix}
              scope={'project'}
              projectTeams={usableTeams}
              organizationId={project.organizationId ?? ''}
              teamId={project.teamId ?? ''}
              subscribed={true}
              {notifications}
              {router}
              {xfetch}
            />
          </Modal>
        {/if}
      {/if}
    {/if}

    {#if addExisting}
      <AddExistingSession
        {xfetch}
        {notifications}
        sessionsEndpoint={`${projectPrefix}/linkable-${addExisting}`}
        linkPrefix={`${projectPrefix}/${addExisting}`}
        toggleClose={() => toggleAddExisting(null)}
        onAdded={handleSessionAdded}
      />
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
  </div>
</ProjectPageLayout>
