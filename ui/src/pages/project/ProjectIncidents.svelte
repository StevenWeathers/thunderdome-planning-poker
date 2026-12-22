<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { Check } from '@lucide/svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import ItemBadge from '../../components/workitem/ItemBadge.svelte';
  import {
    formatIncidentDuration,
    incidentSeverityClasses,
    incidentSeverityName,
  } from '../../components/workitem/incident';
  import { loadProjectItemContext } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { IncidentReport } from '../../types/incident';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const periods = [30, 90, 180, 365];

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let report = $state<IncidentReport | null>(null);
  let days = $state(90);
  // a slower, older response must not replace a newer one
  let request = 0;

  const mostBySeverity = $derived(Math.max(1, ...(report?.bySeverity.map(row => row.count) ?? [])));
  const mostByMonth = $derived(Math.max(1, ...(report?.byMonth.map(row => row.count) ?? [])));

  function getReport() {
    const current = ++request;

    xfetch(`${projectPrefix}/incidents/report?days=${days}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          report = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.incidentsLoadError());
      });
  }

  function handlePeriod(event: Event) {
    days = Number((event.target as HTMLSelectElement).value);
    getReport();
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
        notifications.danger($LL.incidentsLoadError());
      });
  });

  const monthName = (month: string) =>
    new Intl.DateTimeFormat($locale, { month: 'short', year: 'numeric', timeZone: 'UTC' }).format(
      new Date(`${month}-01T00:00:00Z`),
    );
  const dateText = (iso: string) =>
    new Intl.DateTimeFormat($locale, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso));
  const rowText = (count: number, mean: number | null) =>
    mean === null ? String(count) : `${count} · ${$LL.incidentsMeanShort({ time: duration(mean) })}`;
  const duration = (seconds: number | null) => (seconds === null ? '—' : formatIncidentDuration(seconds, $LL));

  const linkClass = 'text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';
  const sectionClass = 'mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const headingClass = 'text-2xl font-semibold font-rajdhani uppercase dark:text-white';
  const cellClass = 'px-3 py-2 text-start align-top';
</script>

<svelte:head>
  <title>{$LL.incidents()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="incidents"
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
        <span class="text-gray-500 dark:text-gray-400">{$LL.incidents()}</span>
      </h1>
      <div class="min-w-48">
        <SelectInput value={days} aria-label={$LL.incidentsPeriod()} data-testid="incidents-period" onchange={handlePeriod}>
          {#each periods as period (period)}
            <option value={period}>{$LL.incidentsLastDays({ days: period })}</option>
          {/each}
        </SelectInput>
      </div>
    </div>
    <p class="mb-6 text-gray-600 dark:text-gray-400">{$LL.incidentsDescription()}</p>

    {#if report}
      {#if !report.total}
        <p class="py-4 text-gray-600 dark:text-gray-400" data-testid="incidents-empty">{$LL.incidentsEmpty()}</p>
      {:else}
        <section class={sectionClass} aria-labelledby="incidents-summary" data-testid="incidents-summary">
          <h2 id="incidents-summary" class="mb-3 {headingClass}">{$LL.incidentsSummary()}</h2>
          <dl class="grid grid-cols-2 gap-4 md:grid-cols-4">
            {#each [{ id: 'total', name: $LL.incidents(), value: String(report.total) }, { id: 'open', name: $LL.incidentOpen(), value: String(report.open) }, { id: 'mttd', name: $LL.incidentsMeanTimeToDetect(), value: duration(report.meanTimeToDetectSeconds) }, { id: 'mttr', name: $LL.incidentsMeanTimeToResolve(), value: duration(report.meanTimeToResolveSeconds) }] as stat (stat.id)}
              <div>
                <dt class="text-sm uppercase text-gray-500 dark:text-gray-400">{stat.name}</dt>
                <dd class="text-3xl font-semibold font-rajdhani dark:text-white" data-testid="incidents-{stat.id}">
                  {stat.value}
                </dd>
              </div>
            {/each}
          </dl>
        </section>

        <div class="grid gap-8 lg:grid-cols-2">
          <section class={sectionClass} aria-labelledby="incidents-severity" data-testid="incidents-by-severity">
            <h2 id="incidents-severity" class="mb-3 {headingClass}">{$LL.incidentsBySeverity()}</h2>
            <ul class="grid gap-2">
              {#each report.bySeverity as row (row.severity)}
                <li class="grid grid-cols-[minmax(7rem,10rem)_1fr_auto] items-center gap-3" data-testid="incidents-severity-{row.severity}">
                  <span class="truncate">{incidentSeverityName(row.severity, $LL)}</span>
                  <div class="h-3 overflow-hidden rounded bg-gray-200 dark:bg-gray-700" aria-hidden="true">
                    <div class="h-full bg-red-500" style="width: {(row.count / mostBySeverity) * 100}%"></div>
                  </div>
                  <span class="text-sm text-gray-600 dark:text-gray-400">
                    {rowText(row.count, row.meanTimeToResolveSeconds)}
                  </span>
                </li>
              {/each}
            </ul>
          </section>

          <section class={sectionClass} aria-labelledby="incidents-month" data-testid="incidents-by-month">
            <h2 id="incidents-month" class="mb-3 {headingClass}">{$LL.incidentsByMonth()}</h2>
            <ul class="grid gap-2">
              {#each report.byMonth as row (row.month)}
                <li class="grid grid-cols-[minmax(7rem,10rem)_1fr_auto] items-center gap-3">
                  <span class="truncate">{monthName(row.month)}</span>
                  <div class="h-3 overflow-hidden rounded bg-gray-200 dark:bg-gray-700" aria-hidden="true">
                    <div class="h-full bg-blue-500" style="width: {(row.count / mostByMonth) * 100}%"></div>
                  </div>
                  <span class="text-sm text-gray-600 dark:text-gray-400">
                    {rowText(row.count, row.meanTimeToResolveSeconds)}
                  </span>
                </li>
              {/each}
            </ul>
          </section>
        </div>

        <section class={sectionClass} aria-labelledby="incidents-repeat" data-testid="incidents-repeat">
          <h2 id="incidents-repeat" class="mb-1 {headingClass}">{$LL.incidentsRepeat()}</h2>
          <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.incidentsRepeatDescription()}</p>
          {#if report.repeatServices.length}
            <ul class="divide-y divide-gray-200 dark:divide-gray-700">
              {#each report.repeatServices as service (service.id)}
                <li class="flex items-center justify-between gap-3 py-2" data-testid="incidents-repeat-service">
                  <span class="min-w-0 break-words font-medium">{service.name}</span>
                  <span class="text-sm text-gray-600 dark:text-gray-400">{$LL.incidentsRepeatCount({ count: service.count })}</span>
                </li>
              {/each}
            </ul>
          {:else}
            <p class="text-gray-600 dark:text-gray-400">{$LL.incidentsRepeatNone()}</p>
          {/if}
        </section>

        <section class={sectionClass} aria-labelledby="incidents-list" data-testid="incidents-list">
          <h2 id="incidents-list" class="mb-3 {headingClass}">{$LL.incidents()}</h2>
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead class="text-xs uppercase text-gray-500 dark:text-gray-400">
                <tr>
                  <th class={cellClass} scope="col">{$LL.incident()}</th>
                  <th class={cellClass} scope="col">{$LL.incidentSeverity()}</th>
                  <th class={cellClass} scope="col">{$LL.workItemStatus()}</th>
                  <th class={cellClass} scope="col">{$LL.incidentDetectedAt()}</th>
                  <th class={cellClass} scope="col">{$LL.incidentTimeToResolve()}</th>
                  <th class={cellClass} scope="col">{$LL.incidentPostmortem()}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
                {#each report.incidents as incident (incident.id)}
                  <tr data-testid="incidents-row">
                    <td class="{cellClass} break-words">
                      <a class="font-medium {linkClass}" href="{appRoutes.projects}/{projectId}/items/{incident.id}">
                        <span class="me-1 font-mono" dir="ltr">{incident.itemKey}</span>
                        {incident.title}
                      </a>
                    </td>
                    <td class={cellClass}>
                      <span class="rounded px-2 py-0.5 text-xs font-semibold {incidentSeverityClasses[incident.severity]}">
                        {incidentSeverityName(incident.severity, $LL)}
                      </span>
                    </td>
                    <td class={cellClass}><ItemBadge entry={incident.status as any} kind="statuses" /></td>
                    <td class={cellClass}>{dateText(incident.detectedAt)}</td>
                    <td class={cellClass}>{incident.resolvedAt ? duration(incident.timeToResolveSeconds) : $LL.incidentOpen()}</td>
                    <td class={cellClass}>
                      {#if incident.hasPostmortem}
                        <Check class="h-4 w-4 text-green-600 dark:text-green-400" aria-hidden="true" />
                        <span class="sr-only">{$LL.incidentPostmortem()}</span>
                      {/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          {#if report.incidentsTruncated}
            <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
              {$LL.incidentsTruncated({ count: report.incidents.length })}
            </p>
          {/if}
        </section>
      {/if}
    {/if}
    <GuideLink slug="blameless-postmortems" label={$LL.postmortemGuideLink()} />
  </div>
</ProjectPageLayout>
