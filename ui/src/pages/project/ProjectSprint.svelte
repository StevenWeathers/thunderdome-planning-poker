<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SprintReviewList from '../../components/sprintreview/SprintReviewList.svelte';
  import ItemList from '../../components/workitem/ItemList.svelte';
  import ProgressBar from '../../components/workitem/ProgressBar.svelte';
  import HillChart from '../../components/hill/HillChart.svelte';
  import SkillGaps from '../../components/workitem/SkillGaps.svelte';
  import SprintReport from '../../components/sprint/SprintReport.svelte';
  import SprintCapacity from '../../components/sprint/SprintCapacity.svelte';
  import TestSummary from '../../components/testing/TestSummary.svelte';
  import SprintRetros from '../../components/sprint/SprintRetros.svelte';
  import SprintBurndown from '../../components/report/SprintBurndown.svelte';
  import UnitSwitch from '../../components/report/UnitSwitch.svelte';
  import { formatReleaseDate } from '../../components/release/releases';
  import { cooldownDates, defaultCooldownWeeks } from '../../components/sprint/cooldown';
  import { featureEnabled } from '../../components/project/projectFeatures';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { itemPageSize, loadItems } from '../../components/workitem/loadItems';
  import { emptyLookups, loadProjectItemContext } from '../../components/workitem/projectItems';
  import { categoryCount, itemCategories, itemCategoryName } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { ReportUnit } from '../../types/report';
  import type { Sprint, SprintReportItem } from '../../types/sprint';
  import type { ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    sprintId: string;
  }

  let { xfetch, router, notifications, projectId, sprintId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let lookups = $state<ItemLookups>(emptyLookups());
  let sprint = $state<Sprint | null>(null);
  const cooldown = $derived(
    sprint?.endDate && featureEnabled(meta.disabledFeatures, 'cooldown')
      ? cooldownDates(sprint.endDate, meta.cooldownWeeks ?? defaultCooldownWeeks)
      : null,
  );
  // what was picked up in the cooldown, which counts in none of the sprint's numbers
  let cooldownItems = $state<WorkItem[]>([]);
  const cooldownDone = $derived(
    cooldownItems.filter(item => lookups.statuses.find(status => status.id === item.statusId)?.category === 'done')
      .length,
  );
  // a completed sprint shows what was recorded, an open one the items in it
  let report = $state<SprintReportItem[]>([]);
  let items = $state<WorkItem[]>([]);
  let itemCount = $state(0);
  // the standard items, each a dot on the hill chart
  let hillItems = $state<WorkItem[]>([]);
  const charted = $derived(
    sprint !== null && sprint.state !== 'completed' && featureEnabled(meta.disabledFeatures, 'hillCharts'),
  );
  // how many items have been asked for, so that a reload keeps what was shown
  let wanted = itemPageSize;
  let missing = $state(false);
  let unit = $state<ReportUnit>('points');

  const categoryOf = (item: WorkItem) =>
    lookups.statuses.find(status => status.id === item.statusId)?.category || 'todo';
  const groups = $derived(
    itemCategories
      .map(category => ({ category, items: items.filter(item => categoryOf(item) === category) }))
      .filter(group => group.items.length),
  );

  async function load(context: { sprints: Sprint[] }) {
    const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());
    const found = context.sprints.find(entry => entry.id === sprintId);
    if (!found) {
      missing = true;
      return;
    }
    if (found.state === 'completed') {
      report = (await data(`/sprints/${sprintId}/report`)).data;
    } else {
      ({ items, count: itemCount } = await loadItems(xfetch, projectPrefix, `sprintId=${sprintId}`, wanted));
      if (featureEnabled(meta.disabledFeatures, 'hillCharts')) {
        loadHill();
      }
    }
    sprint = found;
    if (featureEnabled(meta.disabledFeatures, 'cooldown')) {
      loadItems(xfetch, projectPrefix, `cooldownSprintId=${sprintId}`, Infinity)
        .then(list => (cooldownItems = list.items))
        .catch(() => notifications.danger($PL.sprintError()));
    }
  }

  // the chart is apart from the page, which is worth showing without it
  function loadHill() {
    loadItems(xfetch, projectPrefix, `sprintId=${sprintId}&level=1`, Infinity)
      .then(list => (hillItems = list.items))
      .catch(() => notifications.danger($PL.sprintError()));
  }

  function loadMore() {
    wanted += itemPageSize;
    loadItems(xfetch, projectPrefix, `sprintId=${sprintId}`, wanted)
      .then(list => ({ items, count: itemCount } = list))
      .catch(() => notifications.danger($PL.sprintError()));
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => {
    if (sprint) {
      loadProjectItemContext(xfetch, projectPrefix)
        .then(load)
        .catch(() => notifications.danger($PL.sprintError()));
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups } = context);
        return load(context);
      })
      .catch(function () {
        notifications.danger($PL.sprintError());
      });
  });

  const stateName = (state: Sprint['state']) =>
    ({ planned: $LL.sprintPlanned(), active: $LL.sprintActive(), completed: '' })[state];
  const linkClass = 'text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';

  const backlogged = $derived(featureEnabled(meta.disabledFeatures, 'backlog'));
</script>

<svelte:head>
  <title>{sprint?.name ?? $PL.workItemSprint()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage={backlogged ? 'backlog' : 'sprints'} {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName} feature="sprints">
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <nav class="mb-4 text-sm">
      <a class={linkClass} href="{appRoutes.projects}/{projectId}">{projectName}</a>
      <span class="mx-1" aria-hidden="true">/</span>
      <a class={linkClass} href="{appRoutes.projects}/{projectId}/{backlogged ? 'backlog' : 'sprints'}">
        {backlogged ? $LL.backlog() : $PL.projectFeatureSprints()}
      </a>
    </nav>

    {#if missing}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$PL.sprintNotFound()}</p>
    {:else if sprint}
      <h1 class="mb-2 break-words text-3xl font-semibold font-rajdhani dark:text-white" data-testid="sprint-title">
        {sprint.name}
      </h1>
      <div class="mb-3 flex flex-wrap gap-x-3 text-sm text-gray-600 dark:text-gray-400">
        <span class="font-semibold">
          {sprint.completedAt
            ? $LL.sprintCompletedOn({ date: new Date(sprint.completedAt).toLocaleDateString() })
            : stateName(sprint.state)}
        </span>
        {#if sprint.startDate}
          <span>{$LL.workItemStartDate()}: {formatReleaseDate(sprint.startDate)}</span>
        {/if}
        {#if sprint.endDate}
          <span>{$LL.workItemEndDate()}: {formatReleaseDate(sprint.endDate)}</span>
        {/if}
        {#if cooldown}
          <span data-testid="sprint-cooldown">
            {$LL.cooldownPeriod({ start: formatReleaseDate(cooldown.start), end: formatReleaseDate(cooldown.end) })}
          </span>
        {/if}
      </div>
      {#if sprint.goal}
        <p class="mb-4 whitespace-pre-wrap break-words">{sprint.goal}</p>
      {/if}
      <div class="mb-6"><ProgressBar progress={sprint.progress} /></div>

      <SprintCapacity {xfetch} {notifications} {projectPrefix} {sprint} canManage={meta.canManage} />
      {#if AppConfig.FeatureSprintReview && featureEnabled(meta.disabledFeatures, 'sprintReviews')}
        <section class="mb-6" aria-labelledby="sprint-reviews">
          <h2 id="sprint-reviews" class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">
            {$LL.sprintReviews()}
          </h2>
          <SprintReviewList {xfetch} {notifications} path="{projectPrefix}/sprint-reviews?sprintId={sprint.id}" />
        </section>
      {/if}

      {#if featureEnabled(meta.disabledFeatures, 'tests')}
        {#key sprintId}
          <TestSummary {xfetch} {notifications} {projectId} {sprintId} />
        {/key}
      {/if}

      {#if sprint.state !== 'completed'}
        <SkillGaps {xfetch} {notifications} {projectId} path="{projectPrefix}/sprints/{sprintId}" revision={items} />
      {/if}

      {#if cooldown && cooldownItems.length}
        <section
          class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
          aria-labelledby="sprint-cooldown-work"
          data-testid="sprint-cooldown-work"
        >
          <h2 id="sprint-cooldown-work" class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">
            {$LL.cooldownWork()}
          </h2>
          <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">
            {$LL.cooldownWorkDone({ done: cooldownDone, total: cooldownItems.length })}
          </p>
          <ItemList items={cooldownItems} {lookups} {projectId} />
        </section>
      {/if}

      {#if sprint.state !== 'planned'}
        <section
          class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
          aria-labelledby="sprint-burndown"
          data-testid="report-burndown"
        >
          <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
            <h2 id="sprint-burndown" class="font-rajdhani text-xl font-semibold uppercase dark:text-white">
              {$LL.reportBurndown()}
            </h2>
            <UnitSwitch bind:unit />
          </div>
          <SprintBurndown {xfetch} {notifications} {projectPrefix} {sprint} {unit} />
        </section>
      {/if}

      {#if charted}
        <HillChart
          items={hillItems}
          {lookups}
          {projectId}
          {projectPrefix}
          readOnly={!!meta.archivedAt || meta.role === 'VIEWER'}
          onChanged={loadHill}
          {xfetch}
          {notifications}
        />
      {/if}

      {#if AppConfig.FeatureRetro && featureEnabled(meta.disabledFeatures, 'retros')}
        <SprintRetros
          {projectId}
          {sprintId}
          readOnly={!!meta.archivedAt || meta.role === 'VIEWER'}
          {xfetch}
          {notifications}
          {router}
        />
      {/if}

      {#if sprint.state === 'completed'}
        <SprintReport items={report} {projectId} />
      {:else}
        {#if items.length === 0}
          <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$PL.sprintNoItems()}</p>
        {/if}
        {#each groups as group (group.category)}
          <section class="mb-4" aria-labelledby="sprint-{group.category}" data-testid="sprint-items-{group.category}">
            <h2 id="sprint-{group.category}" class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">
              {itemCategoryName(group.category, $LL)}
              <span class="text-gray-500 dark:text-gray-400">{categoryCount(sprint.progress, group.category)}</span>
            </h2>
            <div class="rounded-lg bg-white shadow dark:bg-gray-800">
              <ItemList items={group.items} {lookups} {projectId} />
            </div>
          </section>
        {/each}
        {#if itemCount > items.length}
          <div class="flex flex-wrap items-center gap-3">
            <p class="text-amber-700 dark:text-amber-300" role="status">
              {$LL.backlogTruncated({ count: items.length })}
            </p>
            <HollowButton color="blue" onClick={loadMore} testid="load-more">{$LL.projectLoadMore()}</HollowButton>
          </div>
        {/if}
      {/if}
    {/if}

    <ul class="mt-8 space-y-1 text-center">
      <li><a class={linkClass} href={guidePath('sprint-planning')}>{$LL.sprintPlanningGuideLink()}</a></li>
      <li><a class={linkClass} href={guidePath('sprint-review')}>{$LL.sprintReviewGuideLink()}</a></li>
    </ul>
  </div>
</ProjectPageLayout>
