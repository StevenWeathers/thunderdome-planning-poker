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
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';
  import type { ItemLookups, WorkItem } from '../../types/workitem';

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

  const epicRows = $derived<TimelineRow[]>(
    epics.map(epic => {
      const category = lookups.statuses.find(status => status.id === epic.statusId)?.category || 'todo';

      return {
        id: epic.id,
        start: epic.startDate,
        end: epic.endDate,
        label: `${epic.itemKey} ${epic.title}`,
        href: `${appRoutes.projects}/${projectId}/items/${epic.id}`,
        color: categoryColor[category] ?? categoryColor.todo,
        title: dates(epic.startDate, epic.endDate),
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
    })),
  );

  const zoomNames = $derived<Record<TimelineZoom, string>>({
    weeks: $LL.timelineZoomWeeks(),
    months: $LL.timelineZoomMonths(),
    quarters: $LL.timelineZoomQuarters(),
  });

  // the epics are the items of the types at the top of the hierarchy
  function getEpics(types = lookups.types) {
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
        ({ projectName, meta, lookups, releases } = context);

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
      {#if epicRows.length === 0 && releaseRows.length === 0}
        <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.timelineNone()}</p>
      {:else}
        {#if epicRows.length}
          <section class="mb-8" aria-labelledby="timeline-epics">
            <h2 id="timeline-epics" class="mb-3 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
              {$LL.timelineEpics()}
            </h2>
            <Timeline rows={epicRows} {zoom} {today} locale={$locale} testid="timeline-epics-chart" />
          </section>
        {/if}
        {#if releaseRows.length}
          <section class="mb-8" aria-labelledby="timeline-releases">
            <h2 id="timeline-releases" class="mb-3 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
              {$LL.releases()}
            </h2>
            <Timeline rows={releaseRows} {zoom} {today} locale={$locale} testid="timeline-releases-chart" />
          </section>
        {/if}
      {/if}
    {/if}
  </div>
</ProjectPageLayout>
