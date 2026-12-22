<script lang="ts">
  import { onMount } from 'svelte';
  import ItemBadge from '../workitem/ItemBadge.svelte';
  import ItemQueryBox from '../workitem/ItemQueryBox.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import CrossBulkEdit from './CrossBulkEdit.svelte';
  import { apiErrorCode, itemLookupName, workflowErrorMessage } from '../workitem/itemLookups';
  import { crossItemsCsv, downloadCsv, groupOf } from './crossItems';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CrossItem, QueryView, QueryViewGroup } from '../../types/workitem';
  import type { CrossFailure, CrossResult, Named } from './crossBulk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  const pageLimit = 50;
  const groups: QueryViewGroup[] = ['project', 'type', 'status', 'priority', 'assignee', 'sprint', 'release'];

  type Share = { scope: 'team' | 'organization'; id: string; name: string };

  let views = $state<QueryView[]>([]);
  let currentId = $state('');
  let query = $state('');
  let groupBy = $state<QueryViewGroup | ''>('');
  let archivedProjects = $state(false);
  let items = $state<CrossItem[]>([]);
  let count = $state(0);
  let loaded = $state(false);
  let queryError = $state('');
  let naming = $state(false);
  let name = $state('');
  let shareWith = $state('');
  let shares = $state<Share[]>([]);
  let saving = $state(false);
  let removing = $state(false);
  let exporting = $state(false);
  let chosenIds = $state<string[]>([]);
  let editing = $state(false);
  // the last bulk change that left some items as they were
  let outcome = $state.raw<(CrossResult & { total: number; names: Partial<Record<Named, string>> }) | null>(null);
  // a slower, older response must not replace a newer one
  let request = 0;

  const chosen = $derived(items.filter(item => chosenIds.includes(item.id)));
  // archived items can't be changed
  const choosable = $derived(items.filter(item => !item.archivedAt));
  const allChosen = $derived(choosable.length > 0 && choosable.every(item => chosenIds.includes(item.id)));

  const url = $derived(`/api/users/${$user.id}/item-query-views`);
  const current = $derived(views.find(view => view.id === currentId));
  const changed = $derived(
    current !== undefined &&
      (current.query !== query || current.groupBy !== groupBy || current.includeArchivedProjects !== archivedProjects),
  );
  const systemViews = $derived(views.filter(view => view.system));
  const ownViews = $derived(views.filter(view => !view.system && view.scope === 'personal'));
  const sharedViews = $derived(views.filter(view => view.scope !== 'personal'));

  const viewName = (view: QueryView) =>
    view.system
      ? { assigned: $LL.myWorkAssigned(), reported: $LL.myWorkReported(), watching: $LL.myWorkWatching() }[view.id] ?? view.name
      : view.name;
  // the heading of a group, as the lists of work items name types, statuses and priorities
  const groupLabel = (item: CrossItem) =>
    groupBy === 'type'
      ? itemLookupName(item.type as any, 'types', $LL)
      : groupBy === 'status'
        ? itemLookupName(item.status as any, 'statuses', $LL)
        : groupBy === 'priority' && item.priority
          ? itemLookupName(item.priority as any, 'priorities', $LL)
          : groupOf(item, groupBy);
  const groupName = (group: QueryViewGroup) =>
    ({
      project: $LL.project(),
      type: $LL.workItemType(),
      status: $LL.workItemStatus(),
      priority: $LL.workItemPriority(),
      assignee: $LL.workItemAssignees(),
      sprint: $PL.workItemSprint(),
      release: $LL.workItemRelease(),
    })[group];

  const choose = (id: string, checked: boolean) => {
    chosenIds = checked ? [...chosenIds, id] : chosenIds.filter(have => have !== id);
  };

  function failureReason(failure: CrossFailure, names: Partial<Record<Named, string>>) {
    if (failure.missing) {
      const name = names[failure.missing] ?? '';
      return {
        status: $LL.queryViewsBulkNoStatus,
        type: $LL.queryViewsBulkNoType,
        priority: $LL.queryViewsBulkNoPriority,
      }[failure.missing]({ name });
    }
    const reasons: Record<string, () => string> = {
      VIEWER_READ_ONLY: $LL.queryViewsBulkReadOnly,
      PROJECT_ARCHIVED: $LL.queryViewsBulkProjectArchived,
      ITEM_ARCHIVED: $LL.queryViewsBulkItemArchived,
      ITEM_PARENT_INVALID: $LL.queryViewsBulkHierarchy,
      ITEM_CHILDREN_INVALID: $LL.queryViewsBulkHierarchy,
      ITEM_ASSIGNEE_INVALID: $LL.workItemAssigneeInvalid,
      ITEM_DATES_INVALID: $LL.workItemDatesInvalid,
      ITEM_LABEL_INVALID: $LL.workItemLabelInvalid,
    };

    return reasons[failure.code]?.() ?? (workflowErrorMessage(failure.code, $LL) || $LL.queryViewsBulkFailed());
  }

  // what was chosen is out of date once changed, so the selection starts over
  function handleBulkDone(result: CrossResult, names: Partial<Record<Named, string>>) {
    editing = false;
    // counted from the result, as the selection can change while it is being saved
    const total = result.failures.reduce((sum, failure) => sum + failure.itemKeys.length, result.changed);
    outcome = result.failures.length ? { ...result, total, names } : null;
    if (!result.failures.length) notifications.success($LL.workItemsBulkSaved());
    getItems(0);
  }

  function getItems(offset: number) {
    const current = ++request;
    // a different list starts with nothing chosen
    if (!offset) chosenIds = [];
    const params = new URLSearchParams({
      query,
      limit: String(pageLimit),
      offset: String(offset),
      tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
    });
    if (groupBy) params.set('groupBy', groupBy);
    if (archivedProjects) params.set('archivedProjects', 'true');

    xfetch(`/api/users/${$user.id}/item-query?${params}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) return;
        const page: CrossItem[] = result.data ?? [];
        // changes made since the first page was read can repeat an item on the next
        items = offset ? [...items, ...page.filter(item => !items.some(have => have.id === item.id))] : page;
        count = result.meta?.count ?? items.length;
        queryError = '';
        loaded = true;
      })
      .catch(async error => {
        if (current !== request) return;
        // a query that can't be run says where it went wrong
        if (error?.[1]?.status === 400) {
          queryError = (await apiErrorCode(error)) || $LL.queryViewsError();
          items = [];
          count = 0;
          loaded = true;
          return;
        }
        notifications.danger($LL.queryViewsError());
      });
  }

  // what is asked for no longer is the view of My work that was opened
  function detach() {
    if (current?.system) currentId = '';
  }

  function run(next: string) {
    outcome = null;
    query = next;
    detach();
    getItems(0);
  }

  function open(view: QueryView | undefined) {
    currentId = view?.id ?? '';
    if (!view) return;
    outcome = null;
    query = view.query;
    groupBy = view.groupBy;
    archivedProjects = view.includeArchivedProjects;
    naming = false;
    getItems(0);
  }

  function loadViews(chosen = '') {
    return xfetch(url)
      .then(res => res.json())
      .then(result => {
        views = result.data ?? [];
        if (chosen) currentId = chosen;
      })
      .catch(() => notifications.danger($LL.queryViewsError()));
  }

  function startNaming() {
    name = '';
    shareWith = '';
    naming = true;
  }

  const body = () => ({ query, groupBy, includeArchivedProjects: archivedProjects });

  async function save(event: Event) {
    event.preventDefault();
    const share = shares.find(s => `${s.scope}:${s.id}` === shareWith);
    saving = true;
    try {
      const result = await xfetch(url, {
        method: 'POST',
        body: { ...body(), name: name.trim(), scope: share?.scope ?? 'personal', scopeId: share?.id ?? '' },
      }).then(res => res.json());
      naming = false;
      await loadViews(result.data.id);
      notifications.success($LL.queryViewsSaved());
    } catch (error) {
      notifications.danger((await apiErrorCode(error)) || $LL.queryViewsSaveError());
    } finally {
      saving = false;
    }
  }

  async function update() {
    if (!current) return;
    saving = true;
    try {
      await xfetch(`${url}/${current.id}`, { method: 'PUT', body: { ...body(), name: current.name } });
      await loadViews(current.id);
      notifications.success($LL.queryViewsSaved());
    } catch (error) {
      notifications.danger((await apiErrorCode(error)) || $LL.queryViewsSaveError());
    } finally {
      saving = false;
    }
  }

  async function remove() {
    if (!current) return;
    removing = false;
    try {
      await xfetch(`${url}/${current.id}`, { method: 'DELETE' });
      currentId = '';
      await loadViews();
      notifications.success($LL.queryViewsDeleted());
    } catch {
      notifications.danger($LL.queryViewsSaveError());
    }
  }

  // every page of the results, up to what the server hands out in one go
  async function exportCsv() {
    exporting = true;
    try {
      const all: CrossItem[] = [];
      for (let offset = 0; offset < 1000; offset += 100) {
        const params = new URLSearchParams({
          query,
          limit: '100',
          offset: String(offset),
          tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
        });
        if (groupBy) params.set('groupBy', groupBy);
        if (archivedProjects) params.set('archivedProjects', 'true');
        const result = await xfetch(`/api/users/${$user.id}/item-query?${params}`).then(res => res.json());
        all.push(...(result.data ?? []));
        if (all.length >= (result.meta?.count ?? 0)) break;
      }
      downloadCsv('work-items.csv', crossItemsCsv(all));
    } catch {
      notifications.danger($LL.queryViewsError());
    } finally {
      exporting = false;
    }
  }

  // the teams and organizations the person administers, which they can share a view with
  function loadShares() {
    const admin = (list: any[]) => (list ?? []).filter(entry => entry.role === 'ADMIN');
    Promise.all([
      xfetch(`/api/users/${$user.id}/teams?limit=100`).then(res => res.json()),
      xfetch(`/api/users/${$user.id}/organizations?limit=100`).then(res => res.json()),
    ])
      .then(([teams, organizations]) => {
        shares = [
          ...admin(teams.data).map(t => ({ scope: 'team' as const, id: t.id, name: t.name })),
          ...admin(organizations.data).map(o => ({ scope: 'organization' as const, id: o.id, name: o.name })),
        ];
      })
      .catch(() => {
        shares = [];
      });
  }

  onMount(async () => {
    loadShares();
    await loadViews();
    open(views[0]);
  });
</script>

<section class="mb-8" data-testid="query-views">
  <h2 class="mb-1 text-2xl font-bold text-slate-900 dark:text-white">{$LL.workItems()}</h2>
  <p class="mb-4 text-slate-600 dark:text-slate-400">{$LL.queryViewsIntro()}</p>

  <div class="mb-3 flex flex-wrap items-center gap-3">
    <div class="min-w-64">
      <SelectInput
        value={currentId}
        aria-label={$LL.queryViewsPick()}
        onchange={(event: Event) => open(views.find(view => view.id === (event.target as HTMLSelectElement).value))}
        data-testid="query-view-select"
      >
        {#if !current}<option value="">{$LL.queryViewsPick()}</option>{/if}
        <optgroup label={$LL.myWork()}>
          {#each systemViews as view (view.id)}<option value={view.id}>{viewName(view)}</option>{/each}
        </optgroup>
        {#if ownViews.length}
          <optgroup label={$LL.queryViewsMine()}>
            {#each ownViews as view (view.id)}<option value={view.id}>{view.name}</option>{/each}
          </optgroup>
        {/if}
        {#if sharedViews.length}
          <optgroup label={$LL.queryViewsShared()}>
            {#each sharedViews as view (view.id)}
              <option value={view.id}>{view.name} ({view.scopeName})</option>
            {/each}
          </optgroup>
        {/if}
      </SelectInput>
    </div>
    <div class="min-w-48">
      <SelectInput
        value={groupBy}
        aria-label={$LL.queryViewsGroupBy()}
        onchange={(event: Event) => {
          groupBy = (event.target as HTMLSelectElement).value as QueryViewGroup | '';
          detach();
          getItems(0);
        }}
        data-testid="query-view-group"
      >
        <option value="">{$LL.queryViewsNoGroup()}</option>
        {#each groups as group (group)}<option value={group}>{$LL.queryViewsGroupBy()}: {groupName(group)}</option>{/each}
      </SelectInput>
    </div>
    <Checkbox
      bind:checked={archivedProjects}
      label={$LL.queryViewsArchived()}
      id="query-view-archived"
      onchange={() => {
        detach();
        getItems(0);
      }}
    />
  </div>

  <ItemQueryBox
    value={query}
    source={{ lookups: { types: [], statuses: [], priorities: [] }, users: [] }}
    error={queryError}
    onRun={run}
  />

  <div class="my-3 flex flex-wrap items-center gap-2">
    {#if naming}
      <form onsubmit={save} class="flex flex-wrap items-center gap-2">
        <TextInput
          bind:value={name}
          aria-label={$LL.queryViewsName()}
          placeholder={$LL.queryViewsName()}
          maxlength={60}
          data-testid="query-view-name"
        />
        {#if shares.length}
          <SelectInput bind:value={shareWith} aria-label={$LL.queryViewsShareWith()} data-testid="query-view-share">
            <option value="">{$LL.queryViewsOnlyMe()}</option>
            {#each shares as share (`${share.scope}:${share.id}`)}
              <option value="{share.scope}:{share.id}">{$LL.queryViewsShareWith()}: {share.name}</option>
            {/each}
          </SelectInput>
        {/if}
        <SolidButton type="submit" disabled={saving || name.trim() === '' || query === ''} testid="query-view-save">
          {$LL.save()}
        </SolidButton>
        <HollowButton onClick={() => (naming = false)}>{$LL.cancel()}</HollowButton>
      </form>
    {:else}
      <HollowButton onClick={startNaming} disabled={query === ''} testid="query-view-new">
        {$LL.queryViewsSave()}
      </HollowButton>
      {#if current && !current.system && current.canEdit}
        <HollowButton onClick={update} disabled={saving || !changed} testid="query-view-update">
          {$LL.queryViewsUpdate()}
        </HollowButton>
        <HollowButton onClick={() => (removing = true)} color="red" testid="query-view-delete">
          {$LL.queryViewsDelete()}
        </HollowButton>
      {/if}
      <HollowButton onClick={exportCsv} disabled={exporting || count === 0} testid="query-view-export">
        {$LL.queryViewsExport()}
      </HollowButton>
    {/if}
  </div>

  {#if loaded}
    <p class="mb-2 text-sm text-slate-600 dark:text-slate-400" data-testid="query-view-count">
      {$LL.queryViewsCount({ count })}
    </p>
  {/if}

  {#if outcome}
    <div
      class="mb-3 rounded-lg border border-amber-300 bg-amber-50 p-3 text-sm text-amber-900 dark:border-amber-700 dark:bg-amber-900/30 dark:text-amber-100"
      role="status"
      data-testid="query-view-bulk-failures"
    >
      <p class="font-semibold">{$LL.queryViewsBulkResult({ changed: outcome.changed, total: outcome.total })}</p>
      <ul class="my-2 space-y-1">
        {#each outcome.failures as failure (`${failure.projectId}:${failure.missing ?? failure.code}`)}
          <li>
            <span class="font-semibold">{failure.projectName}:</span>
            {failureReason(failure, outcome.names)}
            <span class="font-mono text-xs" dir="ltr">{failure.itemKeys.join(', ')}</span>
          </li>
        {/each}
      </ul>
      <button type="button" class="underline" onclick={() => (outcome = null)}>{$LL.dismiss()}</button>
    </div>
  {/if}

  {#if chosen.length}
    <div class="mb-2 flex flex-wrap items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
      <span>{$LL.workItemsSelected({ count: chosen.length })}</span>
      <SolidButton onClick={() => (editing = true)} testid="query-view-bulk-edit">
        {$LL.workItemsBulkEdit()}
      </SolidButton>
      <HollowButton onClick={() => (chosenIds = [])}>{$LL.workItemsSelectNone()}</HollowButton>
    </div>
  {/if}

  {#if loaded && items.length === 0}
    <p class="py-6 text-center text-slate-600 dark:text-slate-400">{$LL.queryViewsEmpty()}</p>
  {:else if items.length}
    <div class="overflow-x-auto rounded-xl border border-slate-200 bg-white dark:border-slate-700 dark:bg-slate-900/60">
      <table class="w-full text-start text-sm" data-testid="query-view-table">
        <thead class="bg-slate-50 text-slate-700 dark:bg-slate-800 dark:text-slate-300">
          <tr>
            <th class="w-10 px-3 py-2">
              <input
                type="checkbox"
                class="h-4 w-4 cursor-pointer"
                aria-label={$LL.workItemsSelectAll()}
                checked={allChosen}
                indeterminate={!allChosen && chosen.length > 0}
                disabled={choosable.length === 0}
                onchange={event => (chosenIds = event.currentTarget.checked ? choosable.map(item => item.id) : [])}
              />
            </th>
            <th class="px-3 py-2 text-start">{$LL.queryViewsItem()}</th>
            <th class="px-3 py-2 text-start">{$LL.project()}</th>
            <th class="px-3 py-2 text-start">{$LL.workItemType()}</th>
            <th class="px-3 py-2 text-start">{$LL.workItemStatus()}</th>
            <th class="px-3 py-2 text-start">{$LL.workItemPriority()}</th>
            <th class="px-3 py-2 text-start">{$LL.workItemAssignees()}</th>
            <th class="px-3 py-2 text-start">{$LL.queryViewsUpdated()}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-200 text-slate-800 dark:divide-slate-700 dark:text-slate-200">
          {#each items as item, index (item.id)}
            {@const group = groupOf(item, groupBy)}
            {#if groupBy && (index === 0 || groupOf(items[index - 1], groupBy) !== group)}
              <tr class="bg-slate-100 dark:bg-slate-800" data-testid="query-view-group-row">
                <th colspan="8" class="px-3 py-1.5 text-start font-semibold text-slate-800 dark:text-slate-200">
                  {groupLabel(item) || $LL.queryViewsNoValue()}
                </th>
              </tr>
            {/if}
            <tr data-testid="query-view-row">
              <td class="px-3 py-2">
                <input
                  type="checkbox"
                  class="h-4 w-4 cursor-pointer"
                  aria-label={$LL.workItemSelect({ key: item.itemKey })}
                  checked={chosenIds.includes(item.id)}
                  disabled={Boolean(item.archivedAt)}
                  onchange={event => choose(item.id, event.currentTarget.checked)}
                />
              </td>
              <td class="px-3 py-2">
                <a
                  class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href="{appRoutes.projects}/{item.projectId}/items/{item.id}"
                >
                  <span class="me-1 font-mono text-xs" dir="ltr">{item.itemKey}</span>
                  {item.title}
                </a>
              </td>
              <td class="px-3 py-2">
                <a class="hover:underline" href="{appRoutes.projects}/{item.projectId}">{item.projectName}</a>
              </td>
              <td class="px-3 py-2"><ItemBadge entry={item.type as any} kind="types" /></td>
              <td class="px-3 py-2"><ItemBadge entry={item.status as any} kind="statuses" /></td>
              <td class="px-3 py-2">
                {#if item.priority}<ItemBadge entry={item.priority as any} kind="priorities" />{/if}
              </td>
              <td class="px-3 py-2">{item.assignees.map(a => a.name).join(', ')}</td>
              <td class="px-3 py-2 whitespace-nowrap">{new Date(item.updatedAt).toLocaleDateString()}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    {#if items.length < count}
      <div class="mt-4 text-center">
        <HollowButton onClick={() => getItems(items.length)}>{$LL.projectLoadMore()}</HollowButton>
      </div>
    {/if}
  {/if}
</section>

{#if editing}
  <CrossBulkEdit items={chosen} toggleClose={() => (editing = false)} handleDone={handleBulkDone} {xfetch} />
{/if}

{#if removing && current}
  <DeleteConfirmation
    toggleDelete={() => (removing = false)}
    handleDelete={remove}
    confirmText={$LL.workItemViewDeleteConfirm({ name: current.name })}
    confirmBtnText={$LL.delete()}
  />
{/if}
