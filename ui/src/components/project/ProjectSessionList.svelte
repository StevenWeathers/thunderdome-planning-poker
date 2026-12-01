<script lang="ts">
  import { onMount } from 'svelte';
  import AddExistingSession from './AddExistingSession.svelte';
  import BoxList from '../BoxList.svelte';
  import CreateBattle from '../poker/CreatePokerGame.svelte';
  import CreateRetro from '../retro/CreateRetro.svelte';
  import CreateStoryboard from '../storyboard/CreateStoryboard.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectTeam } from '../../types/project';
  import type { SessionKind, SessionProject } from './projectSessions';

  interface Props {
    kind: SessionKind;
    projectId: string;
    project: SessionProject;
    /** the teams a new session can belong to */
    teams: ProjectTeam[];
    viewOnly?: boolean;
    isAdmin?: boolean;
    /** only the newest one with a link to the rest, instead of a page of them all */
    preview?: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    router: any;
  }

  let {
    kind,
    projectId,
    project,
    teams,
    viewOnly = false,
    isAdmin = false,
    preview = false,
    xfetch,
    notifications,
    router,
  }: Props = $props();

  const PAGE_LIMIT = 20;
  const projectPrefix = $derived(`/api/projects/${projectId}`);

  type Session = { id: string; name: string };

  const kinds = {
    poker: {
      title: () => $LL.battles(),
      create: () => $LL.battleCreate(),
      join: () => $LL.battleJoin(),
      route: appRoutes.game,
      itemType: 'battle',
      remove: () => $LL.removeBattle(),
      removeConfirm: () => $LL.removeBattleConfirmText(),
      removed: () => $LL.battleRemoveSuccess(),
      removeError: () => $LL.battleRemoveError(),
      loadError: () => $LL.teamGetBattlesError(),
    },
    retros: {
      title: () => $LL.retros(),
      create: () => $LL.createRetro(),
      join: () => $LL.joinRetro(),
      route: appRoutes.retro,
      itemType: 'retro',
      remove: () => $LL.removeRetro(),
      removeConfirm: () => $LL.removeRetroConfirmText(),
      removed: () => $LL.retroRemoveSuccess(),
      removeError: () => $LL.retroRemoveError(),
      loadError: () => $LL.teamGetRetrosError(),
    },
    storyboards: {
      title: () => $LL.storyboards(),
      create: () => $LL.createStoryboard(),
      join: () => $LL.joinStoryboard(),
      route: appRoutes.storyboard,
      itemType: 'storyboard',
      remove: () => $LL.removeStoryboard(),
      removeConfirm: () => $LL.removeStoryboardConfirmText(),
      removed: () => $LL.storyboardRemoveSuccess(),
      removeError: () => $LL.storyboardRemoveError(),
      loadError: () => $LL.teamGetStoryboardsError(),
    },
  };
  const text = $derived(kinds[kind]);

  let sessions = $state<Session[]>([]);
  let more = $state(false);
  let loaded = $state(false);
  let showCreate = $state(false);
  let showAddExisting = $state(false);
  let removeId = $state<string | null>(null);

  // a slower, older response must not replace a newer one
  let request = 0;

  /** loads the sessions from the offset on, keeping those before it */
  function getSessions(offset = 0, wanted = preview ? 1 : PAGE_LIMIT) {
    const current = ++request;
    // one more than shown tells whether there are others
    xfetch(`${projectPrefix}/${kind}?limit=${wanted + 1}&offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        const page: Session[] = result.data.slice(0, wanted);
        sessions = offset
          ? [...sessions, ...page.filter(session => !sessions.some(have => have.id === session.id))]
          : page;
        more = result.data.length > wanted;
        loaded = true;
      })
      .catch(() => {
        notifications.danger(text.loadError());
      });
  }

  // keeps as many as were shown
  const reload = () => getSessions(0, preview ? 1 : Math.max(sessions.length, PAGE_LIMIT));

  function handleRemove() {
    const id = removeId;
    removeId = null;
    xfetch(`${projectPrefix}/${kind}/${id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success(text.removed());
        reload();
      })
      .catch(() => {
        notifications.danger(text.removeError());
      });
  }

  function handleAdded() {
    showAddExisting = false;
    reload();
  }

  onMount(() => getSessions());
</script>

<section class="w-full mb-6 lg:mb-8" aria-labelledby="project-{kind}" data-testid="project-{kind}">
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
    <div class="flex flex-wrap items-baseline gap-3">
      <svelte:element
        this={preview ? 'h2' : 'h1'}
        id="project-{kind}"
        class="{preview ? 'text-2xl' : 'text-3xl'} font-semibold font-rajdhani uppercase dark:text-white"
      >
        {text.title()}
      </svelte:element>
      {#if preview}
        <a
          class="font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
          href="{appRoutes.projects}/{projectId}/{kind}"
          data-testid="project-{kind}-all"
        >
          {$LL.projectSeeAll()}
        </a>
      {/if}
    </div>
    {#if !viewOnly}
      <div class="flex flex-wrap gap-2">
        <HollowButton onClick={() => (showAddExisting = true)} testid="{kind}-add-existing">
          {$LL.projectAddExisting()}
        </HollowButton>
        <SolidButton onClick={() => (showCreate = true)}>{text.create()}</SolidButton>
      </div>
    {/if}
  </div>

  {#if loaded && sessions.length === 0}
    <p class="text-gray-600 dark:text-gray-400">{$LL.myWorkEmpty()}</p>
  {/if}
  <div class="flex flex-wrap">
    <BoxList
      items={sessions}
      itemType={text.itemType}
      pageRoute={text.route}
      joinBtnText={text.join()}
      {isAdmin}
      toggleRemove={(id: string) => () => (removeId = id)}
      showOwner={kind === 'poker'}
    />
  </div>
  {#if !preview && more}
    <div class="mt-2 text-center">
      <HollowButton onClick={() => getSessions(sessions.length, PAGE_LIMIT)} testid="load-more">
        {$LL.projectLoadMore()}
      </HollowButton>
    </div>
  {/if}
</section>

{#if showCreate}
  <Modal closeModal={() => (showCreate = false)}>
    {#if kind === 'poker'}
      <CreateBattle
        apiPrefix={projectPrefix}
        scope={'project'}
        projectTeams={teams}
        {notifications}
        {router}
        {xfetch}
      />
    {:else if kind === 'retros'}
      <CreateRetro
        apiPrefix={projectPrefix}
        scope={'project'}
        projectTeams={teams}
        {notifications}
        {router}
        {xfetch}
      />
    {:else}
      <CreateStoryboard
        apiPrefix={projectPrefix}
        scope={'project'}
        projectTeams={teams}
        organizationId={project.organizationId ?? ''}
        teamId={project.teamId ?? ''}
        subscribed={true}
        {notifications}
        {router}
        {xfetch}
      />
    {/if}
  </Modal>
{/if}

{#if showAddExisting}
  <AddExistingSession
    {xfetch}
    {notifications}
    sessionsEndpoint={`${projectPrefix}/linkable-${kind}`}
    linkPrefix={`${projectPrefix}/${kind}`}
    toggleClose={() => (showAddExisting = false)}
    onAdded={handleAdded}
  />
{/if}

{#if removeId}
  <DeleteConfirmation
    toggleDelete={() => (removeId = null)}
    handleDelete={handleRemove}
    permanent={false}
    confirmText={text.removeConfirm()}
    confirmBtnText={text.remove()}
  />
{/if}
