<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import Timeline, { type TimelineRow } from '../../components/timeline/Timeline.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import { timelineZooms, type TimelineZoom } from '../../components/timeline/timelineLayout';
  import { emptyLookups, loadProjectItemContext } from '../../components/workitem/projectItems';
  import { loadItems } from '../../components/workitem/loadItems';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import { cooldownDates, defaultCooldownWeeks } from '../../components/sprint/cooldown';
  import { featureEnabled } from '../../components/project/projectFeatures';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { ItemLookups, ItemProgress, WorkItem } from '../../types/workitem';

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
  let lookups = $state<ItemLookups>(emptyLookups());
  let releases = $state<Release[]>([]);
  let sprints = $state<Sprint[]>([]);
  // how far along each epic's work is and which epics block which, by item ID
  let epicInfo = $state<{ progress: Record<string, ItemProgress>; blockedBy: Record<string, string[]> }>({
    progress: {},
    blockedBy: {},
  });
  let epics = $state<WorkItem[]>([]);
  let zoom = $state<TimelineZoom>('months');
  let ready = $state(false);

  // a slower, older response must not replace a newer one
  let request = 0;

  // YYYY-MM-DD in the viewer's day
  const today = new Date().toLocaleDateString('en-CA');
  const categoryColor: Record<string, string> = {
    todo: 'bg-gray-400',
    in_progress: 'bg-blue-500',
    done: 'bg-green-500',
  };

  const dates = (start: string, end: string) => [start, end].filter(Boolean).join(' – ');

  // those who can manage the project can move the bars, the server checks it again
  const canEdit = $derived(Boolean(meta.canManage) && !meta.archivedAt);

  const epicRows = $derived<TimelineRow[]>(
    epics.map(epic => {
      const category = lookups.statuses.find(status => status.id === epic.statusId)?.category || 'todo';
      const counted = epicInfo.progress[epic.id];
      const total = counted ? counted.toDo + counted.inProgress + counted.done : 0;

      return {
        id: epic.id,
        start: epic.startDate,
        end: epic.endDate,
        label: `${epic.itemKey} ${epic.title}`,
        href: `${appRoutes.projects}/${projectId}/items/${epic.id}`,
        color: categoryColor[category] ?? categoryColor.todo,
        title: dates(epic.startDate, epic.endDate),
        editable: canEdit,
        progress: total > 0 ? counted.done / total : undefined,
        blockedBy: epicInfo.blockedBy[epic.id],
        done: category === 'done',
      };
    }),
  );
  const releaseRows = $derived<TimelineRow[]>(
    releases.map(release => ({
      id: release.id,
      start: release.startDate,
      end: release.targetDate,
      label: release.name,
      href: `${appRoutes.projects}/${projectId}/releases/${release.id}`,
      color: release.releasedAt ? 'bg-green-500' : 'bg-violet-500',
      title: dates(release.startDate, release.targetDate),
      editable: canEdit && !release.releasedAt,
    })),
  );
  const sprintColor: Record<string, string> = {
    planned: 'bg-gray-400',
    active: 'bg-blue-500',
    completed: 'bg-green-500',
  };
  const sprintRows = $derived<TimelineRow[]>(
    sprints.flatMap(sprint => {
      const href = `${appRoutes.projects}/${projectId}/sprints/${sprint.id}`;
      const row: TimelineRow = {
        id: sprint.id,
        start: sprint.startDate,
        end: sprint.endDate,
        label: sprint.name,
        href,
        color: sprintColor[sprint.state] ?? sprintColor.planned,
        title: dates(sprint.startDate, sprint.endDate),
        editable: canEdit && sprint.state !== 'completed',
      };
      if (!sprint.endDate || !featureEnabled(meta.disabledFeatures, 'cooldown')) {
        return [row];
      }
      // follows from where the sprint ends, so it isn't moved by itself
      const { start, end } = cooldownDates(sprint.endDate, meta.cooldownWeeks ?? defaultCooldownWeeks);
      const cooldown: TimelineRow = {
        id: `cooldown-${sprint.id}`,
        start,
        end,
        label: $LL.cooldownAfter({ name: sprint.name }),
        href,
        color: 'bg-amber-400',
        title: dates(start, end),
      };

      return [row, cooldown];
    }),
  );

  // a bar that was dragged keeps its new dates at once, and goes back when the server says no
  function saveDates<T extends { id: string }>(
    list: T[],
    setList: (next: T[]) => void,
    id: string,
    changed: Partial<T>,
    save: (found: T) => Promise<unknown>,
  ) {
    const found = list.find(entry => entry.id === id);
    if (!found) {
      return;
    }
    setList(list.map(entry => (entry.id === id ? { ...entry, ...changed } : entry)));

    save(found).catch(() => {
      setList(list);
      notifications.danger($LL.roadmapDatesError());
    });
  }

  const changeEpicDates = (id: string, start: string, end: string) =>
    saveDates(
      epics,
      next => (epics = next),
      id,
      { startDate: start, endDate: end },
      () => xfetch(`${projectPrefix}/items/${id}`, { method: 'PATCH', body: { startDate: start, endDate: end } }),
    );
  const changeReleaseDates = (id: string, start: string, end: string) =>
    saveDates(
      releases,
      next => (releases = next),
      id,
      { startDate: start, targetDate: end },
      release =>
        xfetch(`${projectPrefix}/releases/${id}`, {
          method: 'PUT',
          body: { name: release.name, description: release.description, startDate: start, targetDate: end },
        }),
    );
  const changeSprintDates = (id: string, start: string, end: string) =>
    saveDates(
      sprints,
      next => (sprints = next),
      id,
      { startDate: start, endDate: end },
      sprint =>
        xfetch(`${projectPrefix}/sprints/${id}`, {
          method: 'PUT',
          body: { name: sprint.name, goal: sprint.goal, startDate: start, endDate: end },
        }),
    );

  // the progress and dependencies are extras, the epics are drawn without them when they can't be had
  function getEpicInfo() {
    return xfetch(`${projectPrefix}/epic-timeline`)
      .then(res => res.json())
      .then(result => {
        epicInfo = { progress: result.data?.progress ?? {}, blockedBy: result.data?.blockedBy ?? {} };
      })
      .catch(() => {
        epicInfo = { progress: {}, blockedBy: {} };
      });
  }

  const zoomNames = $derived<Record<TimelineZoom, string>>({
    weeks: $LL.timelineZoomWeeks(),
    months: $LL.timelineZoomMonths(),
    quarters: $LL.timelineZoomQuarters(),
  });

  // the epics are the items of the types at the top of the hierarchy
  function getEpics(types = lookups.types) {
    void getEpicInfo();
    const current = ++request;
    const epicTypes = types.filter(type => type.hierarchyLevel === 0);

    return Promise.all(epicTypes.map(type => loadItems(xfetch, projectPrefix, `typeId=${type.id}`)))
      .then(lists => {
        if (current === request) {
          epics = lists.flatMap(list => list.items);
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  // dates changed in the dialog over this page
  onItemsChanged(() => {
    if (ready) {
      getEpics();
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups, releases, sprints } = context);

        return getEpics(context.lookups.types);
      })
      .then(() => {
        ready = true;
      })
      .catch(function () {
        notifications.danger($LL.workItemsError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.timeline()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="timeline" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{$LL.timeline()}</span>
      </h1>
      {#if ready}
        <div class="min-w-48">
          <SelectInput bind:value={zoom} aria-label={$LL.timelineZoom()}>
            {#each Object.keys(timelineZooms) as option (option)}
              <option value={option}>{zoomNames[option as TimelineZoom]}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
    </div>

    {#if ready}
      {#if epicRows.length === 0 && releaseRows.length === 0 && sprintRows.length === 0}
        <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$PL.timelineNone()}</p>
      {:else}
        {#if epicRows.length}
          <section class="mb-8" aria-labelledby="timeline-epics">
            <h2 id="timeline-epics" class="mb-3 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
              {$LL.timelineEpics()}
            </h2>
            <Timeline
              rows={epicRows}
              {zoom}
              {today}
              locale={$locale}
              testid="timeline-epics-chart"
              onChange={changeEpicDates}
            />
            {#if epicRows.some(row => row.blockedBy?.length)}
              <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.roadmapDependencyLegend()}</p>
            {/if}
          </section>
        {/if}
        {#if releaseRows.length}
          <section class="mb-8" aria-labelledby="timeline-releases">
            <h2 id="timeline-releases" class="mb-3 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
              {$LL.releases()}
            </h2>
            <Timeline
              rows={releaseRows}
              {zoom}
              {today}
              locale={$locale}
              testid="timeline-releases-chart"
              onChange={changeReleaseDates}
            />
          </section>
        {/if}
        {#if sprintRows.length}
          <section class="mb-8" aria-labelledby="timeline-sprints">
            <h2 id="timeline-sprints" class="mb-3 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
              {$PL.projectFeatureSprints()}
            </h2>
            <Timeline
              rows={sprintRows}
              {zoom}
              {today}
              locale={$locale}
              testid="timeline-sprints-chart"
              onChange={changeSprintDates}
            />
          </section>
        {/if}
      {/if}
      {#if canEdit && [...epicRows, ...releaseRows, ...sprintRows].some(row => row.start || row.end)}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.roadmapEditHint()}</p>
      {/if}
    {/if}
  </div>
</ProjectPageLayout>
