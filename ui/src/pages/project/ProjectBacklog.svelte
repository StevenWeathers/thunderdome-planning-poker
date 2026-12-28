<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { featureEnabled } from '../../components/project/projectFeatures';
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { guidePath } from '../../components/guides/guides';
  import ProgressBar from '../../components/workitem/ProgressBar.svelte';
  import ChildrenOffer from '../../components/workitem/ChildrenOffer.svelte';
  import PlanList from '../../components/sprint/PlanList.svelte';
  import ItemListKeys from '../../components/workitem/ItemListKeys.svelte';
  import SprintForm from '../../components/sprint/SprintForm.svelte';
  import StartSprint from '../../components/sprint/StartSprint.svelte';
  import {
    startAfterCooldown,
    nextStart,
    today,
    defaultCooldownWeeks,
    defaultSprintWeeks,
    defaultCycleWeeks,
    cooldownSprint,
    cooldownValue,
    openCooldowns,
  } from '../../components/sprint/cooldown';
  import CompleteSprint from '../../components/sprint/CompleteSprint.svelte';
  import SprintRetroOffer from '../../components/sprint/SprintRetroOffer.svelte';
  import { completeSprint } from '../../components/sprint/completeSprint';
  import BulkEditItems from '../../components/workitem/BulkEditItems.svelte';
  import CreateGameFromItems from '../../components/workitem/CreateGameFromItems.svelte';
  import { itemsToEstimate } from '../../components/workitem/gameItems';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import { childrenToMove } from '../../components/workitem/childrenToMove';
  import { itemPageSize, loadItems, type ItemList } from '../../components/workitem/loadItems';
  import { formatReleaseDate } from '../../components/release/releases';
  import { emptyLookups, loadProjectItemContext } from '../../components/workitem/projectItems';
  import {
    apiErrorCode,
    canMoveStatus,
    parseDefinitionUnmet,
    sendWithDefinitionOverride,
    workflowErrorMessage,
  } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Sprint, SprintCompletion } from '../../types/sprint';
  import type { Release } from '../../types/release';
  import type { ItemAssignee, ItemLookups, ItemWorkflow, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  const viewOnly = $derived(meta.role === 'VIEWER');
  provideViewOnly(() => viewOnly);
  let lookups = $state<ItemLookups>(emptyLookups());
  let workflows = $state<ItemWorkflow[]>([]);
  let backlogStatusIds = $state<string[]>([]);
  let users = $state<ItemAssignee[]>([]);
  let labels = $state<string[]>([]);
  let releases = $state<Release[]>([]);
  let sprints = $state<Sprint[]>([]);
  // the items of each open sprint by its ID, of the backlog under an empty one and, when split off it, of those ready
  let lists = $state<Record<string, ItemList>>({});
  // how many items of each list have been asked for, so that a reload keeps what was shown
  const wanted: Record<string, number> = {};
  let ready = $state(false);
  let showCreate = $state(false);
  let editing = $state<Sprint | null>(null);
  let starting = $state<Sprint | null>(null);
  let completing = $state<Sprint | null>(null);
  // the sprint just completed, whose retro is offered
  let retroOffer = $state<Sprint | null>(null);
  let deleting = $state<Sprint | null>(null);
  // the sprint or backlog a Planning Poker game is being made from
  let estimating = $state<{ items: WorkItem[]; name: string } | null>(null);
  // the IDs of the items chosen to change together
  let chosenIds = $state<string[]>([]);
  let showBulkEdit = $state(false);
  // whether the project scores its work, which the backlog can then be ranked by
  let scoring = $state(false);
  let ranking = $state(false);
  // the items under a moved one that could follow it
  let offer = $state<{ itemIds: string[]; sprintId: string; name: string } | null>(null);

  const sprinting = $derived(featureEnabled(meta.disabledFeatures, 'sprints'));
  const cycling = $derived(featureEnabled(meta.disabledFeatures, 'cycles'));
  const defaultDays = $derived(
    7 * (cycling ? (meta.cycleWeeks ?? defaultCycleWeeks) : (meta.sprintWeeks ?? defaultSprintWeeks)),
  );
  // without a backlog the page plans sprints only
  const backlogged = $derived(featureEnabled(meta.disabledFeatures, 'backlog'));
  const title = $derived(backlogged ? $LL.backlog() : $PL.projectFeatureSprints());
  const coolingDown = $derived(featureEnabled(meta.disabledFeatures, 'cooldown'));
  const suggestStart = $derived(
    coolingDown
      ? (teamId: string, sprintId = '') =>
          startAfterCooldown(sprints, { id: sprintId, teamId }, meta.cooldownWeeks ?? defaultCooldownWeeks, today())
      : undefined,
  );
  const suggestNewStart = $derived((teamId: string) =>
    nextStart(sprints, teamId, coolingDown ? (meta.cooldownWeeks ?? defaultCooldownWeeks) : 0, today()),
  );
  // the cooldowns that can still be planned, each listed with its sprint
  const cooldowns = $derived(openCooldowns(sprints, coolingDown).filter(inView));
  const cooldownName = (sprint: Sprint) => $LL.cooldownAfter({ name: sprint.name });
  const canEstimate = $derived(AppConfig.FeaturePoker && featureEnabled(meta.disabledFeatures, 'poker'));
  const isAdmin = $derived(meta.role === 'ADMIN' || validateUserIsAdmin($user));
  // the sprints of one team, all when empty, grouped by team with those of the whole project first
  let teamView = $state('');
  const teamNames = $derived(
    [...new Map(sprints.filter(sprint => sprint.teamId).map(sprint => [sprint.teamId!, sprint.teamName]))].sort((a, b) =>
      a[1].localeCompare(b[1]),
    ),
  );
  const inView = (sprint: Sprint) => !teamView || (teamView === 'none' ? !sprint.teamId : sprint.teamId === teamView);
  const open = $derived(
    sprints
      .filter(sprint => sprint.state !== 'completed' && inView(sprint))
      .sort((a, b) => (a.teamName || '').localeCompare(b.teamName || '')),
  );
  const completed = $derived(sprints.filter(sprint => sprint.state === 'completed' && inView(sprint)));
  // one sprint runs at a time for each team, and one for those without
  const runningFor = (sprint: Sprint) =>
    sprints.some(other => other.state === 'active' && (other.teamId ?? '') === (sprint.teamId ?? ''));
  const planned = $derived(sprints.filter(sprint => sprint.state === 'planned'));
  // without a sprint to commit work to, its status does: the backlog is split from what is ready to start
  const readySection = 'ready';
  const isSplit = (found: Sprint[], statusIds: string[]) =>
    statusIds.length > 0 && found.every(sprint => sprint.state === 'completed');
  const split = $derived(isSplit(sprints, backlogStatusIds));
  const destinations = (current: string) =>
    [
      ...open.map(sprint => ({ id: sprint.id, name: sprint.name })),
      ...cooldowns.map(sprint => ({ id: cooldownValue(sprint.id), name: cooldownName(sprint) })),
      ...(split ? [{ id: readySection, name: $LL.backlogReady() }] : []),
      ...(backlogged ? [{ id: '', name: $LL.backlog() }] : []),
    ].filter(destination => destination.id !== current);

  // a slower, older response must not replace a newer one
  let request = 0;

  function refresh() {
    const current = ++request;
    const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

    return Promise.all([data('/sprints'), data('/board-settings')])
      .then(async ([result, settings]) => {
        // with sprints off everything unfinished is in the backlog, including what a sprint was left with
        const found: Sprint[] = sprinting ? result.data : [];
        // pitches that aren't bet on are not yet work to plan
        const shaped = featureEnabled(meta.disabledFeatures, 'pitches') ? '&hideUnbetPitches=true' : '';
        const unfinished = `${sprinting ? 'backlog=true' : 'open=true'}${shaped}`;
        const statusIds: string[] = backlogged ? (settings.data?.backlogStatusIds ?? []) : [];
        const splitting = isSplit(found, statusIds);
        const sections = [
          ...found.filter(sprint => sprint.state !== 'completed').map(sprint => sprint.id),
          ...openCooldowns(found, coolingDown).map(sprint => cooldownValue(sprint.id)),
          ...(splitting ? [readySection] : []),
          ...(backlogged ? [''] : []),
        ];
        const query = (id: string) => {
          if (id === readySection) {
            return `${unfinished}&stage=ready`;
          }
          if (cooldownSprint(id)) {
            return `cooldownSprintId=${cooldownSprint(id)}${shaped}`;
          }
          if (id) {
            return `sprintId=${id}${shaped}`;
          }

          return splitting ? `${unfinished}&stage=backlog` : unfinished;
        };
        const answers = await Promise.all(sections.map(id => loadItems(xfetch, projectPrefix, query(id), wanted[id])));
        if (current !== request) {
          return;
        }
        sprints = found;
        backlogStatusIds = statusIds;
        lists = Object.fromEntries(sections.map((id, index) => [id, answers[index]]));
        ready = true;
      })
      .catch(() => {
        notifications.danger($PL.sprintError());
      });
  }

  const sprintFailure = async (error: unknown, fallback: string) => {
    const code = await apiErrorCode(error);
    if (code === 'SPRINT_COMPLETED') {
      notifications.danger($PL.sprintClosedError());
    } else if (code === 'SPRINT_ACTIVE') {
      notifications.danger($PL.sprintOtherActive());
    } else if (code === 'ITEM_LOCKED') {
      notifications.warning($LL.workItemInUse());
    } else if (parseDefinitionUnmet(code) || code.startsWith('BOARD_COLUMN_FULL:')) {
      notifications.danger(workflowErrorMessage(code, $LL));
    } else {
      notifications.danger(fallback);
    }
  };

  /** runs a change, then shows what it left, which also puts back anything that couldn't move */
  function change(path: string, method: string, body: object | undefined, done: string, failed: string) {
    return sendWithDefinitionOverride(
      headers => xfetch(`${projectPrefix}${path}`, { method, body, headers }),
      isAdmin,
      $LL,
    )
      .then(() => {
        if (done) {
          notifications.success(done);
        }
      })
      .catch(error => sprintFailure(error, failed))
      .then(refresh);
  }

  function loadMore(section: string) {
    wanted[section] = (wanted[section] ?? itemPageSize) + itemPageSize;
    refresh();
  }

  const allItems = () => Object.values(lists).flatMap(list => list.items);
  const chosen = $derived(Object.values(lists).flatMap(list => list.items).filter(item => chosenIds.includes(item.id)));

  function handleSelect(item: WorkItem, checked: boolean) {
    chosenIds = checked ? [...chosenIds, item.id] : chosenIds.filter(id => id !== item.id);
  }

  // what was chosen is out of date once changed, so the selection starts over
  function handleBulkSaved() {
    showBulkEdit = false;
    chosenIds = [];
    refresh();
    xfetch(`${projectPrefix}/item-labels`)
      .then(res => res.json())
      .then(result => {
        labels = result.data;
      })
      .catch(() => {
        // suggestions are only a help
      });
  }

  /** offers to bring along what is under an item that changed sprint */
  function offerChildren(item: WorkItem, to: string) {
    const children = allItems().filter(other => other.parentId === item.id);
    const following = childrenToMove(children, item.sprintId ?? null, to || null, 'sprintId');
    if (following.length) {
      const name = sprints.find(sprint => sprint.id === to)?.name ?? '';
      offer = { itemIds: following.map(child => child.id), sprintId: to, name };
    }
  }

  /** commits to an item, or takes that back, by giving it a status of the other kind */
  function moveStage(item: WorkItem, to: string, afterId: string, beforeId: string) {
    const status = lookups.statuses.find(
      entry =>
        entry.category === 'todo' &&
        !entry.hidden &&
        backlogStatusIds.includes(entry.id) === (to !== readySection) &&
        canMoveStatus(workflows, item.typeId, item.statusId, entry.id),
    );
    if (!status) {
      notifications.danger($LL.workItemTransitionNotAllowed());
      refresh();
      return;
    }
    sendWithDefinitionOverride(
      headers =>
        xfetch(`${projectPrefix}/items/${item.id}/move`, {
          method: 'PUT',
          body: { statusId: status.id, afterId, beforeId },
          headers,
        }),
      isAdmin,
      $LL,
    )
      .catch(async error => {
        const message = workflowErrorMessage(await apiErrorCode(error), $LL);
        notifications.danger(message || $LL.workItemRankError());
      })
      .then(refresh);
  }

  function moveItem(item: WorkItem, to: string, afterId = '', beforeId = '') {
    const cooldown = cooldownSprint(to);
    if (split && !cooldown && !item.cooldownSprintId) {
      moveStage(item, to, afterId, beforeId);
      return;
    }
    if (!cooldown) {
      offerChildren(item, to);
    }
    const target = cooldown ? { cooldownSprintId: cooldown } : { sprintId: to === readySection ? '' : to };
    change(
      '/item-sprint',
      'PUT',
      { itemIds: [item.id], ...target, includeChildren: false, afterId, beforeId },
      '',
      $PL.sprintItemsError(),
    );
  }

  function handleDrop(section: string, itemId: string, afterId: string, beforeId: string) {
    // within its own list only the order changes
    if (lists[section]?.items.some(item => item.id === itemId)) {
      change(`/items/${itemId}/rank`, 'PUT', { afterId, beforeId }, '', $LL.workItemRankError());
      return;
    }
    const item = allItems().find(other => other.id === itemId);
    if (item) {
      moveItem(item, section, afterId, beforeId);
    }
  }

  function moveChildren() {
    if (!offer) {
      return;
    }
    const { itemIds, sprintId } = offer;
    offer = null;
    change(
      '/item-sprint',
      'PUT',
      { itemIds, sprintId, includeChildren: true },
      $PL.sprintItemsUpdated(),
      $PL.sprintItemsError(),
    );
  }

  function start(startDate: string, endDate: string) {
    const sprint = starting!;
    starting = null;
    change(`/sprints/${sprint.id}/start`, 'POST', { startDate, endDate }, $PL.sprintStarted(), $PL.sprintSaveError());
  }

  function complete(completion: SprintCompletion) {
    const sprint = completing!;
    completing = null;
    completeSprint(xfetch, `${projectPrefix}/sprints/${sprint.id}`, completion)
      .then(kept => {
        notifications.success($PL.sprintCompletedMessage());
        if (AppConfig.FeatureRetro && featureEnabled(meta.disabledFeatures, 'retros')) {
          retroOffer = sprint;
        }
        if (kept.length) {
          const items = kept.map(item => item.itemKey).join(', ');
          const refused = backlogged ? $PL.sprintDropRefused : $PL.sprintDropRefusedUnplanned;
          notifications.warning(refused({ items }), 15000);
        }
      })
      .catch(error => sprintFailure(error, $PL.sprintSaveError()))
      .then(refresh);
  }

  function reopen(sprint: Sprint) {
    change(`/sprints/${sprint.id}/reopen`, 'POST', undefined, $PL.sprintReopened(), $PL.sprintSaveError());
  }

  function handleDelete() {
    const sprint = deleting!;
    deleting = null;
    change(`/sprints/${sprint.id}`, 'DELETE', undefined, $PL.sprintDeleted(), $PL.sprintSaveError());
  }

  function estimate(section: string, name: string) {
    estimating = { items: lists[section]?.items ?? [], name };
  }

  function handleSaved() {
    showCreate = false;
    editing = null;
    refresh();
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => {
    if (ready) {
      refresh();
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups, workflows, users, labels, releases } = context);
        refresh();
        // only an administrator reorders the whole backlog
        if (isAdmin) {
          xfetch(`${projectPrefix}/scoring`)
            .then(res => res.json())
            .then(result => (scoring = Boolean(result?.data?.model)))
            .catch(() => (scoring = false));
        }
      })
      .catch(function () {
        notifications.danger($PL.sprintError());
      });
  });

  function rankByScore() {
    if (ranking) {
      return;
    }
    ranking = true;

    xfetch(`${projectPrefix}/scoring/rank`, { method: 'POST' })
      .then(res => res.json())
      .then(result => notifications.success($LL.scoringRanked({ count: result.data?.ranked ?? 0 })))
      .catch(() => notifications.danger($LL.scoringRankError()))
      .then(refresh)
      .finally(() => (ranking = false));
  }

  const headingClass = 'break-words text-2xl font-semibold font-rajdhani uppercase dark:text-white';
</script>

{#snippet more(section: string)}
  {#if lists[section] && lists[section].count > lists[section].items.length}
    <div class="mt-2 flex flex-wrap items-center gap-3" data-testid="list-more">
      <p class="text-amber-700 dark:text-amber-300" role="status">
        {$LL.backlogTruncated({ count: lists[section].items.length })}
      </p>
      <HollowButton color="blue" onClick={() => loadMore(section)} testid="load-more">
        {$LL.projectLoadMore()}
      </HollowButton>
    </div>
  {/if}
{/snippet}

{#snippet cooldownList(sprint: Sprint)}
  {@const section = cooldownValue(sprint.id)}
  <section
    class="mb-6 ms-4 rounded-lg border-s-4 border-gray-300 bg-white p-4 shadow dark:border-gray-600 dark:bg-gray-800"
    aria-labelledby="cooldown-{sprint.id}"
    data-testid="cooldown"
  >
    <h2 id="cooldown-{sprint.id}" class="mb-2 break-words text-xl font-semibold font-rajdhani uppercase dark:text-white">
      {cooldownName(sprint)}
      <span class="text-gray-500 dark:text-gray-400">{lists[section]?.count ?? 0}</span>
    </h2>
    <PlanList
      items={lists[section]?.items ?? []}
      {lookups}
      {projectId}
      label={cooldownName(sprint)}
      emptyText={$LL.cooldownEmpty()}
      destinations={destinations(section)}
      onDrop={(itemId, afterId, beforeId) => handleDrop(section, itemId, afterId, beforeId)}
      onMove={moveItem}
      selected={chosenIds}
      onSelect={handleSelect}
    />
    {@render more(section)}
  </section>
{/snippet}

<!-- a list of work that isn't in a sprint -->
{#snippet unsprinted(section: string, id: string, name: string, emptyText: string)}
  <section
    class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
    aria-labelledby="{id}-heading"
    data-testid={id}
  >
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2 id="{id}-heading" class={headingClass}>
        {name}
        <span class="text-gray-500 dark:text-gray-400">{lists[section]?.count ?? 0}</span>
      </h2>
      {#if !viewOnly && canEstimate && lists[section]?.items.length}
        <HollowButton color="blue" onClick={() => estimate(section, `${projectName} ${name}`)} testid="{id}-game">
          {$LL.gameFromItemsCreate()}
        </HollowButton>
      {/if}
    </div>
    <PlanList
      items={lists[section]?.items ?? []}
      {lookups}
      {projectId}
      label={name}
      {emptyText}
      destinations={destinations(section)}
      onDrop={(itemId, afterId, beforeId) => handleDrop(section, itemId, afterId, beforeId)}
      onMove={moveItem}
      selected={chosenIds}
      onSelect={handleSelect}
    />
    {@render more(section)}
  </section>
{/snippet}

<svelte:head>
  <title>{title} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ItemListKeys selectable={!viewOnly} selectedCount={chosenIds.length} onClear={() => (chosenIds = [])} />

<ProjectPageLayout activePage={projectName ? (backlogged ? 'backlog' : 'sprints') : ''} {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{title}</span>
      </h1>
      <div class="flex flex-wrap items-center gap-3">
        {#if ready && teamNames.length}
          <div class="min-w-40">
            <SelectInput bind:value={teamView} aria-label={$PL.sprintTeamFilter()} data-testid="sprint-team-filter">
              <option value="">{$LL.sprintTeamAll()}</option>
              <option value="none">{$LL.sprintTeamNone()}</option>
              {#each teamNames as [id, name] (id)}
                <option value={id}>{name}</option>
              {/each}
            </SelectInput>
          </div>
        {/if}
      {#if ready && !viewOnly && isAdmin && scoring && backlogged}
          <HollowButton color="blue" onClick={rankByScore} disabled={ranking} testid="rank-by-score">
            {$LL.scoringRank()}
          </HollowButton>
        {/if}
        {#if ready && !viewOnly && sprinting}
        <SolidButton onClick={() => (showCreate = true)} testid="sprint-create">{$PL.sprintCreate()}</SolidButton>
      {/if}
      </div>
    </div>

    {#if ready && chosen.length && !viewOnly}
      <div class="mb-3 flex flex-wrap items-center gap-3" data-testid="bulk-bar">
        <span role="status">{$LL.workItemsSelected({ count: chosen.length })}</span>
        <HollowButton color="blue" onClick={() => (showBulkEdit = true)} testid="bulk-edit">
          {$LL.workItemsBulkEdit()}
        </HollowButton>
        <HollowButton onClick={() => (chosenIds = [])}>{$LL.workItemsSelectNone()}</HollowButton>
      </div>
    {/if}

    {#if ready}
      {#each open as sprint (sprint.id)}
        <section
          class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
          aria-labelledby="sprint-{sprint.id}"
          data-testid="sprint-{sprint.state}"
        >
          <div class="mb-2 flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0">
              <h2 id="sprint-{sprint.id}" class={headingClass}>
                <a class="hover:underline" href="{appRoutes.projects}/{projectId}/sprints/{sprint.id}">{sprint.name}</a>
                {#if sprint.teamName}
                  <span class="ms-2 text-base font-normal text-gray-600 dark:text-gray-400" data-testid="sprint-team">
                    {sprint.teamName}
                  </span>
                {/if}
              </h2>
              <div class="flex flex-wrap gap-x-3 text-sm text-gray-600 dark:text-gray-400">
                <span class="font-semibold">
                  {sprint.state === 'active' ? $LL.sprintActive() : $LL.sprintPlanned()}
                </span>
                {#if sprint.startDate}
                  <span>{$LL.workItemStartDate()}: {formatReleaseDate(sprint.startDate)}</span>
                {/if}
                {#if sprint.endDate}
                  <span>{$LL.workItemEndDate()}: {formatReleaseDate(sprint.endDate)}</span>
                {/if}
              </div>
            </div>
            {#if !viewOnly}
            <div class="flex flex-wrap gap-2">
              {#if sprint.state === 'active'}
                <SolidButton onClick={() => (completing = sprint)} testid="sprint-complete">
                  {$PL.sprintComplete()}
                </SolidButton>
              {:else if !runningFor(sprint)}
                <SolidButton onClick={() => (starting = sprint)} testid="sprint-start">
                  {$PL.sprintStart()}
                </SolidButton>
              {/if}
              {#if canEstimate && lists[sprint.id]?.items.length}
                <HollowButton color="blue" onClick={() => estimate(sprint.id, sprint.name)} testid="sprint-game">
                  {$LL.gameFromItemsCreate()}
                </HollowButton>
              {/if}
              <HollowButton onClick={() => (editing = sprint)} testid="sprint-edit">{$LL.edit()}</HollowButton>
              {#if isAdmin}
                <HollowButton color="red" onClick={() => (deleting = sprint)} testid="sprint-delete">
                  {$LL.delete()}
                </HollowButton>
              {/if}
            </div>
            {/if}
          </div>
          {#if sprint.goal}
            <p class="mb-2 whitespace-pre-wrap break-words">{sprint.goal}</p>
          {/if}
          <div class="mb-2"><ProgressBar progress={sprint.progress} /></div>
          <PlanList
            items={lists[sprint.id]?.items ?? []}
            {lookups}
            {projectId}
            label={sprint.name}
            emptyText={$PL.sprintEmpty()}
            destinations={destinations(sprint.id)}
            onDrop={(itemId, afterId, beforeId) => handleDrop(sprint.id, itemId, afterId, beforeId)}
            onMove={moveItem}
            selected={chosenIds}
            onSelect={handleSelect}
          />
          {@render more(sprint.id)}
        </section>
        {#if cooldowns.some(other => other.id === sprint.id)}
          {@render cooldownList(sprint)}
        {/if}
      {/each}
      {#each cooldowns.filter(sprint => sprint.state === 'completed') as sprint (sprint.id)}
        {@render cooldownList(sprint)}
      {/each}

      {#if split}
        {@render unsprinted(readySection, 'ready', $LL.backlogReady(), $LL.backlogReadyEmpty())}
      {/if}
      {#if backlogged}
        {@render unsprinted('', 'backlog', $LL.backlog(), $LL.backlogEmpty())}
      {:else if !open.length && !completed.length}
        <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$PL.sprintsNone()}</p>
      {/if}

      {#if completed.length}
        <details data-testid="sprints-completed">
          <summary class="cursor-pointer text-xl font-semibold font-rajdhani uppercase dark:text-white">
            {$PL.sprintsCompleted({ count: completed.length })}
          </summary>
          <ul class="mt-3 space-y-3">
            {#each completed as sprint (sprint.id)}
              <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
                <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
                  <a
                    class="break-words font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                    href="{appRoutes.projects}/{projectId}/sprints/{sprint.id}"
                  >
                    {sprint.name}
                  </a>
                  <span class="flex items-center gap-3 text-sm text-gray-600 dark:text-gray-400">
                    {$LL.sprintCompletedOn({ date: new Date(sprint.completedAt!).toLocaleDateString() })}
                    {#if !viewOnly}
                    <HollowButton color="blue" onClick={() => reopen(sprint)} testid="sprint-reopen">
                      {$LL.releaseReopen()}
                    </HollowButton>
                    {/if}
                    {#if isAdmin}
                      <HollowButton color="red" onClick={() => (deleting = sprint)}>{$LL.delete()}</HollowButton>
                    {/if}
                  </span>
                </div>
                <ProgressBar progress={sprint.progress} />
              </li>
            {/each}
          </ul>
        </details>
      {/if}
    {/if}

    {#if showBulkEdit}
      <BulkEditItems
        items={chosen}
        {lookups}
        {users}
        {releases}
        {sprints}
        labelSuggestions={labels}
        {projectPrefix}
        toggleClose={() => (showBulkEdit = false)}
        handleSaved={handleBulkSaved}
        {xfetch}
        {notifications}
      />
    {/if}

    {#if estimating}
      <CreateGameFromItems
        items={estimating.items}
        initial={itemsToEstimate(estimating.items)}
        gameName={estimating.name}
        {projectId}
        toggleClose={() => (estimating = null)}
        {router}
        {xfetch}
        {notifications}
      />
    {/if}
    {#if showCreate || editing}
      <SprintForm
        sprint={editing}
        suggestedName="{$PL.workItemSprint()} {sprints.length + 1}"
        suggestStart={suggestNewStart}
        {defaultDays}
        {projectPrefix}
        toggleClose={() => {
          showCreate = false;
          editing = null;
        }}
        {handleSaved}
        {xfetch}
        {notifications}
      />
    {/if}
    {#if starting}
      <StartSprint
        sprint={starting}
        suggestedStart={suggestStart?.(starting.teamId ?? '', starting.id)}
        {defaultDays}
        toggleClose={() => (starting = null)}
        onStart={start}
      />
    {/if}
    {#if completing}
      <CompleteSprint
        pitches={featureEnabled(meta.disabledFeatures, 'pitches')}
        dropByDefault={cycling}
        {backlogged}
        {xfetch}
        {projectPrefix}
        sprint={completing}
        targets={planned}
        statuses={lookups.statuses}
        toggleClose={() => (completing = null)}
        onComplete={complete}
      />
    {/if}
    {#if retroOffer}
      <SprintRetroOffer sprint={retroOffer} toggleClose={() => (retroOffer = null)} {xfetch} {notifications} {router} />
    {/if}
    {#if offer}
      <ChildrenOffer
        question={offer.sprintId ? $LL.sprintChildrenMove({ name: offer.name }) : $LL.sprintChildrenRemove()}
        onOnly={() => (offer = null)}
        onInclude={moveChildren}
        toggleClose={() => (offer = null)}
      />
    {/if}
    {#if deleting}
      <DeleteConfirmation
        toggleDelete={() => (deleting = null)}
        {handleDelete}
        confirmText={backlogged ? $PL.sprintDeleteConfirm() : $PL.sprintDeleteConfirmUnplanned()}
        confirmBtnText={$LL.delete()}
      />
    {/if}

    {#if backlogged}
      <p class="mt-8 text-center">
        <a href={guidePath('backlog-refinement')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
          {$LL.backlogRefinementGuideLink()}
        </a>
      </p>
    {/if}
    <GuideLink slug="prioritization" label={$LL.prioritizationGuideLink()} />
  </div>
</ProjectPageLayout>
