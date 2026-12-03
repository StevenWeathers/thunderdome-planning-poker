<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ItemBoard, { type ItemMove } from '../../components/workitem/ItemBoard.svelte';
  import ItemForm from '../../components/workitem/ItemForm.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import BoardSprint from '../../components/sprint/BoardSprint.svelte';
  import CompleteSprint, { type SprintUnfinished } from '../../components/sprint/CompleteSprint.svelte';
  import ItemFilters, { type ItemFilterValues } from '../../components/workitem/ItemFilters.svelte';
  import {
    filtersFromAddress,
    writeFiltersToAddress,
    type ItemFilterName,
  } from '../../components/workitem/itemFilters';
  import BoardLimitsForm from '../../components/workitem/BoardLimits.svelte';
  import BoardQuickFilters from '../../components/workitem/BoardQuickFilters.svelte';
  import {
    boardViewFromAddress,
    writeBoardViewToAddress,
    type BoardView,
  } from '../../components/workitem/boardView';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import {
    emptyLookups,
    loadBlockedItems,
    loadProjectItemContext,
  } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { registerAction } from '../../components/work/shortcuts';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import { apiErrorCode, workflowErrorMessage } from '../../components/workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type {
    BoardLimits,
    BoardSwimlane,
    ItemAssignee,
    ItemLookups,
    ItemWorkflow,
    WorkItem,
  } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  // the most items the server returns at once
  const itemLimit = 1000;
  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  const viewOnly = $derived(meta.role === 'VIEWER');
  provideViewOnly(() => viewOnly);
  let lookups = $state<ItemLookups>(emptyLookups());
  let workflows = $state<ItemWorkflow[]>([]);
  let users = $state<ItemAssignee[]>([]);
  let labels = $state<string[]>([]);
  let releases = $state<Release[]>([]);
  let sprints = $state<Sprint[]>([]);
  let items = $state<WorkItem[]>([]);
  let itemCount = $state(0);
  // what the board can filter by
  const filterFields: ItemFilterName[] = [
    'typeId',
    'assigneeId',
    'reporterId',
    'parentId',
    'label',
    'releaseId',
    'flagged',
  ];
  // the filters are in the address, so the board can be shared and reloaded as it is
  let filters = $state<ItemFilterValues>(filtersFromAddress(window.location.search, filterFields));
  let blocked = $state(new Set<string>());
  let limits = $state<BoardLimits>({});
  let editingLimits = $state(false);
  // how the cards are shown, also kept in the address
  let boardView = $state<BoardView>(boardViewFromAddress(window.location.search));
  // the cards the board shows, those the quick filters the server doesn't have leave out are not
  const shownItems = $derived(
    items.filter(
      item =>
        (!boardView.unassigned || item.assignees.length === 0) && (!boardView.blocked || blocked.has(item.id)),
    ),
  );
  let ready = $state(false);
  // the status the item being created starts with, null while not creating
  let createStatus = $state<string | null>(null);
  // the sprint whose items the board shows, empty for all items
  let view = $state('');
  let completing = $state(false);

  const openSprints = $derived(sprints.filter(sprint => sprint.state !== 'completed'));
  const shown = $derived(openSprints.find(sprint => sprint.id === view));
  const activeId = () => sprints.find(sprint => sprint.state === 'active')?.id ?? '';

  // a slower, older response must not replace a newer one
  let request = 0;
  let blockedRequest = 0;
  let sprintRequest = 0;

  // asked for along with the items, as moving one changes a sprint's progress
  function getSprints() {
    const current = ++sprintRequest;
    return xfetch(`${projectPrefix}/sprints`)
      .then(res => res.json())
      .then(result => {
        if (current === sprintRequest) {
          sprints = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.sprintError());
      });
  }

  // asked for along with the items, as moving one can unblock others
  function getBlocked() {
    const current = ++blockedRequest;
    loadBlockedItems(xfetch, projectPrefix)
      .then(ids => {
        if (current === blockedRequest) {
          blocked = ids;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemLinkError());
      });
  }

  function getItems() {
    const current = ++request;
    getBlocked();
    getLimits();
    if (openSprints.length) {
      getSprints();
    }
    const query = new URLSearchParams({ limit: String(itemLimit) });
    if (view) {
      query.set('sprintId', view);
    }
    for (const [key, value] of Object.entries(filters)) {
      if (value !== '') {
        query.set(key, value);
      }
    }

    xfetch(`${projectPrefix}/items?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        items = result.data;
        itemCount = result.meta.count;
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  function getLimits() {
    xfetch(`${projectPrefix}/board-limits`)
      .then(res => res.json())
      .then(result => {
        limits = result.data ?? {};
      })
      .catch(() => {
        notifications.danger($LL.workItemBoardLimitsError());
      });
  }

  function saveLimits(values: BoardLimits) {
    xfetch(`${projectPrefix}/board-limits`, { method: 'PUT', body: values })
      .then(res => res.json())
      .then(result => {
        limits = result.data ?? {};
        editingLimits = false;
        notifications.success($LL.workItemBoardLimitsSaved());
      })
      .catch(() => {
        notifications.danger($LL.workItemBoardLimitsError());
      });
  }

  function setBoardView(next: BoardView) {
    boardView = next;
    writeBoardViewToAddress(next);
  }

  function handleQuickFilter(name: 'mine' | 'flagged' | 'unassigned' | 'blocked') {
    if (name === 'unassigned' || name === 'blocked') {
      // someone's own cards and nobody's are not both wanted
      setBoardView({ ...boardView, [name]: !boardView[name] });
      if (name === 'unassigned' && !boardView.unassigned && filters.assigneeId) {
        handleFilter({ ...filters, assigneeId: '' });
      }
      return;
    }
    if (name === 'mine') {
      const on = filters.assigneeId !== $user.id;
      handleFilter({ ...filters, assigneeId: on ? $user.id : '' });
      if (on && boardView.unassigned) {
        setBoardView({ ...boardView, unassigned: false });
      }
      return;
    }
    handleFilter({ ...filters, flagged: filters.flagged === 'true' ? '' : 'true' });
  }

  function handleSwimlane(event: Event) {
    setBoardView({ ...boardView, swimlane: (event.target as HTMLSelectElement).value as BoardSwimlane });
  }

  function handleFilter(values: ItemFilterValues) {
    filters = values;
    writeFiltersToAddress(values, filterFields);
    getItems();
  }

  // loading again afterwards shows what was saved, which also puts a card that couldn't move back
  function handleMove(itemId: string, move: ItemMove) {
    xfetch(`${projectPrefix}/items/${itemId}/move`, { method: 'PUT', body: move })
      .then(getItems)
      .catch(async error => {
        const message = workflowErrorMessage(await apiErrorCode(error), $LL);
        notifications.danger(message || $LL.workItemRankError());
        getItems();
      });
  }

  function handleView(event: Event) {
    view = (event.target as HTMLSelectElement).value;
    getItems();
  }

  function complete(unfinished: SprintUnfinished, targetSprintId: string) {
    completing = false;
    xfetch(`${projectPrefix}/sprints/${view}/complete`, { method: 'POST', body: { unfinished, targetSprintId } })
      .then(() => {
        notifications.success($LL.sprintCompletedMessage());
        // with nothing running the board goes back to everything
        view = '';
      })
      .catch(() => {
        notifications.danger($LL.sprintSaveError());
      })
      .then(getSprints)
      .then(getItems);
  }

  function handleCreated() {
    createStatus = null;
    refreshAfterCreate();
  }

  function refreshAfterCreate() {
    getItems();
    // the new item may have brought in a label to filter by
    xfetch(`${projectPrefix}/item-labels`)
      .then(res => res.json())
      .then(result => {
        labels = result.data;
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => {
    if (ready) {
      getItems();
    }
  });

  // C creates an item from the keyboard
  $effect(() => {
    if (ready && !viewOnly) {
      return registerAction({ id: 'create-item', label: $LL.workItemCreate(), key: 'c', run: () => (createStatus = '') });
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups, workflows, users, labels, releases, sprints } = context);
        view = activeId();
        getItems();
      })
      .catch(function () {
        notifications.danger($LL.workItemsError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.workItemBoard()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="board" {projectId} canManage={meta.canManage}>
  <!-- fills the page so that the board's columns can reach the bottom of it -->
  <div class="flex h-full flex-col px-4 py-4 md:py-6 lg:py-8">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 text-3xl font-semibold font-rajdhani dark:text-white break-words">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{$LL.workItemBoard()}</span>
      </h1>
      {#if ready}
        <div class="flex flex-wrap items-center gap-3">
          {#if openSprints.length}
            <div class="min-w-48">
              <SelectInput value={view} aria-label={$LL.sprintBoardShow()} onchange={handleView}>
                {#each openSprints as sprint (sprint.id)}
                  <option value={sprint.id}>
                    {sprint.state === 'active' ? `${sprint.name} (${$LL.sprintActive()})` : sprint.name}
                  </option>
                {/each}
                <option value="">{$LL.sprintBoardAll()}</option>
              </SelectInput>
            </div>
          {/if}
          <div class="min-w-40">
            <SelectInput value={boardView.swimlane} aria-label={$LL.workItemBoardSwimlanes()} onchange={handleSwimlane}>
              <option value="">{$LL.workItemBoardSwimlaneNone()}</option>
              <option value="assignee">{$LL.workItemBoardSwimlaneAssignee()}</option>
              <option value="epic">{$LL.workItemBoardSwimlaneEpic()}</option>
            </SelectInput>
          </div>
          {#if meta.canManage}
            <HollowButton onClick={() => (editingLimits = true)} testid="board-limits-edit">
              {$LL.workItemBoardLimitsEdit()}
            </HollowButton>
          {/if}
          {#if !viewOnly}
          <SolidButton onClick={() => (createStatus = '')} testid="item-create">{$LL.workItemCreate()}</SolidButton>
          {/if}
        </div>
      {/if}
    </div>

    {#if shown}
      <BoardSprint sprint={shown} onComplete={() => (completing = true)} />
    {/if}
    <div class="mb-3">
      <BoardQuickFilters
        userId={$user.id}
        mine={filters.assigneeId !== '' && filters.assigneeId === $user.id}
        flagged={filters.flagged === 'true'}
        unassigned={boardView.unassigned}
        blocked={boardView.blocked}
        onToggle={handleQuickFilter}
      />
    </div>
    <div class="mb-4 rounded-lg bg-white shadow dark:bg-gray-800">
      <ItemFilters
        {releases}
        {filters}
        {lookups}
        {users}
        {labels}
        fields={filterFields}
        {projectPrefix}
        {xfetch}
        {notifications}
        onChange={handleFilter}
      />
    </div>
    {#if itemCount > items.length}
      <p class="mb-4 text-amber-700 dark:text-amber-300" role="status">
        {$LL.workItemBoardTruncated({ count: items.length })}
      </p>
    {/if}
    {#if ready}
      <ItemBoard
        items={shownItems}
        {lookups}
        {workflows}
        {projectId}
        {blocked}
        {limits}
        swimlane={boardView.swimlane}
        onMove={handleMove}
        onCreate={statusId => (createStatus = statusId)}
      />
    {/if}

    {#if createStatus !== null}
      <ItemForm
        {releases}
        {sprints}
        initialStatusId={createStatus}
        initialSprintId={view}
        {lookups}
        {users}
        {projectPrefix}
        toggleClose={() => (createStatus = null)}
        handleSaved={handleCreated}
        onAnother={refreshAfterCreate}
        {xfetch}
        {notifications}
      />
    {/if}
    {#if editingLimits}
      <BoardLimitsForm {limits} toggleClose={() => (editingLimits = false)} onSave={saveLimits} />
    {/if}
    {#if completing && shown}
      <CompleteSprint
        sprint={shown}
        targets={openSprints.filter(sprint => sprint.state === 'planned')}
        toggleClose={() => (completing = false)}
        onComplete={complete}
      />
    {/if}
  </div>
</ProjectPageLayout>
