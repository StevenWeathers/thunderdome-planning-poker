<script lang="ts">
  import { onMount } from 'svelte';
  import { Check, Download } from '@lucide/svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import ResultBadge from '../../components/testing/ResultBadge.svelte';
  import ItemBadge from '../../components/workitem/ItemBadge.svelte';
  import WikiApprovalBadge from '../../components/wiki/WikiApprovalBadge.svelte';
  import { loadProjectItemContext } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Traceability, TraceabilityView } from '../../types/traceability';
  import type { LinkedItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const views: TraceabilityView[] = ['all', 'noWork', 'workNotDone', 'noRequirement'];

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let report = $state<Traceability | null>(null);
  // the releases the report was first read with, as limiting it to one leaves out the others
  let releases = $state<Traceability['releases']>([]);
  let releaseId = $state('');
  let view = $state<TraceabilityView>('all');
  let exporting = $state(false);
  // a slower, older response must not replace a newer one
  let request = 0;

  const viewName = (name: TraceabilityView) =>
    ({
      all: $LL.traceabilityViewAll,
      noWork: $LL.traceabilityViewNoWork,
      workNotDone: $LL.traceabilityViewNotDone,
      noRequirement: $LL.traceabilityViewNoRequirement,
    })[name]();

  const counts = $derived({
    all: report?.requirements.length ?? 0,
    noWork: report?.requirements.filter(r => r.gap === 'noWork').length ?? 0,
    workNotDone: report?.requirements.filter(r => r.gap === 'workNotDone').length ?? 0,
    noRequirement: report?.withoutRequirement.length ?? 0,
  });

  const shown = $derived(
    view === 'noWork' || view === 'workNotDone'
      ? (report?.requirements.filter(r => r.gap === view) ?? [])
      : (report?.requirements ?? []),
  );

  // shown once any requirement has test cases
  const tested = $derived(!!report?.requirements.some(r => r.tests?.length));

  const query = $derived(releaseId ? `?releaseId=${encodeURIComponent(releaseId)}` : '');

  function getReport() {
    const current = ++request;

    xfetch(`${projectPrefix}/traceability${query}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        report = result.data;
        if (!releases.length) {
          releases = result.data.releases;
        }
      })
      .catch(() => {
        notifications.danger($LL.traceabilityLoadError());
      });
  }

  function handleRelease(event: Event) {
    releaseId = (event.target as HTMLSelectElement).value;
    getReport();
  }

  async function exportReport() {
    exporting = true;
    try {
      const response = await xfetch(`${projectPrefix}/traceability/export${query}`);
      const name = response.headers.get('Content-Disposition')?.match(/filename="([^"]+)"/)?.[1];
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement('a');
      link.href = url;
      link.download = name ?? 'traceability.csv';
      link.click();
      URL.revokeObjectURL(url);
    } catch {
      notifications.danger($LL.traceabilityExportError());
    } finally {
      exporting = false;
    }
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta } = context);
        getReport();
      })
      .catch(() => {
        notifications.danger($LL.traceabilityLoadError());
      });
  });

  const itemHref = (item: LinkedItem) => `${appRoutes.projects}/${item.projectId}/items/${item.id}`;
  const linkClass = 'text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';
  const sectionClass = 'mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const headingClass = 'text-2xl font-semibold font-rajdhani uppercase dark:text-white';
  const cellClass = 'px-3 py-2 text-start align-top';
</script>

<svelte:head>
  <title>{$LL.traceability()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="traceability"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{$LL.traceability()}</span>
      </h1>
      {#if report}
        <div class="flex flex-wrap items-center gap-3">
          {#if releases.length > 1 || releases[0]?.releaseId}
            <div class="min-w-48">
              <SelectInput value={releaseId} aria-label={$LL.traceabilityRelease()} onchange={handleRelease}>
                <option value="">{$LL.traceabilityAllReleases()}</option>
                {#each releases as release (release.releaseId)}
                  <option value={release.releaseId || 'none'}>
                    {release.releaseId ? release.releaseName : $LL.traceabilityNoRelease()}
                  </option>
                {/each}
              </SelectInput>
            </div>
          {/if}
          <HollowButton color="blue" onClick={exportReport} disabled={exporting} testid="traceability-export">
            <Download class="me-2 inline-block h-4 w-4" aria-hidden="true" />
            {$LL.traceabilityExport()}
          </HollowButton>
        </div>
      {/if}
    </div>
    <p class="mb-6 text-gray-600 dark:text-gray-400">{$LL.traceabilityDescription()}</p>

    {#if report}
      {#if !report.coverage.requirements && !releaseId && !report.withoutRequirement.length}
        <p class="py-4 text-gray-600 dark:text-gray-400" data-testid="traceability-empty">
          {$LL.traceabilityEmpty()}
        </p>
      {:else}
        <section class={sectionClass} aria-labelledby="trace-coverage" data-testid="traceability-coverage">
          <h2 id="trace-coverage" class="mb-3 {headingClass}">{$LL.traceabilityCoverage()}</h2>
          <dl class="grid grid-cols-2 gap-4 md:grid-cols-4">
            {#each [{ name: $LL.traceabilityRequirements(), value: String(report.coverage.requirements), id: 'requirements' }, { name: $LL.traceabilityWithWork(), value: String(report.coverage.withWork), id: 'with-work' }, { name: $LL.traceabilityWorkDone(), value: `${report.coverage.workDone} (${report.coverage.percent}%)`, id: 'work-done' }, { name: $LL.traceabilityVerified(), value: String(report.coverage.verified), id: 'verified' }] as stat (stat.id)}
              <div>
                <dt class="text-sm uppercase text-gray-500 dark:text-gray-400">{stat.name}</dt>
                <dd class="text-3xl font-semibold font-rajdhani dark:text-white" data-testid="traceability-{stat.id}">
                  {stat.value}
                </dd>
              </div>
            {/each}
          </dl>

          {#if report.releases.length > 1 || report.releases[0]?.releaseId}
            <h3 class="mt-6 mb-2 text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">
              {$LL.traceabilityByRelease()}
            </h3>
            <ul class="grid gap-2" data-testid="traceability-releases">
              {#each report.releases as release (release.releaseId)}
                <li class="grid grid-cols-[minmax(8rem,14rem)_1fr_auto] items-center gap-3">
                  <span class="truncate">{release.releaseId ? release.releaseName : $LL.traceabilityNoRelease()}</span>
                  <div
                    class="h-2 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
                    role="progressbar"
                    aria-label={release.releaseId ? release.releaseName : $LL.traceabilityNoRelease()}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={release.percent}
                  >
                    <div class="h-full bg-green-500" style="width: {release.percent}%"></div>
                  </div>
                  <span class="text-sm text-gray-600 dark:text-gray-400">
                    {release.workDone}/{release.requirements} ({release.percent}%)
                  </span>
                </li>
              {/each}
            </ul>
          {/if}
        </section>

        <section class={sectionClass} aria-labelledby="trace-items" data-testid="traceability-items">
          <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
            <h2 id="trace-items" class={headingClass}>{$LL.traceabilityRequirements()}</h2>
            <div class="flex flex-wrap gap-2" role="group" aria-label={$LL.traceabilityViews()}>
              {#each views as name (name)}
                <button
                  type="button"
                  class="rounded-lg border px-3 py-1 text-sm focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 {view ===
                  name
                    ? 'border-blue-600 bg-blue-600 text-white'
                    : 'border-gray-300 bg-white hover:bg-gray-100 dark:border-gray-600 dark:bg-gray-700 dark:hover:bg-gray-600'}"
                  aria-pressed={view === name}
                  data-testid="traceability-view-{name}"
                  onclick={() => (view = name)}
                >
                  {viewName(name)}
                  <span class="ms-1 opacity-75">{counts[name]}</span>
                </button>
              {/each}
            </div>
          </div>

          {#if view === 'noRequirement'}
            {#if report.withoutRequirement.length}
              <ul class="divide-y divide-gray-200 dark:divide-gray-700" data-testid="traceability-without-requirement">
                {#each report.withoutRequirement as item (item.id)}
                  <li class="flex items-center gap-3 py-2">
                    <a class="min-w-0 flex-1 break-words font-medium {linkClass}" href={itemHref(item)}>
                      <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
                      {item.title}
                    </a>
                    <span class="text-sm text-gray-600 dark:text-gray-400">
                      <ItemBadge entry={item.status as any} kind="statuses" />
                    </span>
                  </li>
                {/each}
              </ul>
              {#if report.withoutRequirementTruncated}
                <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
                  {$LL.traceabilityTruncated({ count: report.withoutRequirement.length })}
                </p>
              {/if}
            {:else}
              <p class="py-4 text-gray-600 dark:text-gray-400">{$LL.traceabilityNothingHere()}</p>
            {/if}
          {:else if shown.length}
            <div class="overflow-x-auto">
              <table class="w-full text-sm" data-testid="traceability-table">
                <thead class="text-xs uppercase text-gray-500 dark:text-gray-400">
                  <tr>
                    <th class={cellClass} scope="col">{$LL.traceabilityRequirements()}</th>
                    <th class={cellClass} scope="col">{$LL.workItemStatus()}</th>
                    <th class={cellClass} scope="col">{$LL.traceabilityProgress()}</th>
                    <th class={cellClass} scope="col">{$LL.traceabilityWork()}</th>
                    {#if tested}
                      <th class={cellClass} scope="col">{$LL.tests()}</th>
                    {/if}
                    <th class={cellClass} scope="col">{$LL.traceabilityVerified()}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
                  {#each shown as requirement (requirement.id)}
                    <tr data-testid="traceability-row">
                      <td class="{cellClass} break-words">
                        <a class="font-medium {linkClass}" href={itemHref(requirement)}>
                          <span class="me-1 font-mono" dir="ltr">{requirement.itemKey}</span>
                          {requirement.title}
                        </a>
                        {#if requirement.releaseName}
                          <div class="text-xs text-gray-500 dark:text-gray-400">{requirement.releaseName}</div>
                        {/if}
                        {#if requirement.children}
                          <div class="text-xs text-gray-500 dark:text-gray-400">
                            {$LL.traceabilityDerived({ count: requirement.children })}
                          </div>
                        {/if}
                      </td>
                      <td class={cellClass}>
                        <ItemBadge entry={requirement.status as any} kind="statuses" />
                        {#if requirement.approvalStatus}
                          <WikiApprovalBadge status={requirement.approvalStatus} compact />
                        {/if}
                      </td>
                      <td class="{cellClass} min-w-32">
                        {#if requirement.workTotal}
                          <div
                            class="h-2 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
                            role="progressbar"
                            aria-label="{requirement.itemKey} {$LL.traceabilityProgress()}"
                            aria-valuemin={0}
                            aria-valuemax={requirement.workTotal}
                            aria-valuenow={requirement.workDone}
                          >
                            <div class="h-full bg-green-500" style="width: {requirement.progress}%"></div>
                          </div>
                          <div class="mt-1 text-xs text-gray-600 dark:text-gray-400">
                            {requirement.workDone}/{requirement.workTotal}
                          </div>
                        {:else}
                          <span class="text-amber-700 dark:text-amber-300">{$LL.traceabilityNoWorkYet()}</span>
                        {/if}
                      </td>
                      <td class={cellClass}>
                        <ul class="flex flex-wrap gap-x-3 gap-y-1">
                          {#each requirement.work as work (work.kind + work.itemKey)}
                            <li>
                              {#if work.restricted}
                                <span class="font-mono" dir="ltr">{work.itemKey}</span>
                              {:else}
                                <a
                                  class="font-mono {linkClass}"
                                  dir="ltr"
                                  href={itemHref(work)}
                                  title="{work.title} ({work.status.name})"
                                >
                                  {work.itemKey}
                                </a>
                              {/if}
                            </li>
                          {/each}
                        </ul>
                      </td>
                      {#if tested}
                        <td class={cellClass} data-testid="traceability-tests">
                          {#if requirement.verdict}
                            <ResultBadge status={requirement.verdict === 'notRun' ? '' : requirement.verdict} />
                          {/if}
                          <ul class="mt-1">
                            {#each requirement.tests ?? [] as test (test.id)}
                              <li class="break-words">
                                <a class={linkClass} href="{appRoutes.projects}/{projectId}/tests/{test.id}">{test.title}</a>
                                {#if test.changedSinceRun}
                                  <span class="text-xs text-amber-700 dark:text-amber-300">
                                    {$LL.testCaseChangedSinceRun()}
                                  </span>
                                {/if}
                              </li>
                            {/each}
                          </ul>
                        </td>
                      {/if}
                      <td class={cellClass}>
                        {#if requirement.verified}
                          <Check class="h-4 w-4 text-green-600 dark:text-green-400" aria-hidden="true" />
                          <span class="sr-only">{$LL.traceabilityVerified()}</span>
                        {/if}
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {:else}
            <p class="py-4 text-gray-600 dark:text-gray-400">{$LL.traceabilityNothingHere()}</p>
          {/if}
        </section>
      {/if}
    {/if}
  </div>
</ProjectPageLayout>
