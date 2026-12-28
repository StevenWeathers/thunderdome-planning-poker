<script lang="ts">
  import { featureEnabled } from '../../components/project/projectFeatures';
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ItemBoard, { type ItemMove } from '../../components/workitem/ItemBoard.svelte';
  import ItemListKeys from '../../components/workitem/ItemListKeys.svelte';
  import ItemForm from '../../components/workitem/ItemForm.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import BulkEditItems from '../../components/workitem/BulkEditItems.svelte';
  import BoardSprint from '../../components/sprint/BoardSprint.svelte';
  import CompleteSprint from '../../components/sprint/CompleteSprint.svelte';
  import SprintRetroOffer from '../../components/sprint/SprintRetroOffer.svelte';
  import { completeSprint } from '../../components/sprint/completeSprint';
  import ItemFilters, { type ItemFilterValues } from '../../components/workitem/ItemFilters.svelte';
  import {
    filtersFromAddress,
    writeFiltersToAddress,
    type ItemFilterName,
  } from '../../components/workitem/itemFilters';
  import BoardLimitsForm from '../../components/workitem/BoardLimits.svelte';
  import { itemLookupName } from '../../components/workitem/itemLookups';
  import { boardColumns } from '../../components/workitem/boardColumns';
  import BoardQuickFilters from '../../components/workitem/BoardQuickFilters.svelte';
  import {
    boardViewFromAddress,
    cardFieldsMax,
    isFieldSwimlane,
    writeBoardViewToAddress,
    type BoardView,
  } from '../../components/workitem/boardView';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import {
    emptyLookups,
    loadItemBlockers,
    loadProjectItemContext,
  } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { registerAction } from '../../components/work/shortcuts';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import {
    apiErrorCode,
    sendWithDefinitionOverride,
    workflowErrorMessage,
  } from '../../components/workitem/itemLookups';
  import { rememberCustomFields, rememberPeople } from '../../components/workitem/customFields';
  import { cooldownSprint, cooldownValue, runningCooldowns } from '../../components/sprint/cooldown';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';
  import { guidePath } from '../../components/guides/guides';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';
  import type { CardAges } from '../../types/report';
  import type { Sprint, SprintCompletion } from '../../types/sprint';
  import type { Board } from '../../types/board';
  import type {
    BoardColumnMode,
    BoardLimits,
    BoardSettings,
    BoardSwimlane,
    CustomField,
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
  const isAdmin = $derived(meta.role === 'ADMIN' || validateUserIsAdmin($user));
  provideViewOnly(() => viewOnly);
  let lookups = $state<ItemLookups>(emptyLookups());
  let workflows = $state<ItemWorkflow[]>([]);
  let users = $state<ItemAssignee[]>([]);
  let labels = $state<string[]>([]);
  let releases = $state<Release[]>([]);
  let sprints = $state<Sprint[]>([]);
  // the project's boards, and the one asked for in the address
  let boards = $state<Board[]>([]);
  let boardId = $state(new URLSearchParams(window.location.search).get('board') ?? '');
  const board = $derived(boards.find(found => found.id === boardId) ?? boards.find(found => found.isDefault));
  const boardApi = $derived(board ? `${projectPrefix}/boards/${board.id}` : '');
  let items = $state<WorkItem[]>([]);
  let customFields = $state<CustomField[]>([]);
  // the fields that can be the rows of the board, those with a few choices to share
  const rowFields = $derived(customFields.filter(field => field.type === 'select' || field.type === 'checkbox'));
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
    'techDebt',
  ];
  // what the board itself filters by, which the server applies over the filters asked for
  const boardFilters = $derived(board?.filters ?? {});
  // the board's filters in words, by the names of what they pick
  const boardFilterText = $derived(
    Object.entries(boardFilters)
      .map(([name, value]) => {
        const lookup = (kind: 'types' | 'priorities') => {
          const entry = lookups[kind].find(found => found.id === value);
          return entry ? itemLookupName(entry, kind, $LL) : value;
        };
        switch (name) {
          case 'typeId':
            return lookup('types');
          case 'priorityId':
            return lookup('priorities');
          case 'assigneeId':
          case 'reporterId':
            return users.find(person => person.id === value)?.name ?? value;
          case 'releaseId':
            return value === 'none' ? $LL.releaseNoRelease() : (releases.find(r => r.id === value)?.name ?? value);
          case 'techDebt':
            return $LL.techDebt();
          case 'flagged':
            return $LL.workItemFilterFlagged();
          default:
            return value;
        }
      })
      .join(', '),
  );
  // the filters that are still the viewer's to choose
  const offeredFilterFields = $derived(filterFields.filter(name => !boardFilters[name]));
  // the filters are in the address, so the board can be shared and reloaded as it is
  let filters = $state<ItemFilterValues>(filtersFromAddress(window.location.search, filterFields));
  let blockers = $state<Record<string, LinkedItem[]>>({});
  let blocked = $derived(new Set(Object.keys(blockers)));
  let ages = $state<CardAges>();
  let limits = $state<BoardLimits>({});
  let editingLimits = $state(false);
  // how the project says its board is laid out
  let settings = $state<BoardSettings>({ columnMode: 'category' });
  // how the cards are shown, also kept in the address
  let boardView = $state<BoardView>(boardViewFromAddress(window.location.search));
  // the columns this person chose, or else those of the project
  const columnMode = $derived<BoardColumnMode>(boardView.columns || settings.columnMode);
  // the cards the board shows, those the quick filters the server doesn't have leave out are not
  const shownItems = $derived(
    items.filter(
      item =>
        (!boardView.unassigned || item.assignees.length === 0) && (!boardView.blocked || blocked.has(item.id)),
    ),
  );
  // the IDs of the cards chosen to change together
  let chosenIds = $state<string[]>([]);
  let showBulkEdit = $state(false);
  const chosen = $derived(items.filter(item => chosenIds.includes(item.id)));
  let ready = $state(false);
  // the status the item being created starts with, null while not creating
  let createStatus = $state<string | null>(null);
  // the sprint whose items the board shows, empty for all items
  let view = $state('');
  let completing = $state(false);
  // the sprint just completed, whose retro is offered
  let retroOffer = $state<Sprint | null>(null);

  const openSprints = $derived(sprints.filter(sprint => sprint.state !== 'completed'));
  const shown = $derived(openSprints.find(sprint => sprint.id === view));
  const cooldowns = $derived(runningCooldowns(sprints, featureEnabled(meta.disabledFeatures, 'cooldown')));
  // a team's board shows its running sprint, and the others the one of the whole project, else any that is running
  const activeId = () => {
    const running = sprints.filter(sprint => sprint.state === 'active');
    const found = board?.teamId
      ? running.find(sprint => sprint.teamId === board!.teamId)
      : (running.find(sprint => !sprint.teamId) ?? running[0]);

    return found?.id ?? '';
  };

  // a slower, older response must not replace a newer one
  let request = 0;
  let blockedRequest = 0;
  let ageRequest = 0;
  let sprintRequest = 0;

  // asked for along with the items, as moving one changes a sprint's progress
  function getSprints() {
    const current = ++sprintRequest;
    return xfetch(`${projectPrefix}/sprints`)
      .then(res => res.json())
      .then(result => {
        if (current === sprintRequest) {
          sprints = featureEnabled(meta.disabledFeatures, 'sprints') ? result.data : [];
        }
      })
      .catch(() => {
        notifications.danger($PL.sprintError());
      });
  }

  // asked for along with the items, as moving one can unblock others
  function getBlocked() {
    const current = ++blockedRequest;
    loadItemBlockers(xfetch, projectPrefix)
      .then(found => {
        if (current === blockedRequest) {
          blockers = found;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemLinkError());
      });
  }

  // asked for along with the items, as moving one can start or finish it
  function getAges() {
    const current = ++ageRequest;
    xfetch(`${projectPrefix}/card-ages`)
      .then(res => res.json())
      .then(result => {
        if (current === ageRequest) {
          ages = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemAgeError());
      });
  }

  function getItems() {
    const current = ++request;
    getBlocked();
    getAges();
    getLimits();
    if (openSprints.length) {
      getSprints();
    }
    const query = new URLSearchParams({ limit: String(itemLimit) });
    // the server leaves these out, so they don't count toward the limit; a sprint keeps its backlog items
    query.set('hideBacklog', 'true');
    if (featureEnabled(meta.disabledFeatures, 'pitches')) {
      query.set('hideUnbetPitches', 'true');
    }
    if (!boardView.older) {
      query.set('hideOldDone', 'true');
    }
    if (cooldownSprint(view)) {
      query.set('cooldownSprintId', cooldownSprint(view));
    } else if (view) {
      query.set('sprintId', view);
    }
    if (board) {
      query.set('boardId', board.id);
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
    xfetch(boardApi ? `${boardApi}/limits` : `${projectPrefix}/board-limits`)
      .then(res => res.json())
      .then(result => {
        limits = result.data ?? {};
      })
      .catch(() => {
        notifications.danger($LL.workItemBoardLimitsError());
      });
    xfetch(boardApi ? `${boardApi}/settings` : `${projectPrefix}/board-settings`)
      .then(res => res.json())
      .then(result => {
        settings = result.data ?? { columnMode: 'category' };
      })
      .catch(() => {
        notifications.danger($LL.workItemBoardColumnsError());
      });
  }

  // a choice that is the project's own is not kept in the address
  function handleColumnMode(event: Event) {
    const chosen = (event.target as HTMLSelectElement).value as BoardColumnMode;
    setBoardView({ ...boardView, columns: chosen === settings.columnMode ? '' : chosen });
  }

  // for everyone who opens the board, not only this person
  function saveColumnMode() {
    const chosen = columnMode;
    xfetch(boardApi ? `${boardApi}/settings` : `${projectPrefix}/board-settings`, {
      method: 'PUT',
      body: { columnMode: chosen },
    })
      .then(res => res.json())
      .then(result => {
        // only what was sent comes back
        settings = { ...settings, ...(result.data ?? { columnMode: chosen }) };
        setBoardView({ ...boardView, columns: '' });
        notifications.success($LL.workItemBoardColumnsSaved());
      })
      .catch(() => {
        notifications.danger($LL.workItemBoardColumnsError());
      });
  }

  // the limits are of the board and blocking is one of its settings, which are kept apart
  function saveBlock(block: boolean) {
    if (block === (settings.blockFullColumns ?? false)) {
      return Promise.resolve();
    }

    return xfetch(boardApi ? `${boardApi}/settings` : `${projectPrefix}/board-settings`, {
      method: 'PUT',
      body: { columnMode: settings.columnMode, blockFullColumns: block },
    }).then(() => {
      settings = { ...settings, blockFullColumns: block };
    });
  }

  function saveLimits(values: BoardLimits, block: boolean) {
    xfetch(boardApi ? `${boardApi}/limits` : `${projectPrefix}/board-limits`, { method: 'PUT', body: values })
      .then(res => res.json())
      .then(result => {
        limits = result.data ?? {};

        return saveBlock(block);
      })
      .then(() => {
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

  function handleQuickFilter(name: 'mine' | 'flagged' | 'unassigned' | 'blocked' | 'older') {
    if (name === 'older') {
      setBoardView({ ...boardView, older: !boardView.older });
      getItems();
      return;
    }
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

  // a view of the board that names a field the project no longer has goes back to the plain board
  function loadCustomFields() {
    xfetch(`${projectPrefix}/custom-fields`)
      .then(res => res.json())
      .then(result => {
        customFields = Array.isArray(result.data) ? result.data : [];
        rememberCustomFields(customFields);
        const known = new Set(customFields.map(field => field.id));
        const rows = new Set(rowFields.map(field => `cf.${field.id}`));
        const swimlane = isFieldSwimlane(boardView.swimlane) && !rows.has(boardView.swimlane) ? '' : boardView.swimlane;
        const cardFields = boardView.cardFields.filter(id => known.has(id));
        if (swimlane !== boardView.swimlane || cardFields.length !== boardView.cardFields.length) {
          setBoardView({ ...boardView, swimlane, cardFields });
        }
      })
      .catch(() => {
        // the board works without them
      });
  }

  function handleCardField(id: string, on: boolean) {
    const cardFields = on ? [...boardView.cardFields, id] : boardView.cardFields.filter(have => have !== id);
    setBoardView({ ...boardView, cardFields: cardFields.slice(0, cardFieldsMax) });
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
    sendWithDefinitionOverride(
      headers => xfetch(`${projectPrefix}/items/${itemId}/move`, { method: 'PUT', body: move, headers }),
      isAdmin,
      $LL,
    )
      .then(getItems)
      .catch(async error => {
        const message = workflowErrorMessage(await apiErrorCode(error), $LL);
        notifications.danger(message || $LL.workItemRankError());
        getItems();
      });
  }

  // the default board is the address without a board
  function handleBoard(event: Event) {
    boardId = (event.target as HTMLSelectElement).value;
    const url = new URL(window.location.href);
    if (board?.isDefault) {
      url.searchParams.delete('board');
    } else {
      url.searchParams.set('board', boardId);
    }
    window.history.replaceState(window.history.state, '', url.pathname + url.search + url.hash);
    view = activeId();
    getItems();
  }

  function handleView(event: Event) {
    view = (event.target as HTMLSelectElement).value;
    getItems();
  }

  function complete(completion: SprintCompletion) {
    completing = false;
    const sprint = shown!;
    completeSprint(xfetch, `${projectPrefix}/sprints/${view}`, completion)
      .then(kept => {
        notifications.success($PL.sprintCompletedMessage());
        if (AppConfig.FeatureRetro && featureEnabled(meta.disabledFeatures, 'retros')) {
          retroOffer = sprint;
        }
        if (kept.length) {
          const items = kept.map(item => item.itemKey).join(', ');
          const backlogged = featureEnabled(meta.disabledFeatures, 'backlog');
          notifications.warning((backlogged ? $PL.sprintDropRefused : $PL.sprintDropRefusedUnplanned)({ items }), 15000);
        }
        // with nothing running the board goes back to everything
        view = '';
      })
      .catch(() => {
        notifications.danger($PL.sprintSaveError());
      })
      .then(getSprints)
      .then(getItems);
  }

  function handleSelect(item: WorkItem, checked: boolean) {
    chosenIds = checked ? [...chosenIds, item.id] : chosenIds.filter(id => id !== item.id);
  }

  // what was chosen is out of date once changed, so the selection starts over
  function handleBulkSaved() {
    showBulkEdit = false;
    chosenIds = [];
    refreshAfterCreate();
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
        rememberPeople(users);
        loadCustomFields();
        return xfetch(`${projectPrefix}/boards`)
          .then(res => res.json())
          .then(result => (boards = result.data ?? []))
          .catch(() => notifications.danger($LL.projectBoardLoadError()));
      })
      .then(() => {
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

<ItemListKeys columns selectable={!viewOnly} selectedCount={chosenIds.length} onClear={() => (chosenIds = [])} />

<ProjectPageLayout activePage="board" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <!-- fills the page so that the board's columns can reach the bottom of it -->
  <div class="flex h-full flex-col px-4 py-4 md:py-6 lg:py-8">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 text-3xl font-semibold font-rajdhani dark:text-white break-words">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{$LL.workItemBoard()}</span>
      </h1>
      {#if ready}
        <div class="flex flex-wrap items-center gap-3">
          {#if boards.length > 1}
            <div class="min-w-40">
              <SelectInput value={board?.id ?? ''} aria-label={$LL.projectBoardShow()} onchange={handleBoard}>
                {#each boards as found (found.id)}
                  <option value={found.id}>{found.name}</option>
                {/each}
              </SelectInput>
            </div>
          {/if}
          {#if openSprints.length || cooldowns.length}
            <div class="min-w-48">
              <SelectInput value={view} aria-label={$PL.sprintBoardShow()} onchange={handleView}>
                {#each openSprints as sprint (sprint.id)}
                  <option value={sprint.id}>
                    {(sprint.state === 'active' ? `${sprint.name} (${$LL.sprintActive()})` : sprint.name) +
                      (sprint.teamName ? ` · ${sprint.teamName}` : '')}
                  </option>
                {/each}
                {#each cooldowns as sprint (sprint.id)}
                  <option value={cooldownValue(sprint.id)}>{$LL.cooldownAfter({ name: sprint.name })}</option>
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
              {#each rowFields as field (field.id)}
                <option value="cf.{field.id}">{field.name}</option>
              {/each}
            </SelectInput>
          </div>
          {#if customFields.length}
            <details class="relative" data-testid="board-card-fields">
              <summary
                class="cursor-pointer rounded border-2 border-gray-300 bg-gray-100 px-3 py-2 text-gray-700 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-300"
              >
                {$LL.workItemBoardCardFields()}
                {#if boardView.cardFields.length}({boardView.cardFields.length}){/if}
              </summary>
              <div
                class="absolute z-10 mt-1 min-w-48 space-y-1 rounded border border-gray-300 bg-white p-2 shadow dark:border-gray-600 dark:bg-gray-800"
              >
                {#each customFields as field (field.id)}
                  {@const on = boardView.cardFields.includes(field.id)}
                  <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
                    <input
                      type="checkbox"
                      checked={on}
                      disabled={!on && boardView.cardFields.length >= cardFieldsMax}
                      onchange={event => handleCardField(field.id, event.currentTarget.checked)}
                      data-testid="board-card-field-{field.id}"
                    />
                    {field.name}
                  </label>
                {/each}
              </div>
            </details>
          {/if}
          <div class="min-w-40">
            <SelectInput value={columnMode} aria-label={$LL.workItemBoardColumns()} onchange={handleColumnMode}>
              <option value="category">{$LL.workItemBoardColumnsCategory()}</option>
              <option value="status">{$LL.workItemBoardColumnsStatus()}</option>
            </SelectInput>
          </div>
          {#if meta.canManage && columnMode !== settings.columnMode}
            <HollowButton onClick={saveColumnMode} testid="board-columns-save">
              {$LL.workItemBoardColumnsSave()}
            </HollowButton>
          {/if}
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
        older={boardView.older}
        onToggle={handleQuickFilter}
      />
    </div>
    {#if Object.keys(boardFilters).length}
      <p class="mb-2 text-sm text-gray-600 dark:text-gray-400" data-testid="board-filters">
        {$LL.projectBoardFiltered()}: {boardFilterText}
      </p>
    {/if}
    <div class="mb-4 rounded-lg bg-white shadow dark:bg-gray-800">
      <ItemFilters
        {releases}
        {filters}
        {lookups}
        {users}
        {labels}
        fields={offeredFilterFields}
        {projectPrefix}
        {xfetch}
        {notifications}
        canShare={meta.canManage}
        onChange={handleFilter}
      />
    </div>
    {#if itemCount > items.length}
      <p class="mb-4 text-amber-700 dark:text-amber-300" role="status">
        {$LL.workItemBoardTruncated({ count: items.length })}
      </p>
    {/if}
    {#if chosen.length && !viewOnly}
      <div class="mb-3 flex flex-wrap items-center gap-3 text-gray-800 dark:text-gray-200" data-testid="bulk-bar">
        <span role="status">{$LL.workItemsSelected({ count: chosen.length })}</span>
        <HollowButton color="blue" onClick={() => (showBulkEdit = true)} testid="bulk-edit">
          {$LL.workItemsBulkEdit()}
        </HollowButton>
        <HollowButton onClick={() => (chosenIds = [])}>{$LL.workItemsSelectNone()}</HollowButton>
      </div>
    {/if}
    {#if ready}
      <ItemBoard
        items={shownItems}
        {lookups}
        {workflows}
        {projectId}
        {blocked}
        {blockers}
        {ages}
        backlogStatusIds={settings.backlogStatusIds}
        {limits}
        swimlane={boardView.swimlane}
        {customFields}
        cardFields={boardView.cardFields}
        {columnMode}
        onMove={handleMove}
        selected={chosenIds}
        onSelect={handleSelect}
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
    {#if editingLimits}
      <BoardLimitsForm
        {limits}
        block={settings.blockFullColumns}
        columns={boardColumns(columnMode, lookups, items, $LL, settings.backlogStatusIds)}
        toggleClose={() => (editingLimits = false)}
        onSave={saveLimits}
      />
    {/if}
    {#if completing && shown}
      <CompleteSprint
        pitches={featureEnabled(meta.disabledFeatures, 'pitches')}
        dropByDefault={featureEnabled(meta.disabledFeatures, 'cycles')}
        backlogged={featureEnabled(meta.disabledFeatures, 'backlog')}
        {xfetch}
        {projectPrefix}
        sprint={shown}
        targets={openSprints.filter(sprint => sprint.state === 'planned')}
        statuses={lookups.statuses}
        toggleClose={() => (completing = false)}
        onComplete={complete}
      />
    {/if}

    {#if retroOffer}
      <SprintRetroOffer sprint={retroOffer} toggleClose={() => (retroOffer = null)} {xfetch} {notifications} {router} />
    {/if}

    <p class="mt-8 text-center">
      <a class="text-indigo-600 dark:text-indigo-400 hover:underline" href={guidePath('kanban')}>
        {$LL.kanbanGuideLink()}
      </a>
    </p>
  </div>
</ProjectPageLayout>
