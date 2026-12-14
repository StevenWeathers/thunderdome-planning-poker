<script lang="ts">
  import { onMount, tick } from 'svelte';
  import {
    ArrowDown,
    ArrowUp,
    Download,
    Image as ImageIcon,
    Keyboard,
    Lock,
    Plus,
    Printer,
    Share2,
    TriangleAlert,
    X,
  } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Calendar from '../timeline/Calendar.svelte';
  import RoadmapBoard from './RoadmapBoard.svelte';
  import RoadmapTable from './RoadmapTable.svelte';
  import RoadmapWatchButton from './RoadmapWatchButton.svelte';
  import { drawRoadmapImage } from './roadmapImage';
  import Timeline from '../timeline/Timeline.svelte';
  import AddRoadmapItems from './AddRoadmapItems.svelte';
  import CreateRoadmapItem from './CreateRoadmapItem.svelte';
  import RoadmapHealth from './RoadmapHealth.svelte';
  import RoadmapHistory from './RoadmapHistory.svelte';
  import RoadmapShare from './RoadmapShare.svelte';
  import RoadmapShortcuts from './RoadmapShortcuts.svelte';
  import { showShortcutHelp } from '../work/shortcuts';
  import RoadmapViews from './RoadmapViews.svelte';
  import {
    blockerConflicts,
    moveRoadmapItem,
    roadmapCsv,
    roadmapItemProgress,
    roadmapLiveProjects,
    roadmapProgress,
  } from './roadmapPlan';
  import { watchProject } from '../project/projectLive';
  import { timelineZooms, type TimelineZoom } from '../timeline/timelineLayout';
  import { roadmapItemHref, roadmapRows } from './roadmapScope';
  import { saveRoadmapItemDates } from './roadmapDates';
  import {
    filterRoadmapItems,
    groupRoadmapItems,
    isRoadmapViewFiltered,
    roadmapPeopleAndPriorities,
    roadmapDisplays,
    roadmapGroupings,
    roadmapGroupOf,
    roadmapProjects,
    roadmapViewFromAddress,
    writeRoadmapViewToAddress,
    type RoadmapDisplay,
    type RoadmapGroupNames,
    type RoadmapGrouping,
  } from './roadmapView';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Roadmap, RoadmapItem } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the roadmaps */
    apiPrefix: string;
    roadmapId: string;
    /** may add and remove what is on the roadmap */
    canManage: boolean;
    /** told the roadmap's name once it is loaded, for the page's heading */
    onLoaded?: (roadmap: Roadmap) => void;
  }

  let { xfetch, notifications, apiPrefix, roadmapId, canManage, onLoaded }: Props = $props();

  const roadmapPrefix = $derived(`${apiPrefix}/roadmaps/${roadmapId}`);

  let roadmap = $state<Roadmap | null>(null);
  let items = $state<RoadmapItem[]>([]);
  let zoom = $state<TimelineZoom | 'fit'>('months');
  let ready = $state(false);
  let showAdd = $state(false);
  let showShare = $state(false);
  let showCreate = $state(false);
  // bumped when someone else changed the roadmap, so that what it holds besides its items is read again
  let liveVersion = $state(0);

  // YYYY-MM-DD in the viewer's day
  const today = new Date().toLocaleDateString('en-CA');
  // how the roadmap is looked at is in the address, so that a link shows it the same
  let view = $state(roadmapViewFromAddress(window.location.search));
  $effect(() => writeRoadmapViewToAddress(view));

  const groupNames = $derived<RoadmapGroupNames>({
    todo: $LL.workItemStatusToDo(),
    in_progress: $LL.workItemStatusInProgress(),
    done: $LL.workItemStatusDone(),
    release: $LL.roadmapKindRelease(),
    restricted: $LL.roadmapRestricted(),
    noPriority: $LL.roadmapGroupNoPriority(),
    unassigned: $LL.roadmapGroupUnassigned(),
    other: $LL.roadmapGroupOther(),
  });
  const groupLabels = $derived<Record<RoadmapGrouping, string>>({
    none: $LL.roadmapGroupNone(),
    status: $LL.roadmapGroupStatus(),
    project: $LL.roadmapGroupProject(),
    type: $LL.roadmapGroupType(),
    priority: $LL.roadmapGroupPriority(),
    assignee: $LL.roadmapGroupAssignee(),
  });
  const displayLabels = $derived<Record<RoadmapDisplay, string>>({
    timeline: $LL.roadmapDisplayTimeline(),
    calendar: $LL.roadmapDisplayCalendar(),
    board: $LL.roadmapDisplayBoard(),
    table: $LL.roadmapDisplayTable(),
  });
  const projects = $derived(roadmapProjects(items));
  const people = $derived(roadmapPeopleAndPriorities(items));
  // those the view shows, those of a group together
  const shown = $derived(groupRoadmapItems(filterRoadmapItems(items, view), view.group, groupNames).flatMap(g => g.items));
  const rows = $derived(
    roadmapRows(shown, {
      editable: true,
      groupOf: view.group === 'none' ? undefined : item => roadmapGroupOf(item, view.group, groupNames),
    }),
  );
  const zoomNames = $derived<Record<TimelineZoom | 'fit', string>>({
    fit: $LL.timelineZoomFit(),
    weeks: $LL.timelineZoomWeeks(),
    months: $LL.timelineZoomMonths(),
    quarters: $LL.timelineZoomQuarters(),
  });
  const progress = $derived(roadmapProgress(items));
  // the work that is to end after what it blocks starts
  const conflicts = $derived(blockerConflicts(items));
  const dates = (item: RoadmapItem) => [item.startDate, item.endDate].filter(Boolean).join(' – ');

  // printed at the zoom that fits the most on a page, and then back to the one it was at
  async function print() {
    const before = zoom;
    zoom = 'quarters';
    await tick();
    window.addEventListener(
      'afterprint',
      () => {
        zoom = before;
      },
      { once: true },
    );
    window.print();
  }

  const fileName = () => `roadmap-${(roadmap?.name ?? 'export').replace(/[^\w-]+/g, '-')}`;

  // the timeline of what the view shows, as a picture
  function downloadImage() {
    const canvas = drawRoadmapImage(rows, {
      title: roadmap?.name ?? '',
      today,
      locale: $locale,
      undatedNote: count => $LL.roadmapImageUndated({ count }),
    });
    if (!canvas) {
      return;
    }
    canvas.toBlob(blob => {
      if (!blob) {
        return;
      }
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = `${fileName()}.png`;
      link.click();
      URL.revokeObjectURL(url);
    }, 'image/png');
  }

  // what the view shows, as the viewer is given it
  function download() {
    const csv = roadmapCsv(shown, {
      key: $LL.roadmapColumnKey(),
      title: $LL.workItemTitle(),
      type: $LL.workItemType(),
      release: $LL.roadmapKindRelease(),
      project: $LL.project(),
      status: $LL.workItemStatus(),
      start: $LL.workItemStartDate(),
      end: $LL.workItemEndDate(),
      progress: $LL.asyncProgress(),
      blockedBy: $LL.workItemLinkBlockedBy(),
      categories: {
        todo: $LL.workItemStatusToDo(),
        in_progress: $LL.workItemStatusInProgress(),
        done: $LL.workItemStatusDone(),
      },
    });
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = `${fileName()}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  }

  // read again, without the page starting over, once others have changed the roadmap or work on it
  function refresh() {
    Promise.all([
      xfetch(roadmapPrefix).then(res => res.json()),
      xfetch(`${roadmapPrefix}/items`).then(res => res.json()),
    ])
      .then(([found, list]) => {
        roadmap = found.data;
        items = list.data;
        liveVersion++;
        onLoaded?.(found.data);
      })
      .catch(() => {
        // the next change reads it again
      });
  }

  // the roadmap of a project is that project's, so it is followed with no work on it too
  const ownProject = $derived(apiPrefix.match(/^\/api\/projects\/([^/]+)$/)?.[1] ?? '');
  const liveKey = $derived(roadmapLiveProjects(items, ownProject).join(','));
  $effect(() => {
    if (!ready || !liveKey) {
      return;
    }
    const stops = liveKey.split(',').map(id => watchProject(id, refresh, false));

    return () => stops.forEach(stop => stop());
  });

  function move(item: RoadmapItem, direction: -1 | 1) {
    const order = moveRoadmapItem(items, shown, item.id, direction);
    if (!order) {
      return;
    }
    const before = items;
    items = order.map(id => items.find(found => found.id === id)!);

    xfetch(`${roadmapPrefix}/items/order`, { method: 'PUT', body: { ids: order } }).catch(() => {
      items = before;
      notifications.danger($LL.roadmapError());
    });
  }

  function load() {
    Promise.all([
      xfetch(roadmapPrefix).then(res => res.json()),
      xfetch(`${roadmapPrefix}/items`).then(res => res.json()),
    ])
      .then(([found, list]) => {
        roadmap = found.data;
        items = list.data;
        ready = true;
        onLoaded?.(found.data);
      })
      .catch(() => {
        notifications.danger($LL.roadmapError());
      });
  }

  // dragging a bar changes the dates of its work item or release in its project, which says if it may
  function changeDates(id: string, start: string, end: string) {
    const item = items.find(found => found.id === id);
    if (!item) {
      return;
    }
    const before = items;
    items = items.map(found => (found.id === id ? { ...found, startDate: start, endDate: end } : found));

    saveRoadmapItemDates(xfetch, item, start, end).catch(() => {
      items = before;
      notifications.danger($LL.roadmapDatesError());
    });
  }

  function remove(item: RoadmapItem) {
    xfetch(`${roadmapPrefix}/items/${item.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.roadmapItemRemoved());
        load();
      })
      .catch(() => {
        notifications.danger($LL.roadmapItemRemoveError());
      });
  }

  onMount(load);
</script>

<div class="text-gray-800 dark:text-gray-200" data-roadmap-page>
  {#if ready && roadmap}
    <RoadmapShortcuts
      items={shown}
      {canManage}
      viewNames={displayLabels}
      onView={display => (view.display = display)}
      onAdd={() => (showAdd = true)}
      onCreate={() => (showCreate = true)}
    />
    {#if roadmap.description}
      <p class="mb-4 whitespace-pre-line break-words text-gray-600 dark:text-gray-400">{roadmap.description}</p>
    {/if}

    <div class="mb-4 flex flex-wrap items-center justify-between gap-3 print:hidden">
      <div class="flex flex-wrap gap-3">
        <div class="min-w-48">
          <SelectInput bind:value={view.display} aria-label={$LL.roadmapDisplay()}>
            {#each roadmapDisplays as option (option)}
              <option value={option}>{displayLabels[option]}</option>
            {/each}
          </SelectInput>
        </div>
        {#if view.display === 'timeline'}
          <div class="min-w-48">
            <SelectInput bind:value={zoom} aria-label={$LL.timelineZoom()}>
              {#each [...Object.keys(timelineZooms), 'fit'] as option (option)}
                <option value={option}>{zoomNames[option as TimelineZoom | 'fit']}</option>
              {/each}
            </SelectInput>
          </div>
        {/if}
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          class="inline-flex items-center rounded-full border border-slate-200 bg-slate-50 p-2 text-slate-700 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-slate-400 dark:border-gray-600 dark:bg-gray-800 dark:text-slate-200 dark:hover:bg-gray-700/80"
          aria-label={$LL.shortcutsTitle()}
          title={$LL.shortcutsTitle()}
          onclick={() => ($showShortcutHelp = true)}
          data-testid="roadmap-shortcuts"
        >
          <Keyboard class="h-5 w-5" aria-hidden="true" />
        </button>
        <RoadmapWatchButton {xfetch} {notifications} {roadmapPrefix} />
        <HollowButton onClick={print} testid="roadmap-print" disabled={shown.length === 0}>
          <span class="inline-flex items-center gap-1">
            <Printer class="h-4 w-4" aria-hidden="true" />
            {$LL.roadmapPrint()}
          </span>
        </HollowButton>
        <HollowButton onClick={downloadImage} testid="roadmap-image" disabled={!rows.some(row => row.start || row.end)}>
          <span class="inline-flex items-center gap-1">
            <ImageIcon class="h-4 w-4" aria-hidden="true" />
            {$LL.roadmapImage()}
          </span>
        </HollowButton>
        <HollowButton onClick={download} testid="roadmap-export" disabled={shown.length === 0}>
          <span class="inline-flex items-center gap-1">
            <Download class="h-4 w-4" aria-hidden="true" />
            {$LL.roadmapExport()}
          </span>
        </HollowButton>
      {#if canManage}
        <HollowButton onClick={() => (showShare = true)} testid="roadmap-share">
          <span class="inline-flex items-center gap-1">
            <Share2 class="h-4 w-4" aria-hidden="true" />
            {$LL.roadmapShare()}
          </span>
        </HollowButton>
        <HollowButton onClick={() => (showCreate = true)} testid="roadmap-create-item">
          <span class="inline-flex items-center gap-1">
            <Plus class="h-4 w-4" aria-hidden="true" />
            {$LL.roadmapCreateItem()}
          </span>
        </HollowButton>
        <SolidButton onClick={() => (showAdd = true)} testid="roadmap-add-items">{$LL.roadmapAddItems()}</SolidButton>
      {/if}
      </div>
    </div>

    <RoadmapHealth {xfetch} {notifications} {roadmapPrefix} {canManage} version={liveVersion} />
    <RoadmapHistory {xfetch} {notifications} {roadmapPrefix} version={liveVersion} />

    {#if items.length === 0}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="roadmap-items-none">
        {$LL.roadmapItemsNone()}
      </p>
    {:else}
      <div class="print:hidden">
        <RoadmapViews {xfetch} {notifications} {roadmapPrefix} bind:view />
      </div>

      <div class="mb-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-5 print:hidden" role="group" aria-label={$LL.roadmapView()}>
        <TextInput
          bind:value={view.search}
          type="search"
          aria-label={$LL.roadmapFilterSearch()}
          placeholder={$LL.roadmapFilterSearch()}
          maxlength={100}
        />
        <SelectInput bind:value={view.status} aria-label={$LL.workItemStatus()}>
          <option value="">{$LL.roadmapStatusAll()}</option>
          <option value="open">{$LL.roadmapStatusOpen()}</option>
          <option value="todo">{$LL.workItemStatusToDo()}</option>
          <option value="in_progress">{$LL.workItemStatusInProgress()}</option>
          <option value="done">{$LL.workItemStatusDone()}</option>
        </SelectInput>
        <SelectInput bind:value={view.kind} aria-label={$LL.roadmapKindFilter()}>
          <option value="">{$LL.roadmapKindAll()}</option>
          <option value="item">{$LL.roadmapKindItems()}</option>
          <option value="release">{$LL.releases()}</option>
        </SelectInput>
        {#if projects.length > 1}
          <SelectInput bind:value={view.projectId} aria-label={$LL.project()}>
            <option value="">{$LL.roadmapProjectAll()}</option>
            {#each projects as project (project.id)}
              <option value={project.id}>{project.name}</option>
            {/each}
          </SelectInput>
        {/if}
        {#if people.priorities.length > 0}
          <SelectInput bind:value={view.priority} aria-label={$LL.roadmapPriorityFilter()}>
            <option value="">{$LL.roadmapPriorityAll()}</option>
            {#each people.priorities as name (name)}
              <option value={name}>{name}</option>
            {/each}
          </SelectInput>
        {/if}
        {#if people.assignees.length > 0}
          <SelectInput bind:value={view.assignee} aria-label={$LL.roadmapAssigneeFilter()}>
            <option value="">{$LL.roadmapAssigneeAll()}</option>
            {#each people.assignees as name (name)}
              <option value={name}>{name}</option>
            {/each}
          </SelectInput>
        {/if}
        {#if people.labels.length > 0}
          <SelectInput bind:value={view.label} aria-label={$LL.roadmapLabelFilter()}>
            <option value="">{$LL.roadmapLabelAll()}</option>
            {#each people.labels as name (name)}
              <option value={name}>{name}</option>
            {/each}
          </SelectInput>
        {/if}
        {#if view.display === 'timeline'}
          <SelectInput bind:value={view.group} aria-label={$LL.roadmapGroupBy()}>
            {#each roadmapGroupings as grouping (grouping)}
              <option value={grouping}>
                {groupLabels[grouping]}
              </option>
            {/each}
          </SelectInput>
        {/if}
      </div>

      {#if shown.length === 0}
        <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="roadmap-items-nomatch">
          {$LL.roadmapNoMatch()}
          {#if isRoadmapViewFiltered(view)}
            <button
              type="button"
              class="ms-2 text-blue-600 hover:underline dark:text-sky-400"
              onclick={() => (view = { ...view, search: '', status: '', kind: '', projectId: '', priority: '', assignee: '', label: '' })}
            >
              {$LL.roadmapFiltersClear()}
            </button>
          {/if}
        </p>
      {/if}

      {#if progress.total > 0}
        <div class="mb-4" data-testid="roadmap-progress">
          <p class="mb-1 text-sm text-gray-600 dark:text-gray-400">
            {$LL.roadmapProgressSummary({ done: progress.done, total: progress.total })}
          </p>
          <div
            class="h-2 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
            role="progressbar"
            aria-valuemin={0}
            aria-valuemax={progress.total}
            aria-valuenow={progress.done}
            aria-label={$LL.roadmapProgressSummary({ done: progress.done, total: progress.total })}
          >
            <div class="h-full bg-green-500" style="width: {(progress.done / progress.total) * 100}%"></div>
          </div>
        </div>
      {/if}

      <section class="mb-8">
        {#if view.display === 'table'}
          <RoadmapTable items={shown} />
        {:else if view.display === 'board'}
          <RoadmapBoard items={shown} {today} />
        {:else if view.display === 'calendar'}
          <Calendar {rows} {today} locale={$locale} testid="roadmap-calendar" />
        {:else}
          <Timeline {rows} {zoom} {today} locale={$locale} testid="roadmap-timeline" onChange={changeDates} />
          <p class="mt-2 text-sm text-gray-600 dark:text-gray-400 print:hidden">{$LL.roadmapEditHint()}</p>
        {/if}
        {#if items.some(item => item.blockedBy?.length)}
          <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.roadmapDependencyLegend()}</p>
        {/if}
      </section>

      <ul class="space-y-2" data-testid="roadmap-items">
        {#each shown as item (item.id)}
          <li
            class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-white px-4 py-3 shadow dark:bg-gray-800 focus:outline focus:outline-2 focus:outline-indigo-500 dark:focus:outline-yellow-400"
            tabindex="-1"
            data-roadmap-stop
            data-item-id={item.id}
            data-testid="roadmap-item"
          >
            <span class="min-w-0 break-words">
              {#if item.kind === 'release'}
                <span
                  class="me-1 rounded bg-violet-100 px-1.5 text-xs font-semibold text-violet-800 dark:bg-violet-900 dark:text-violet-200"
                >
                  {$LL.roadmapKindRelease()}
                </span>
              {:else}
                <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
              {/if}
              {#if roadmapItemHref(item)}
                <a
                  class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href={roadmapItemHref(item)}
                >
                  {item.title}
                </a>
              {:else}
                {item.title}
              {/if}
            </span>
            <span class="flex items-center gap-3 text-sm text-gray-600 dark:text-gray-400">
              {#if item.restricted}
                <span class="flex items-center gap-1" data-testid="roadmap-item-restricted">
                  <Lock class="h-4 w-4" />
                  {$LL.roadmapRestricted()}
                </span>
              {:else}
                {item.projectName}
              {/if}
              {#if roadmapItemProgress(item)}
                {@const counted = roadmapItemProgress(item)!}
                <span data-testid="roadmap-item-progress">
                  {$LL.roadmapItemProgress({ done: counted.done, total: counted.total })}
                </span>
              {/if}
              {#if dates(item)}
                <span>{dates(item)}</span>
              {/if}
              {#if conflicts.get(item.id)}
                <span class="flex items-center gap-1 text-red-700 dark:text-red-400" data-testid="roadmap-item-conflict">
                  <TriangleAlert class="h-4 w-4" />
                  {$LL.roadmapBlockedLate({ key: conflicts.get(item.id)!.map(blocker => blocker.itemKey || blocker.title).join(', ') })}
                </span>
              {/if}
              {#if canManage}
                <span class="flex print:hidden">
                  <button
                    type="button"
                    class="hover:text-gray-900 disabled:opacity-30 dark:hover:text-white"
                    aria-label={$LL.roadmapItemMoveUp({ name: item.title })}
                    disabled={shown[0]?.id === item.id}
                    onclick={() => move(item, -1)}
                    data-testid="roadmap-item-up"
                  >
                    <ArrowUp class="h-4 w-4" />
                  </button>
                  <button
                    type="button"
                    class="hover:text-gray-900 disabled:opacity-30 dark:hover:text-white"
                    aria-label={$LL.roadmapItemMoveDown({ name: item.title })}
                    disabled={shown[shown.length - 1]?.id === item.id}
                    onclick={() => move(item, 1)}
                    data-testid="roadmap-item-down"
                  >
                    <ArrowDown class="h-4 w-4" />
                  </button>
                </span>
                <button
                  type="button"
                  class="hover:text-red-600 print:hidden"
                  aria-label={$LL.roadmapItemRemove({ name: item.title })}
                  onclick={() => remove(item)}
                  data-testid="roadmap-item-remove"
                >
                  <X class="h-4 w-4" />
                </button>
              {/if}
            </span>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}

  {#if showShare}
    <RoadmapShare {xfetch} {notifications} {roadmapPrefix} toggleClose={() => (showShare = false)} />
  {/if}

  {#if showCreate}
    <CreateRoadmapItem
      {roadmapPrefix}
      {apiPrefix}
      {xfetch}
      {notifications}
      toggleClose={() => (showCreate = false)}
      handleCreated={() => {
        showCreate = false;
        load();
      }}
    />
  {/if}

  {#if showAdd}
    <AddRoadmapItems
      {roadmapPrefix}
      toggleClose={() => (showAdd = false)}
      handleAdded={() => {
        showAdd = false;
        load();
      }}
      {xfetch}
      {notifications}
    />
  {/if}
</div>
