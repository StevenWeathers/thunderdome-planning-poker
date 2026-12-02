<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ItemBoard, { type ItemMove } from '../../components/workitem/ItemBoard.svelte';
  import ItemForm from '../../components/workitem/ItemForm.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import BoardSprint from '../../components/sprint/BoardSprint.svelte';
  import CompleteSprint, { type SprintUnfinished } from '../../components/sprint/CompleteSprint.svelte';
  import ItemFilters, { type ItemFilterValues } from '../../components/workitem/ItemFilters.svelte';
  import {
    filtersFromAddress,
    writeFiltersToAddress,
    type ItemFilterName,
  } from '../../components/workitem/itemFilters';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import {
    emptyLookups,
    loadBlockedItems,
    loadProjectItemContext,
  } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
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
  import type { ItemAssignee, ItemLookups, ItemWorkflow, WorkItem } from '../../types/workitem';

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
          {#if !viewOnly}
          <SolidButton onClick={() => (createStatus = '')} testid="item-create">{$LL.workItemCreate()}</SolidButton>
          {/if}
        </div>
      {/if}
    </div>

    {#if shown}
      <BoardSprint sprint={shown} onComplete={() => (completing = true)} />
    {/if}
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
        {items}
        {lookups}
        {workflows}
        {projectId}
        {blocked}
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
        {xfetch}
        {notifications}
      />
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
