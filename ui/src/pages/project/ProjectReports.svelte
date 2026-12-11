<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import SprintBurndown from '../../components/report/SprintBurndown.svelte';
  import VelocityChart from '../../components/report/VelocityChart.svelte';
  import CycleTime from '../../components/report/CycleTime.svelte';
  import Throughput from '../../components/report/Throughput.svelte';
  import UnitSwitch from '../../components/report/UnitSwitch.svelte';
  import { emptyLookups, loadProjectItemContext } from '../../components/workitem/projectItems';
  import { itemLookupName } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { CycleTimeItem, ReportUnit, SprintVelocity } from '../../types/report';
  import type { Sprint } from '../../types/sprint';
  import type { ItemLookups } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const periods = [30, 90, 180];
  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let lookups = $state<ItemLookups>(emptyLookups());
  let sprints = $state<Sprint[]>([]);
  let velocity = $state<SprintVelocity[]>([]);
  // what was delivered, for throughput and cycle time
  let finished = $state<CycleTimeItem[]>([]);
  // the period of those, which lags behind the one chosen while loading
  let shownDays = $state(90);
  let sprintId = $state('');
  let unit = $state<ReportUnit>('points');
  let days = $state(90);
  let typeId = $state('');
  let ready = $state(false);

  // only a started sprint has anything to follow, the running one first
  const started = $derived(sprints.filter(sprint => sprint.state !== 'planned'));
  const sprint = $derived(started.find(entry => entry.id === sprintId));

  // a slower, older response must not replace a newer one
  let request = 0;

  function getCycleTime() {
    const current = ++request;
    const period = days;
    const query = new URLSearchParams({ days: String(period) });
    if (typeId) {
      query.set('typeId', typeId);
    }

    xfetch(`${projectPrefix}/cycle-time?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          finished = result.data;
          shownDays = period;
        }
      })
      .catch(() => {
        notifications.danger($LL.reportError());
      });
  }

  function handlePeriod(event: Event) {
    days = Number((event.target as HTMLSelectElement).value);
    getCycleTime();
  }

  function handleType(event: Event) {
    typeId = (event.target as HTMLSelectElement).value;
    getCycleTime();
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(async context => {
        ({ projectName, meta, lookups, sprints } = context);
        // the list has the running sprint first, then the planned, then the completed newest first
        sprintId = sprints.find(entry => entry.state !== 'planned')?.id ?? '';
        if (sprintId) {
          velocity = (await xfetch(`${projectPrefix}/velocity`).then(res => res.json())).data;
        } else {
          // a team without sprints is less likely to estimate, and would see nothing in points
          unit = 'items';
        }
        ready = true;
        getCycleTime();
      })
      .catch(function () {
        notifications.danger($LL.reportError());
      });
  });

  const sectionClass = 'mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const headingClass = 'text-2xl font-semibold font-rajdhani uppercase dark:text-white';
</script>

<svelte:head>
  <title>{$LL.reports()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="reports" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{$LL.reports()}</span>
      </h1>
      {#if ready}
        <UnitSwitch bind:unit />
      {/if}
    </div>

    {#if ready}
      <!-- a project that has never started a sprint has nothing to show for either -->
      {#if started.length}
        <section class={sectionClass} aria-labelledby="report-burndown" data-testid="report-burndown">
          <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
            <h2 id="report-burndown" class={headingClass}>{$LL.reportBurndown()}</h2>
            <div class="min-w-48">
              <SelectInput bind:value={sprintId} aria-label={$LL.workItemSprint()}>
                {#each started as entry (entry.id)}
                  <option value={entry.id}>{entry.name}</option>
                {/each}
              </SelectInput>
            </div>
          </div>
          {#if sprint}
            <SprintBurndown {xfetch} {notifications} {projectPrefix} {sprint} {unit} />
          {/if}
        </section>

        <section class={sectionClass} aria-labelledby="report-velocity" data-testid="report-velocity">
          <h2 id="report-velocity" class="mb-3 {headingClass}">{$LL.reportVelocity()}</h2>
          {#if velocity.length}
            <VelocityChart sprints={velocity} {unit} {projectId} />
          {:else}
            <p class="py-4 text-gray-600 dark:text-gray-400">{$LL.reportNoVelocity()}</p>
          {/if}
        </section>
      {/if}

      <!-- these filter both of the reports below -->
      <div class="mb-3 flex flex-wrap justify-end gap-3">
        <div>
          <SelectInput value={String(days)} aria-label={$LL.reportPeriod()} onchange={handlePeriod}>
            {#each periods as period (period)}
              <option value={String(period)}>{$LL.reportLastDays({ count: period })}</option>
            {/each}
          </SelectInput>
        </div>
        <div>
          <SelectInput value={typeId} aria-label={$LL.workItemFilterType()} onchange={handleType}>
            <option value="">{$LL.workItemFilterType()}</option>
            {#each lookups.types as type (type.id)}
              <option value={type.id}>{itemLookupName(type, 'types', $LL)}</option>
            {/each}
          </SelectInput>
        </div>
      </div>

      <section class={sectionClass} aria-labelledby="report-throughput" data-testid="report-throughput">
        <h2 id="report-throughput" class="mb-3 {headingClass}">{$LL.reportThroughput()}</h2>
        <Throughput items={finished} days={shownDays} {unit} />
      </section>

      <section class={sectionClass} aria-labelledby="report-cycle" data-testid="report-cycle">
        <h2 id="report-cycle" class="mb-3 {headingClass}">{$LL.reportCycleTime()}</h2>
        <CycleTime items={finished} days={shownDays} {projectId} />
      </section>
    {/if}
  </div>
</ProjectPageLayout>
