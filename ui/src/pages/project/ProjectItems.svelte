<script lang="ts">
  import { featureEnabled, fieldEnabled } from '../../components/project/projectFeatures';
  import type { ProjectFeature } from '../../types/project';
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import TableContainer from '../../components/table/TableContainer.svelte';
  import TableNav from '../../components/table/TableNav.svelte';
  import TableFooter from '../../components/table/TableFooter.svelte';
  import ItemList from '../../components/workitem/ItemList.svelte';
  import ItemListKeys from '../../components/workitem/ItemListKeys.svelte';
  import ItemTable from '../../components/workitem/ItemTable.svelte';
  import ItemTableColumns from '../../components/workitem/ItemTableColumns.svelte';
  import ItemFilters, { type ItemFilterValues } from '../../components/workitem/ItemFilters.svelte';
  import ItemForm from '../../components/workitem/ItemForm.svelte';
  import CreateGameFromItems from '../../components/workitem/CreateGameFromItems.svelte';
  import { gameMaxItems } from '../../components/workitem/gameItems';
  import ExportItems from '../../components/workitem/ExportItems.svelte';
  import BulkEditItems from '../../components/workitem/BulkEditItems.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import { exportMaxItems } from '../../components/workitem/exportItems';
  import {
    defaultLayout,
    groupings,
    layoutFromAddress,
    layoutQuery,
    nextSort,
    withoutUnknownFields as layoutWithoutUnknownFields,
    writeLayoutToAddress,
    type ItemLayout,
    type ItemTableColumn,
  } from '../../components/workitem/itemTable';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import {
    clearScheduleFromAddress,
    filtersFromAddress,
    scheduleFromAddress,
    withoutUnknownFields,
    writeFiltersToAddress,
  } from '../../components/workitem/itemFilters';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import {
    emptyLookups,
    loadItemBlockers,
    loadProjectItemContext,
  } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { registerAction } from '../../components/work/shortcuts';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import { apiErrorCode, workflowErrorMessage } from '../../components/workitem/itemLookups';
  import { rememberCustomFields, rememberPeople } from '../../components/workitem/customFields';
  import { cooldownSprint } from '../../components/sprint/cooldown';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';
  import { provideViewOnly } from '../../components/global/viewOnly';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { CustomField, ItemAssignee, ItemLookups, LinkedItem, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const pageLimit = 50;
  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  const viewOnly = $derived(meta.role === 'VIEWER');
  provideViewOnly(() => viewOnly);
  let lookups = $state<ItemLookups>(emptyLookups());
  let users = $state<ItemAssignee[]>([]);
  let labels = $state<string[]>([]);
  let releases = $state<Release[]>([]);
  let sprints = $state<Sprint[]>([]);
  let items = $state<WorkItem[]>([]);
  // the fields to filter, sort, group and show columns by, none without a subscription
  let customFields = $state<CustomField[]>([]);
  const groupableFields = $derived(customFields.filter(field => field.type === 'select' || field.type === 'checkbox'));
  let itemCount = $state(0);
  let currentPage = $state(1);
  // the filters are in the address, so the list can be shared and reloaded as it is
  let filters = $state<ItemFilterValues>(filtersFromAddress(window.location.search));
  // the days of the workload page this list came from, which show open work planned in them
  let schedule = $state(scheduleFromAddress(window.location.search));
  const scheduled = $derived(schedule.scheduledFrom !== '' || schedule.scheduledTo !== '' || schedule.unscheduled !== '');
  // how the items are shown is in the address too
  let layout = $state<ItemLayout>(layoutFromAddress(window.location.search));
  let showColumns = $state(false);
  let blockers = $state<Record<string, LinkedItem[]>>({});
  let blocked = $derived(new Set(Object.keys(blockers)));
  let ready = $state(false);
  let showCreate = $state(false);
  // kept as items rather than IDs, so that they stay chosen across pages and filters
  let chosen = $state<WorkItem[]>([]);
  let showCreateGame = $state(false);
  let showBulkEdit = $state(false);
  let showBulkArchive = $state(false);

  const chosenIds = $derived(chosen.map(item => item.id));
  // archived items can be exported, but not estimated or changed
  const activeChosen = $derived(chosen.filter(item => !item.archivedAt));
  const pageChosen = $derived(items.length > 0 && items.every(item => chosenIds.includes(item.id)));

  const featureOn = (feature: ProjectFeature) => featureEnabled(meta.disabledFeatures, feature);

  const groupingLabel = (grouping: (typeof groupings)[number]) =>
    ({
      type: $LL.workItemType(),
      status: $LL.workItemStatus(),
      priority: $LL.workItemPriority(),
      assignee: $LL.workItemAssignees(),
      sprint: $PL.workItemSprint(),
      release: $LL.workItemRelease(),
      parent: $LL.workItemParent(),
    })[grouping];

  const filtered = $derived(Object.values(filters).some(value => value !== ''));

  // a slower, older response must not replace a newer one
  let request = 0;
  // what the server found wrong with the query, shown beneath its box
  let queryError = $state('');
  let blockedRequest = 0;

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

  function clearSchedule() {
    schedule = scheduleFromAddress('');
    clearScheduleFromAddress();
    currentPage = 1;
    getItems();
  }

  function getItems() {
    const current = ++request;
    getBlocked();
    const query = new URLSearchParams({
      limit: String(pageLimit),
      offset: String((currentPage - 1) * pageLimit),
    });
    for (const [key, value] of Object.entries({ ...filters, ...layoutQuery(layout) })) {
      const cooldown = key === 'sprintId' ? cooldownSprint(value) : '';
      if (cooldown) {
        query.set('cooldownSprintId', cooldown);
      } else if (value !== '') {
        query.set(key, value);
      }
    }

    if (filters.query !== '') {
      // a day in the query is the person's own
      query.set('tz', Intl.DateTimeFormat().resolvedOptions().timeZone);
    }

    if (scheduled) {
      query.set('open', 'true');
      for (const [key, value] of Object.entries(schedule)) {
        if (value !== '') {
          query.set(key, value);
        }
      }
    }

    xfetch(`${projectPrefix}/items?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        // archiving can leave the page past the end
        if (result.data.length === 0 && currentPage > 1) {
          currentPage = Math.max(1, Math.ceil(result.meta.count / pageLimit));
          getItems();
          return;
        }
        items = result.data;
        itemCount = result.meta.count;
        queryError = '';
        ready = true;
      })
      .catch(async error => {
        if (current !== request) {
          return;
        }
        // a query that can't be run says where it went wrong, and lists nothing rather than the items of the last one
        if (filters.query !== '' && error?.[1]?.status === 400) {
          queryError = (await apiErrorCode(error)) || $LL.workItemsError();
          items = [];
          itemCount = 0;
          ready = true;
          return;
        }
        notifications.danger($LL.workItemsError());
      });
  }

  // saving an item can bring in a new label to filter by
  function getLabels() {
    xfetch(`${projectPrefix}/item-labels`)
      .then(res => res.json())
      .then(result => {
        labels = result.data;
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  // what an address or a view names of a field the project doesn't have would be refused
  function keepKnownFields() {
    filters = withoutUnknownFields(
      filters,
      customFields.map(field => field.id),
    );
    layout = layoutWithoutUnknownFields(layout, customFields);
  }

  function handleFilter(values: ItemFilterValues) {
    filters = withoutUnknownFields(
      values,
      customFields.map(field => field.id),
    );
    writeFiltersToAddress(filters);
    currentPage = 1;
    getItems();
  }

  // the items are asked for again in the new layout, from the first page
  function changeLayout(next: ItemLayout) {
    layout = layoutWithoutUnknownFields(next, customFields);
    writeLayoutToAddress(next);
    currentPage = 1;
    getItems();
  }

  // a view brings its layout, and its filters then ask for the items
  function applyLayout(next: ItemLayout) {
    layout = layoutWithoutUnknownFields(next, customFields);
    writeLayoutToAddress(next);
  }

  function showLayout(name: 'list' | 'table') {
    if (layout.layout === name) {
      return;
    }
    // the list is in rank order, so that items can be dragged
    changeLayout(name === 'list' ? { ...defaultLayout(), columns: layout.columns } : { ...layout, layout: 'table' });
  }

  function saveColumns(columns: ItemTableColumn[]) {
    showColumns = false;
    layout = { ...layout, columns };
    writeLayoutToAddress(layout);
  }

  function handleReorder(itemId: string, afterId: string, beforeId: string) {
    xfetch(`${projectPrefix}/items/${itemId}/rank`, { method: 'PUT', body: { afterId, beforeId } })
      .then(getItems)
      .catch(async error => {
        notifications.danger(workflowErrorMessage(await apiErrorCode(error), $LL) || $LL.workItemRankError());
        getItems();
      });
  }

  function handleSelect(item: WorkItem, checked: boolean) {
    chosen = checked ? [...chosen, item] : chosen.filter(other => other.id !== item.id);
  }

  function selectPage(checked: boolean) {
    if (!checked) {
      chosen = chosen.filter(other => !items.some(item => item.id === other.id));
      return;
    }
    const added = items.filter(item => !chosenIds.includes(item.id));
    chosen = [...chosen, ...added.slice(0, exportMaxItems - chosen.length)];
  }

  function refreshAfterCreate() {
    getItems();
    getLabels();
  }

  function handleCreated() {
    showCreate = false;
    refreshAfterCreate();
  }

  // what was chosen is out of date once changed, so the selection starts over
  function handleBulkSaved() {
    showBulkEdit = false;
    chosen = [];
    getItems();
    getLabels();
  }

  function archiveChosen() {
    showBulkArchive = false;
    xfetch(`${projectPrefix}/item-bulk`, {
      method: 'PUT',
      body: { itemIds: activeChosen.map(item => item.id), archive: true },
    })
      .then(() => {
        notifications.success($LL.workItemsBulkArchived());
        handleBulkSaved();
      })
      .catch(() => {
        notifications.danger($LL.workItemsBulkArchiveError());
      });
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => {
    if (ready) {
      getItems();
      getLabels();
    }
  });

  // C creates an item from the keyboard
  $effect(() => {
    if (ready && !viewOnly) {
      return registerAction({ id: 'create-item', label: $LL.workItemCreate(), key: 'c', run: () => (showCreate = true) });
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(async context => {
        ({ projectName, meta, lookups, users, labels, releases, sprints } = context);
        rememberPeople(users);
        // the list is useful without them
        customFields = await xfetch(`${projectPrefix}/custom-fields`)
          .then(res => res.json())
          .then(result => result.data as CustomField[])
          .catch(() => []);
        rememberCustomFields(customFields);
        keepKnownFields();
        writeFiltersToAddress(filters);
        writeLayoutToAddress(layout);
        getItems();
      })
      .catch(function () {
        notifications.danger($LL.workItemsError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.workItems()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ItemListKeys selectable selectedCount={chosen.length} onClear={() => (chosen = [])} />

<ProjectPageLayout activePage="items" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 text-3xl font-semibold font-rajdhani dark:text-white break-words">
      <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
    </h1>

    <TableContainer>
      <TableNav
        title={$LL.workItems()}
        createBtnEnabled={ready && !viewOnly}
        createBtnText={$LL.workItemCreate()}
        createButtonHandler={() => (showCreate = true)}
        createBtnTestId="item-create"
      />
      {#if scheduled}
        <div
          class="mx-4 mb-3 flex items-center justify-between gap-3 rounded bg-indigo-50 dark:bg-indigo-900/40 px-3 py-2 text-sm text-indigo-900 dark:text-indigo-100"
          data-testid="schedule-window"
        >
          <span>
            {schedule.unscheduled === 'true'
              ? $LL.workloadItemsUnscheduled()
              : $LL.workloadItemsPlanned({ from: schedule.scheduledFrom, to: schedule.scheduledTo })}
          </span>
          <button class="font-semibold underline" onclick={clearSchedule} data-testid="schedule-window-clear">
            {$LL.workloadItemsClear()}
          </button>
        </div>
      {/if}
      <ItemFilters
        {releases}
        {sprints}
        {filters}
        {lookups}
        {users}
        {labels}
        {projectPrefix}
        {xfetch}
        {notifications}
        canShare={meta.canManage}
        {layout}
        {customFields}
        {queryError}
        onApplyLayout={applyLayout}
        onChange={handleFilter}
      />

      <div class="flex flex-wrap items-center gap-3 px-4 pb-3" data-testid="item-layout">
        <div role="group" aria-label={$LL.workItemLayout()} class="inline-flex overflow-hidden rounded-md border border-gray-300 dark:border-gray-600">
          {#each ['list', 'table'] as const as name (name)}
            <button
              type="button"
              class="px-3 py-1.5 text-sm {layout.layout === name
                ? 'bg-blue-600 text-white'
                : 'bg-white text-gray-800 hover:bg-gray-100 dark:bg-gray-800 dark:text-gray-200 dark:hover:bg-gray-700'}"
              aria-pressed={layout.layout === name}
              onclick={() => showLayout(name)}
              data-testid="layout-{name}"
            >
              {name === 'list' ? $LL.workItemLayoutList() : $LL.workItemLayoutTable()}
            </button>
          {/each}
        </div>
        {#if layout.layout === 'table'}
          <div class="min-w-44">
            <SelectInput
              value={layout.groupBy}
              aria-label={$LL.workItemTableGroupBy()}
              onchange={event => changeLayout({ ...layout, groupBy: event.currentTarget.value })}
              data-testid="table-group-by"
            >
              <option value="">{$LL.workItemTableGroupNone()}</option>
              {#each groupings.filter(grouping => fieldEnabled(grouping, featureOn)) as grouping (grouping)}
                <option value={grouping}>{$LL.workItemTableGroupBy()}: {groupingLabel(grouping)}</option>
              {/each}
              {#each groupableFields as field (field.id)}
                <option value="cf.{field.id}">{$LL.workItemTableGroupBy()}: {field.name}</option>
              {/each}
            </SelectInput>
          </div>
          <HollowButton onClick={() => (showColumns = true)} testid="table-columns">
            {$LL.workItemTableColumns()}
          </HollowButton>
        {/if}
      </div>

      {#if chosen.length}
        <div class="flex flex-wrap items-center gap-3 px-4 py-2 text-gray-800 dark:text-gray-200">
          <span role="status">{$LL.workItemsSelected({ count: chosen.length })}</span>
          {#if !viewOnly && activeChosen.length}
            <HollowButton color="blue" onClick={() => (showBulkEdit = true)} testid="bulk-edit">
              {$LL.workItemsBulkEdit()}
            </HollowButton>
            <HollowButton color="red" onClick={() => (showBulkArchive = true)} testid="bulk-archive">
              {$LL.workItemsBulkArchive()}
            </HollowButton>
          {/if}
          {#if !viewOnly && AppConfig.FeaturePoker && featureOn('poker') && activeChosen.length}
            <SolidButton onClick={() => (showCreateGame = true)} testid="game-from-items">
              {$LL.gameFromItemsCreate()}
            </SolidButton>
          {/if}
          <ExportItems itemIds={chosenIds} {projectPrefix} {xfetch} {notifications} />
          <HollowButton onClick={() => (chosen = [])}>{$LL.workItemsSelectNone()}</HollowButton>
          {#if chosen.length >= exportMaxItems}
            <span class="text-sm">{$LL.gameItemsLimit({ count: exportMaxItems })}</span>
          {/if}
        </div>
      {/if}

      {#if items.length}
        <label class="flex w-fit cursor-pointer items-center gap-3 px-4 py-2 text-sm text-gray-600 dark:text-gray-400">
          <input
            type="checkbox"
            class="h-4 w-4 cursor-pointer"
            checked={pageChosen}
            disabled={!pageChosen && chosen.length >= exportMaxItems}
            onchange={event => selectPage(event.currentTarget.checked)}
          />
          {$LL.workItemsSelectPage()}
        </label>
      {/if}

      {#if ready && items.length === 0}
        <p class="px-4 py-8 text-center text-gray-600 dark:text-gray-400">
          {filtered ? $LL.workItemsNoneMatch() : $LL.workItemsNone()}
        </p>
      {:else}
        {#if layout.layout === 'table'}
          <ItemTable
            {items}
            {lookups}
            {projectId}
            {layout}
            fields={customFields}
            {blocked}
            {blockers}
            selected={chosenIds}
            maxSelected={exportMaxItems}
            onSelect={handleSelect}
            onSort={sort => changeLayout({ ...layout, ...nextSort(layout, sort) })}
          />
        {:else}
          <!-- a filtered list has gaps, so it can't say where an item should go -->
          <ItemList
            {items}
            {lookups}
            {projectId}
            {blocked}
            {blockers}
            sortable={!filtered}
            onReorder={handleReorder}
            selected={chosenIds}
            maxSelected={exportMaxItems}
            onSelect={handleSelect}
          />
        {/if}
      {/if}

      {#if itemCount > pageLimit}
        <TableFooter bind:current={currentPage} num_items={itemCount} per_page={pageLimit} on:navigate={getItems} />
      {/if}
    </TableContainer>

    {#if showColumns}
      <ItemTableColumns fields={customFields} columns={layout.columns} toggleClose={() => (showColumns = false)} onSave={saveColumns} />
    {/if}
    {#if showBulkEdit}
      <BulkEditItems
        items={activeChosen}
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
    {#if showBulkArchive}
      <DeleteConfirmation
        toggleDelete={() => (showBulkArchive = false)}
        handleDelete={archiveChosen}
        permanent={false}
        confirmText={$LL.workItemsBulkArchiveConfirm()}
        confirmBtnText={$LL.workItemArchive()}
        ariaLabel={$LL.workItemsBulkArchive()}
      />
    {/if}

    {#if showCreateGame}
      <CreateGameFromItems
        items={activeChosen}
        initial={activeChosen.slice(0, gameMaxItems).map(item => item.id)}
        gameName={projectName}
        {projectId}
        toggleClose={() => (showCreateGame = false)}
        {router}
        {xfetch}
        {notifications}
      />
    {/if}

    {#if showCreate}
      <ItemForm
        {releases}
        {sprints}
        {lookups}
        {users}
        {projectPrefix}
        toggleClose={() => (showCreate = false)}
        handleSaved={handleCreated}
        onAnother={refreshAfterCreate}
        {xfetch}
        {notifications}
      />
    {/if}
  </div>
</ProjectPageLayout>
