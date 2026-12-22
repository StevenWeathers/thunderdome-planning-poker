<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { labelColorClasses } from '../workitem/labelColors';
  import { addDays } from '../report/timesheet';
  import { formatDuration, parseDuration } from '../workitem/worklogTime';
  import { formatDayForInput } from '../../dateUtils';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { PL } from './projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemAssignee } from '../../types/workitem';
  import type { CeremonyOccurrence, ProjectCeremony, TimeCategory } from '../../types/timeentry';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, notifications, projectId }: Props = $props();

  // the most ceremonies a project has, and how far ahead the upcoming ones are listed
  const maxCeremonies = 50;
  const upcomingDays = 60;
  const maxMinutes = 1440;
  const intervals = [1, 2, 3, 4, 6, 8];
  const weekdayOrder = [1, 2, 3, 4, 5, 6, 0];

  const url = $derived(`/api/projects/${projectId}/ceremonies`);
  const settingsUrl = $derived(`/api/projects/${projectId}/ceremony-settings`);

  let ceremonies = $state<ProjectCeremony[]>([]);
  let categories = $state<TimeCategory[]>([]);
  let people = $state<ItemAssignee[]>([]);
  let loaded = $state(false);
  // the ceremony being changed, an empty ID is one being added
  let editing = $state<ProjectCeremony | null>(null);
  let removing = $state<ProjectCeremony | null>(null);
  let upcoming = $state<ProjectCeremony | null>(null);
  let occurrences = $state<CeremonyOccurrence[]>([]);
  let saving = $state(false);
  let subtractFromCapacity = $state(false);

  let title = $state('');
  let categoryId = $state('');
  let duration = $state('');
  let startTime = $state('09:00');
  let timeZone = $state('');
  let weekdays = $state<number[]>([]);
  let intervalWeeks = $state(1);
  let startDate = $state('');
  let endDate = $state('');
  let active = $state(true);
  let allMembers = $state(true);
  let attendeeIds = $state<string[]>([]);

  const zones = $derived.by(() => {
    const supported =
      typeof Intl.supportedValuesOf === 'function' ? (Intl.supportedValuesOf('timeZone') as string[]) : [];
    const list = supported.includes('UTC') ? supported : ['UTC', ...supported];

    return timeZone && !list.includes(timeZone) ? [timeZone, ...list] : list;
  });
  const minutes = $derived(parseDuration(duration));
  const durationValid = $derived(minutes !== null && minutes <= maxMinutes);
  const canSave = $derived(
    !saving &&
      title.trim() !== '' &&
      categoryId !== '' &&
      durationValid &&
      /^\d{2}:\d{2}$/.test(startTime) &&
      timeZone !== '' &&
      weekdays.length > 0 &&
      startDate !== '' &&
      (endDate === '' || endDate >= startDate) &&
      (allMembers || attendeeIds.length > 0),
  );
  // a category archived since stays on the ceremony that has it until it is moved to another
  const formCategories = $derived.by(() => {
    const open = categories.filter(category => !category.archived);
    const own = editing?.id ? categories.find(category => category.id === editing?.categoryId) : undefined;

    return own && own.archived ? [own, ...open] : open;
  });

  const errors: Record<string, () => string> = {
    CEREMONY_INVALID: () => $LL.ceremonyInvalid(),
    CEREMONY_LIMIT_REACHED: () => $LL.ceremonyLimit({ max: maxCeremonies }),
    TIME_CATEGORY_NOT_FOUND: () => $LL.ceremonyInvalid(),
    CEREMONY_NOT_FOUND: () => $LL.ceremonyGone(),
    CEREMONY_OCCURRENCE_INVALID: () => $LL.ceremonyOccurrenceInvalid(),
  };

  // 2024-01-07 was a Sunday, so day 0 is Sunday as in the server
  const weekdayName = (day: number, style: 'short' | 'long' = 'short') =>
    new Date(Date.UTC(2024, 0, 7 + day)).toLocaleDateString($locale, { weekday: style, timeZone: 'UTC' });
  const orderedDays = (days: number[]) => weekdayOrder.filter(day => days.includes(day));
  const summary = (ceremony: ProjectCeremony) =>
    $LL.ceremonySummary({
      days: orderedDays(ceremony.weekdays)
        .map(day => weekdayName(day))
        .join(', '),
      time: ceremony.startTime,
      zone: ceremony.timeZone,
      duration: formatDuration(ceremony.durationMinutes),
    });
  const occurrenceTime = (occurrence: CeremonyOccurrence) =>
    new Date(occurrence.startsAt).toLocaleString($locale, { dateStyle: 'full', timeStyle: 'short' });

  function load() {
    Promise.all([
      xfetch(url).then(res => res.json()),
      xfetch(`/api/projects/${projectId}/time-categories?archived=true`).then(res => res.json()),
      xfetch(`/api/projects/${projectId}/assignable-users`).then(res => res.json()),
      xfetch(settingsUrl).then(res => res.json()),
    ])
      .then(([list, categoryList, userList, settings]) => {
        subtractFromCapacity = Boolean(settings.data?.subtractFromCapacity);
        ceremonies = Array.isArray(list.data) ? list.data : [];
        categories = Array.isArray(categoryList.data) ? categoryList.data : [];
        people = Array.isArray(userList.data) ? userList.data : [];
        loaded = true;
      })
      .catch(() => notifications.danger($LL.ceremoniesLoadError()));
  }

  function startEdit(ceremony: ProjectCeremony | null) {
    saving = false;
    editing = ceremony ?? {
      id: '',
      projectId,
      categoryId: '',
      categoryName: '',
      categoryColor: 'gray',
      title: '',
      durationMinutes: 15,
      startTime: '09:00',
      timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC',
      weekdays: [1, 2, 3, 4, 5],
      intervalWeeks: 1,
      startDate: formatDayForInput(new Date()),
      endDate: '',
      active: true,
      allMembers: true,
      attendees: [],
      cancelledDates: [],
      createdAt: '',
    };
    title = editing.title;
    categoryId = editing.categoryId || categories.find(category => !category.archived)?.id || '';
    duration = formatDuration(editing.durationMinutes);
    startTime = editing.startTime;
    timeZone = editing.timeZone;
    weekdays = [...editing.weekdays];
    intervalWeeks = editing.intervalWeeks;
    startDate = editing.startDate;
    endDate = editing.endDate;
    active = editing.active;
    allMembers = editing.allMembers;
    attendeeIds = editing.attendees.map(person => person.id);
  }

  function toggleWeekday(day: number, checked: boolean) {
    weekdays = checked ? [...weekdays, day] : weekdays.filter(other => other !== day);
  }

  function toggleAttendee(id: string, checked: boolean) {
    attendeeIds = checked ? [...attendeeIds, id] : attendeeIds.filter(other => other !== id);
  }

  function save(event: Event) {
    event.preventDefault();
    const ceremony = editing;
    if (!ceremony || !canSave) {
      return;
    }
    saving = true;

    xfetch(ceremony.id ? `${url}/${ceremony.id}` : url, {
      method: ceremony.id ? 'PUT' : 'POST',
      body: {
        categoryId,
        title: title.trim(),
        durationMinutes: minutes,
        startTime,
        timeZone,
        weekdays,
        intervalWeeks,
        startDate,
        endDate,
        active,
        allMembers,
        attendeeIds: allMembers ? [] : attendeeIds,
      },
    })
      .then(() => {
        notifications.success($LL.ceremonySaved());
        editing = null;
        load();
      })
      .catch(async error => {
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.ceremonySaveError());
        saving = false;
      });
  }

  function remove() {
    const ceremony = removing;
    removing = null;
    if (!ceremony) {
      return;
    }

    xfetch(`${url}/${ceremony.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.ceremonyDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.ceremonyDeleteError()));
  }

  function saveSubtract(checked: boolean) {
    const previous = subtractFromCapacity;
    subtractFromCapacity = checked;

    xfetch(settingsUrl, { method: 'PUT', body: { subtractFromCapacity: checked } })
      .then(() => notifications.success($LL.ceremonySaved()))
      .catch(() => {
        subtractFromCapacity = previous;
        notifications.danger($LL.ceremonySaveError());
      });
  }

  function showUpcoming(ceremony: ProjectCeremony) {
    upcoming = ceremony;
    occurrences = [];
    const today = formatDayForInput(new Date());
    const query = new URLSearchParams({ from: today, to: addDays(today, upcomingDays) });

    xfetch(`${url}/${ceremony.id}/occurrences?${query}`)
      .then(res => res.json())
      .then(result => {
        occurrences = Array.isArray(result.data) ? result.data : [];
      })
      .catch(() => notifications.danger($LL.ceremoniesLoadError()));
  }

  function callOff(occurrence: CeremonyOccurrence, cancelled: boolean) {
    const ceremony = upcoming;
    if (!ceremony) {
      return;
    }

    xfetch(`${url}/${ceremony.id}/cancellations/${occurrence.date}`, { method: cancelled ? 'PUT' : 'DELETE' })
      .then(() => {
        notifications.success($LL.ceremonySaved());
        showUpcoming(ceremony);
        load();
      })
      .catch(async error => {
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.ceremonySaveError());
      });
  }

  onMount(load);

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-ceremonies">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.ceremoniesTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.ceremoniesDescription()}</p>

  {#if loaded}
    {#if ceremonies.length === 0}
      <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.ceremoniesNone()}</p>
    {/if}

    <ul class="mb-4 divide-y divide-gray-200 dark:divide-gray-700">
      {#each ceremonies as ceremony (ceremony.id)}
        <li class="flex flex-wrap items-center justify-between gap-3 py-3" data-testid="project-ceremony-row">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-semibold dark:text-white" data-testid="project-ceremony-title">{ceremony.title}</span>
              <span
                class="rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[ceremony.categoryColor] ??
                  labelColorClasses.gray}">{ceremony.categoryName}</span
              >
              {#if !ceremony.active}
                <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="project-ceremony-paused">
                  {$LL.ceremonyPaused()}
                </span>
              {/if}
            </div>
            <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="project-ceremony-summary">
              {summary(ceremony)}{ceremony.intervalWeeks > 1
                ? `, ${$LL.ceremonyEveryNWeeks({ count: ceremony.intervalWeeks })}`
                : ''}
            </p>
            <p class="text-sm text-gray-600 dark:text-gray-400">
              {ceremony.allMembers
                ? $LL.ceremonyEveryone()
                : $LL.ceremonyAttendeesCount({ count: ceremony.attendees.length })}
            </p>
          </div>
          <div class="flex gap-2">
            <HollowButton onClick={() => showUpcoming(ceremony)} testid="project-ceremony-upcoming">
              {$LL.ceremonyUpcoming()}
            </HollowButton>
            <HollowButton onClick={() => startEdit(ceremony)} testid="project-ceremony-edit">{$LL.edit()}</HollowButton>
            <HollowButton color="red" onClick={() => (removing = ceremony)} testid="project-ceremony-delete">
              {$LL.delete()}
            </HollowButton>
          </div>
        </li>
      {/each}
    </ul>

    <SolidButton onClick={() => startEdit(null)} testid="project-ceremony-add">{$LL.ceremonyAdd()}</SolidButton>

    <div class="mt-6 border-t border-gray-200 pt-4 dark:border-gray-700">
      <label class="flex cursor-pointer items-center gap-2 font-semibold text-gray-800 dark:text-gray-200">
        <input
          type="checkbox"
          class="h-4 w-4"
          checked={subtractFromCapacity}
          onchange={(event: Event) => saveSubtract((event.target as HTMLInputElement).checked)}
          data-testid="ceremony-subtract-capacity"
        />
        <span>{$PL.ceremonySubtractCapacity()}</span>
      </label>
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$PL.ceremonySubtractCapacityHelp()}</p>
    </div>
  {/if}
</div>

{#if editing}
  <Modal closeModal={() => (editing = null)} ariaLabel={editing.id ? $LL.ceremonyEdit() : $LL.ceremonyAdd()}>
    <form onsubmit={save} name="projectCeremony" class="space-y-4">
      <div>
        <label class={labelClass} for="ceremonyTitle">{$LL.ceremonyName()}</label>
        <TextInput bind:value={title} id="ceremonyTitle" maxlength={100} required />
      </div>
      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class={labelClass} for="ceremonyCategory">{$LL.projectTimeCategory()}</label>
          <SelectInput bind:value={categoryId} id="ceremonyCategory" required>
            {#each formCategories as category (category.id)}
              <option value={category.id}>{category.name}</option>
            {/each}
          </SelectInput>
        </div>
        <div>
          <label class={labelClass} for="ceremonyDuration">{$LL.ceremonyDuration()}</label>
          <TextInput bind:value={duration} id="ceremonyDuration" placeholder="15m" required />
        </div>
        <div>
          <label class={labelClass} for="ceremonyStartTime">{$LL.ceremonyStartTime()}</label>
          <TextInput bind:value={startTime} id="ceremonyStartTime" type="time" required />
        </div>
        <div>
          <label class={labelClass} for="ceremonyTimeZone">{$LL.ceremonyTimeZone()}</label>
          <SelectInput bind:value={timeZone} id="ceremonyTimeZone" required>
            {#each zones as zone (zone)}
              <option value={zone}>{zone}</option>
            {/each}
          </SelectInput>
        </div>
      </div>

      <fieldset>
        <legend class={labelClass}>{$LL.ceremonyWeekdays()}</legend>
        <div class="flex flex-wrap gap-3">
          {#each weekdayOrder as day (day)}
            <label class="flex cursor-pointer items-center gap-1 text-gray-800 dark:text-gray-200">
              <input
                type="checkbox"
                class="h-4 w-4"
                checked={weekdays.includes(day)}
                aria-label={weekdayName(day, 'long')}
                onchange={(event: Event) => toggleWeekday(day, (event.target as HTMLInputElement).checked)}
                data-testid="ceremony-weekday-{day}"
              />
              <span>{weekdayName(day)}</span>
            </label>
          {/each}
        </div>
        <div class="mt-2 flex gap-2">
          <HollowButton onClick={() => (weekdays = [1, 2, 3, 4, 5])} testid="ceremony-preset-weekdays">
            {$LL.ceremonyPresetWeekdays()}
          </HollowButton>
          <HollowButton onClick={() => (weekdays = [0, 1, 2, 3, 4, 5, 6])} testid="ceremony-preset-every-day">
            {$LL.ceremonyPresetEveryDay()}
          </HollowButton>
        </div>
      </fieldset>

      <div class="grid gap-4 sm:grid-cols-3">
        <div>
          <label class={labelClass} for="ceremonyInterval">{$LL.ceremonyRepeats()}</label>
          <SelectInput bind:value={intervalWeeks} id="ceremonyInterval">
            {#each intervals as weeks (weeks)}
              <option value={weeks}>
                {weeks === 1 ? $LL.ceremonyEveryWeek() : $LL.ceremonyEveryNWeeks({ count: weeks })}
              </option>
            {/each}
          </SelectInput>
        </div>
        <div>
          <label class={labelClass} for="ceremonyStartDate">{$LL.ceremonyStartDate()}</label>
          <TextInput bind:value={startDate} id="ceremonyStartDate" type="date" required />
        </div>
        <div>
          <label class={labelClass} for="ceremonyEndDate">{$LL.ceremonyEndDate()}</label>
          <TextInput bind:value={endDate} id="ceremonyEndDate" type="date" min={startDate || undefined} />
        </div>
      </div>

      <div>
        <label class={labelClass} for="ceremonyWho">{$LL.ceremonyAttendees()}</label>
        <SelectInput
          value={allMembers ? 'all' : 'chosen'}
          id="ceremonyWho"
          onchange={(event: Event) => (allMembers = (event.target as HTMLSelectElement).value === 'all')}
        >
          <option value="all">{$LL.ceremonyEveryone()}</option>
          <option value="chosen">{$LL.ceremonyChosen()}</option>
        </SelectInput>
        {#if !allMembers}
          <ul class="mt-2 max-h-48 space-y-1 overflow-y-auto" data-testid="ceremony-attendees">
            {#each people as person (person.id)}
              <li>
                <label class="flex cursor-pointer items-center gap-2 text-gray-800 dark:text-gray-200">
                  <input
                    type="checkbox"
                    class="h-4 w-4"
                    checked={attendeeIds.includes(person.id)}
                    onchange={(event: Event) => toggleAttendee(person.id, (event.target as HTMLInputElement).checked)}
                  />
                  <span>{person.name}</span>
                </label>
              </li>
            {/each}
          </ul>
        {/if}
      </div>

      <label class="flex cursor-pointer items-center gap-2 text-gray-800 dark:text-gray-200">
        <input type="checkbox" class="h-4 w-4" bind:checked={active} data-testid="ceremony-active" />
        <span>{$LL.ceremonyActive()}</span>
      </label>

      <div class="flex justify-end gap-2">
        <HollowButton onClick={() => (editing = null)} testid="project-ceremony-cancel">{$LL.cancel()}</HollowButton>
        <SolidButton type="submit" disabled={!canSave} testid="project-ceremony-save">{$LL.save()}</SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if upcoming}
  <Modal closeModal={() => (upcoming = null)} ariaLabel={$LL.ceremonyUpcomingTitle({ title: upcoming.title })}>
    <p class="mb-3 text-lg font-semibold text-gray-800 dark:text-gray-100">
      {$LL.ceremonyUpcomingTitle({ title: upcoming.title })}
    </p>
    {#if occurrences.length === 0}
      <p class="text-gray-700 dark:text-gray-300" data-testid="ceremony-upcoming-none">{$LL.ceremonyUpcomingNone()}</p>
    {:else}
      <ul class="max-h-80 divide-y divide-gray-200 overflow-y-auto dark:divide-gray-700">
        {#each occurrences as occurrence (occurrence.date)}
          <li class="flex flex-wrap items-center justify-between gap-3 py-2" data-testid="ceremony-occurrence">
            <span class={occurrence.cancelled ? 'text-gray-500 line-through' : 'text-gray-800 dark:text-gray-200'}>
              {occurrenceTime(occurrence)}
            </span>
            {#if occurrence.cancelled}
              <HollowButton onClick={() => callOff(occurrence, false)} testid="ceremony-restore">
                {$LL.ceremonyRestore()}
              </HollowButton>
            {:else}
              <HollowButton color="red" onClick={() => callOff(occurrence, true)} testid="ceremony-call-off">
                {$LL.ceremonyCallOff()}
              </HollowButton>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </Modal>
{/if}

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = null)}
    handleDelete={remove}
    confirmText={$LL.ceremonyDeleteConfirm({ title: removing.title })}
    confirmBtnText={$LL.delete()}
  />
{/if}
