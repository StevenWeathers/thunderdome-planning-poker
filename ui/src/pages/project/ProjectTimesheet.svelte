<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronLeft, ChevronRight, Download } from '@lucide/svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import TextInput from '../../components/forms/TextInput.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import Timesheet from '../../components/report/Timesheet.svelte';
  import {
    addDays,
    buildSections,
    daysBetween,
    grandTotal,
    maxTimesheetDays,
    spanDays,
    timesheetCsv,
    weekOf,
  } from '../../components/report/timesheet';
  import { readTimesheetFilters, writeTimesheetFilters } from '../../components/report/timesheetFilters';
  import { formatDuration } from '../../components/workitem/worklogTime';
  import { formatDayForInput } from '../../dateUtils';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { ItemAssignee } from '../../types/workitem';
  import type { Timesheet as TimesheetData } from '../../types/report';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  // what a shared link asks for, this week being what there is otherwise
  const linked = readTimesheetFilters(window.location.search);
  const initialPeriod = linked.period ?? weekOf(formatDayForInput(new Date()));

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let from = $state(initialPeriod.from);
  let to = $state(initialPeriod.to);
  // the member the timesheet is limited to, empty for all of them
  let memberId = $state(linked.memberId);
  let timesheet = $state<TimesheetData | null>(null);
  // the names seen of members, so that the one picked stays in the list in a period without their work
  let known = $state<Record<string, string>>({});
  let ready = $state(false);

  // a slower, older response must not replace a newer one
  let request = 0;

  const rangeValid = $derived(from !== '' && to !== '' && from <= to && spanDays(from, to) <= maxTimesheetDays);
  const days = $derived(rangeValid ? daysBetween(from, to) : []);
  const sections = $derived(timesheet ? buildSections(timesheet) : []);
  const options = $derived.by(() => {
    const members = (timesheet?.members ?? []).filter(member => member.id !== '');
    const listed = members.map(member => ({ id: member.id, name: member.name }));
    if (memberId && !listed.some(member => member.id === memberId)) {
      listed.push({ id: memberId, name: known[memberId] || $LL.timesheetUnknownMember() });
    }

    return listed;
  });

  function load() {
    if (!rangeValid) {
      return;
    }
    const current = ++request;
    const query = new URLSearchParams({ from, to, offset: String(-new Date().getTimezoneOffset()) });
    if (memberId) {
      query.set('userId', memberId);
    }

    xfetch(`${projectPrefix}/timesheet?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          timesheet = result.data;
          for (const member of result.data.members) {
            known[member.id] = member.name;
          }
        }
      })
      .catch(() => {
        notifications.danger($LL.timesheetError());
      });
  }

  // days that can't be shown leave the address with those that were, while the member is named all the same
  function filtersChanged() {
    writeTimesheetFilters(rangeValid ? { from, to } : null, memberId);
    load();
  }

  // the timesheet names only those with time in the period, which the member of a link may have none of
  function nameLinkedMember() {
    xfetch(`${projectPrefix}/assignable-users`)
      .then(res => res.json())
      .then(result => {
        const member = (result.data as ItemAssignee[]).find(person => person.id === linked.memberId);
        if (member) {
          known[member.id] = member.name;
        }
      })
      // they are then listed as unknown, and the timesheet is theirs all the same
      .catch(() => {});
  }

  function shift(direction: 1 | -1) {
    const span = spanDays(from, to);
    from = addDays(from, direction * span);
    to = addDays(to, direction * span);
    filtersChanged();
  }

  function showThisWeek() {
    ({ from, to } = weekOf(formatDayForInput(new Date())));
    filtersChanged();
  }

  function download() {
    const csv = timesheetCsv(sections, {
      member: $LL.timesheetMember(),
      type: $LL.timesheetType(),
      typeItem: $LL.timesheetTypeItem(),
      typeCategory: $LL.timesheetTypeCategory(),
      ticket: $LL.timesheetTicket(),
      title: $LL.workItemTitle(),
      date: $LL.timesheetDate(),
      hours: $LL.timesheetHours(),
    });
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = `timesheet-${from}-${to}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    // a link without the days would show whoever opens it later another week
    writeTimesheetFilters({ from, to }, memberId);
    if (memberId) {
      nameLinkedMember();
    }

    xfetch(projectPrefix)
      .then(res => res.json())
      .then(result => {
        projectName = result.data.name;
        meta = result.meta ?? {};
        ready = true;
        load();
      })
      .catch(() => {
        notifications.danger($LL.timesheetError());
      });
  });

  const sectionClass = 'mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const labelClass = 'mb-1 block text-sm font-semibold text-gray-700 dark:text-gray-300';
</script>

<svelte:head>
  <title>{$LL.timesheet()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="timesheet" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{$LL.timesheet()}</span>
      </h1>
    </div>

    {#if ready}
      <div class={sectionClass}>
        <div class="flex flex-wrap items-end gap-3">
          <HollowButton onClick={() => shift(-1)} testid="timesheet-previous" options={{ 'aria-label': $LL.timesheetPrevious(), title: $LL.timesheetPrevious() }}>
            <ChevronLeft class="h-5 w-5 rtl:rotate-180" aria-hidden="true" />
          </HollowButton>
          <div>
            <label for="timesheet-from" class={labelClass}>{$LL.timesheetFrom()}</label>
            <TextInput bind:value={from} id="timesheet-from" type="date" onchange={filtersChanged} />
          </div>
          <div>
            <label for="timesheet-to" class={labelClass}>{$LL.timesheetTo()}</label>
            <TextInput bind:value={to} id="timesheet-to" type="date" min={from || undefined} onchange={filtersChanged} />
          </div>
          <HollowButton onClick={() => shift(1)} testid="timesheet-next" options={{ 'aria-label': $LL.timesheetNext(), title: $LL.timesheetNext() }}>
            <ChevronRight class="h-5 w-5 rtl:rotate-180" aria-hidden="true" />
          </HollowButton>
          <HollowButton onClick={showThisWeek} testid="timesheet-this-week">{$LL.timesheetThisWeek()}</HollowButton>
          <div class="min-w-48">
            <label for="timesheet-member" class={labelClass}>{$LL.timesheetMember()}</label>
            <SelectInput bind:value={memberId} id="timesheet-member" onchange={filtersChanged}>
              <option value="">{$LL.timesheetAllMembers()}</option>
              {#each options as member (member.id)}
                <option value={member.id}>{member.name || $LL.commentDeletedUser()}</option>
              {/each}
            </SelectInput>
          </div>
          <div class="ms-auto">
            <HollowButton onClick={download} testid="timesheet-export" disabled={!sections.length}>
              <span class="inline-flex items-center gap-1">
                <Download class="h-4 w-4" aria-hidden="true" />
                {$LL.timesheetExport()}
              </span>
            </HollowButton>
          </div>
        </div>
        {#if !rangeValid}
          <p class="mt-3 text-red-700 dark:text-red-300" role="alert" data-testid="timesheet-range-invalid">
            {$LL.timesheetRangeInvalid({ max: maxTimesheetDays })}
          </p>
        {/if}
      </div>

      {#if rangeValid && timesheet}
        {#if sections.length}
          <p class="mb-3 text-lg font-semibold dark:text-white" data-testid="timesheet-total">
            {$LL.timesheetTotal()}: {formatDuration(grandTotal(sections))}
          </p>
          <Timesheet {sections} {days} {projectId} />
        {:else}
          <p class="py-4 text-gray-600 dark:text-gray-400" data-testid="timesheet-empty">{$LL.timesheetEmpty()}</p>
        {/if}
      {/if}
    {/if}
  </div>
</ProjectPageLayout>
