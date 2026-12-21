<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronLeft, ChevronRight } from '@lucide/svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import TimeEntryForm from '../../components/project/TimeEntryForm.svelte';
  import PendingCeremonies from '../../components/project/PendingCeremonies.svelte';
  import TimeSuggestions from '../../components/project/TimeSuggestions.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import TextInput from '../../components/forms/TextInput.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import { addDays, maxTimesheetDays, spanDays, weekOf } from '../../components/report/timesheet';
  import { formatDuration } from '../../components/workitem/worklogTime';
  import { labelColorClasses } from '../../components/workitem/labelColors';
  import { formatDayForInput } from '../../dateUtils';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { TimeCategory, TimeEntry } from '../../types/timeentry';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  // the most entries one list holds, as the server holds it to
  const listMax = 500;

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const thisWeek = weekOf(formatDayForInput(new Date()));

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let from = $state(thisWeek.from);
  let to = $state(thisWeek.to);
  // whose time is listed
  let whose = $state<'me' | 'everyone'>('me');
  let categories = $state<TimeCategory[]>([]);
  let entries = $state<TimeEntry[]>([]);
  let ready = $state(false);
  // the entry being changed, an empty one is time being logged
  let editing = $state<TimeEntry | 'new' | null>(null);
  let removing = $state<TimeEntry | null>(null);

  // a slower, older response must not replace a newer one
  let request = 0;

  const rangeValid = $derived(from !== '' && to !== '' && from <= to && spanDays(from, to) <= maxTimesheetDays);
  const total = $derived(entries.reduce((sum, entry) => sum + entry.minutes, 0));
  // an entry in a category archived since stays in the list its entry is changed in
  const formCategories = $derived.by(() => {
    const open = categories.filter(category => !category.archived);
    if (editing && editing !== 'new' && !open.some(category => category.id === editing.categoryId)) {
      const own = categories.find(category => category.id === editing.categoryId);
      if (own) {
        return [own, ...open];
      }
    }

    return open;
  });
  const openCategories = $derived(categories.filter(category => !category.archived));

  const canChange = (entry: TimeEntry) => entry.author?.id === $user.id;
  const canRemove = (entry: TimeEntry) => canChange(entry) || Boolean(meta.canManage);
  const moment = (value: string) => new Date(value).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });

  function load() {
    if (!rangeValid) {
      return;
    }
    const current = ++request;
    const query = new URLSearchParams({ from, to, offset: String(-new Date().getTimezoneOffset()) });
    if (whose === 'me') {
      query.set('userId', $user.id);
    }

    xfetch(`${projectPrefix}/time-entries?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          entries = Array.isArray(result.data) ? result.data : [];
        }
      })
      .catch(() => {
        notifications.danger($LL.projectTimeLoadError());
      });
  }

  function shift(direction: 1 | -1) {
    const span = spanDays(from, to);
    from = addDays(from, direction * span);
    to = addDays(to, direction * span);
    load();
  }

  function showThisWeek() {
    ({ from, to } = weekOf(formatDayForInput(new Date())));
    load();
  }

  function saved() {
    editing = null;
    load();
  }

  function remove() {
    const entry = removing;
    removing = null;
    if (!entry) {
      return;
    }

    xfetch(`${projectPrefix}/time-entries/${entry.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.projectTimeDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.projectTimeDeleteError()));
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    Promise.all([
      xfetch(projectPrefix).then(res => res.json()),
      xfetch(`${projectPrefix}/time-categories?archived=true`).then(res => res.json()),
    ])
      .then(([project, list]) => {
        projectName = project.data.name;
        meta = project.meta ?? {};
        categories = Array.isArray(list.data) ? list.data : [];
        ready = true;
        load();
      })
      .catch(() => {
        notifications.danger($LL.projectTimeLoadError());
      });
  });

  const sectionClass = 'mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const labelClass = 'mb-1 block text-sm font-semibold text-gray-700 dark:text-gray-300';
</script>

<svelte:head>
  <title>{$LL.projectTime()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="time"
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
        <span class="text-gray-500 dark:text-gray-400">{$LL.projectTime()}</span>
      </h1>
      {#if ready && !meta.archivedAt}
        <SolidButton onClick={() => (editing = 'new')} disabled={openCategories.length === 0} testid="project-time-log">
          {$LL.projectTimeLog()}
        </SolidButton>
      {/if}
    </div>

    {#if ready}
      {#if !meta.archivedAt}
        <PendingCeremonies {xfetch} {notifications} {projectId} onconfirmed={load} />
        <TimeSuggestions {xfetch} {notifications} {projectId} categories={openCategories} onconfirmed={load} />
      {/if}

      {#if openCategories.length === 0}
        <p class="mb-4 text-gray-700 dark:text-gray-300" data-testid="project-time-no-categories">
          {$LL.projectTimeNoCategories()}
        </p>
      {/if}

      <div class={sectionClass}>
        <div class="flex flex-wrap items-end gap-3">
          <HollowButton
            onClick={() => shift(-1)}
            testid="project-time-previous"
            options={{ 'aria-label': $LL.timesheetPrevious(), title: $LL.timesheetPrevious() }}
          >
            <ChevronLeft class="h-5 w-5 rtl:rotate-180" aria-hidden="true" />
          </HollowButton>
          <div>
            <label for="project-time-from" class={labelClass}>{$LL.timesheetFrom()}</label>
            <TextInput bind:value={from} id="project-time-from" type="date" onchange={load} />
          </div>
          <div>
            <label for="project-time-to" class={labelClass}>{$LL.timesheetTo()}</label>
            <TextInput bind:value={to} id="project-time-to" type="date" min={from || undefined} onchange={load} />
          </div>
          <HollowButton
            onClick={() => shift(1)}
            testid="project-time-next"
            options={{ 'aria-label': $LL.timesheetNext(), title: $LL.timesheetNext() }}
          >
            <ChevronRight class="h-5 w-5 rtl:rotate-180" aria-hidden="true" />
          </HollowButton>
          <HollowButton onClick={showThisWeek} testid="project-time-this-week">{$LL.timesheetThisWeek()}</HollowButton>
          <div class="min-w-48">
            <label for="project-time-whose" class={labelClass}>{$LL.timesheetMember()}</label>
            <SelectInput bind:value={whose} id="project-time-whose" onchange={load}>
              <option value="me">{$LL.projectTimeOnlyMe()}</option>
              <option value="everyone">{$LL.timesheetAllMembers()}</option>
            </SelectInput>
          </div>
        </div>
        {#if !rangeValid}
          <p class="mt-3 text-red-700 dark:text-red-300" role="alert" data-testid="project-time-range-invalid">
            {$LL.timesheetRangeInvalid({ max: maxTimesheetDays })}
          </p>
        {/if}
      </div>

      {#if rangeValid}
        {#if entries.length}
          <p class="mb-3 text-lg font-semibold dark:text-white" data-testid="project-time-total">
            {$LL.timesheetTotal()}: {formatDuration(total)}
          </p>
          {#if entries.length >= listMax}
            <p class="mb-3 text-gray-700 dark:text-gray-300" data-testid="project-time-truncated">
              {$LL.projectTimeTruncated({ max: listMax })}
            </p>
          {/if}
          <div class="overflow-x-auto rounded-lg bg-white shadow dark:bg-gray-800">
            <table class="w-full text-start">
              <thead class="text-sm uppercase text-gray-600 dark:text-gray-400">
                <tr>
                  <th class="px-4 py-2 text-start">{$LL.timesheetDate()}</th>
                  <th class="px-4 py-2 text-start">{$LL.projectTimeCategory()}</th>
                  <th class="px-4 py-2 text-start">{$LL.timesheetMember()}</th>
                  <th class="px-4 py-2 text-start">{$LL.projectTimeSpent()}</th>
                  <th class="px-4 py-2 text-start">{$LL.projectTimeDescription()}</th>
                  <th class="px-4 py-2"><span class="sr-only">{$LL.actions()}</span></th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
                {#each entries as entry (entry.id)}
                  <tr data-testid="project-time-row">
                    <td class="whitespace-nowrap px-4 py-2">
                      <time datetime={entry.startedAt}>{moment(entry.startedAt)}</time>
                    </td>
                    <td class="px-4 py-2">
                      <span
                        class="rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[entry.categoryColor] ??
                          labelColorClasses.gray}"
                        data-testid="project-time-row-category">{entry.categoryName}</span
                      >
                    </td>
                    <td class="px-4 py-2">{entry.author?.name || $LL.commentDeletedUser()}</td>
                    <td class="whitespace-nowrap px-4 py-2 font-semibold" data-testid="project-time-row-minutes">
                      {formatDuration(entry.minutes)}
                    </td>
                    <td class="whitespace-pre-line break-words px-4 py-2">{entry.description}</td>
                    <td class="whitespace-nowrap px-4 py-2 text-end">
                      {#if !meta.archivedAt}
                        {#if canChange(entry)}
                          <HollowButton onClick={() => (editing = entry)} testid="project-time-edit">
                            {$LL.edit()}
                          </HollowButton>
                        {/if}
                        {#if canRemove(entry)}
                          <HollowButton color="red" onClick={() => (removing = entry)} testid="project-time-delete">
                            {$LL.delete()}
                          </HollowButton>
                        {/if}
                      {/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {:else}
          <p class="py-4 text-gray-600 dark:text-gray-400" data-testid="project-time-empty">
            {$LL.projectTimeEmpty()}
          </p>
        {/if}
      {/if}
    {/if}
  </div>
</ProjectPageLayout>

{#if editing}
  <TimeEntryForm
    {xfetch}
    {notifications}
    {projectId}
    categories={formCategories}
    entry={editing === 'new' ? null : editing}
    onSaved={saved}
    onClose={() => (editing = null)}
  />
{/if}

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = null)}
    handleDelete={remove}
    confirmText={$LL.projectTimeDeleteConfirm({
      minutes: formatDuration(removing.minutes),
      category: removing.categoryName,
    })}
    confirmBtnText={$LL.delete()}
  />
{/if}
