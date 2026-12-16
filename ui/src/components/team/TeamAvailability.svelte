<script lang="ts">
  import { onMount } from 'svelte';
  import { Trash2 } from '@lucide/svelte';

  import UserAvatar from '../user/UserAvatar.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import HolidaysList from './HolidaysList.svelte';
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import { validateUserIsAdmin } from '../../validationUtils';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { TeamMemberAvailability, TimeOff } from '../../types/availability';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the team */
    teamPrefix: string;
    /** whether the team or its organization is subscribed, changing availability being a subscribed feature */
    subscribed?: boolean;
    /** team admins change anyone's availability and time off, members only their own */
    canManage?: boolean;
  }

  let { xfetch, notifications, teamPrefix, subscribed = false, canManage = false }: Props = $props();

  // Monday first
  const weekdays = [1, 2, 3, 4, 5, 6, 0];
  const locked = $derived(AppConfig.SubscriptionsEnabled && !subscribed && !validateUserIsAdmin($user));

  let members = $state<TeamMemberAvailability[]>([]);
  // what is being edited for each member, by user ID
  let drafts = $state<Record<string, { workingDays: number[]; focusPercent: number }>>({});
  let timeOff = $state<TimeOff[]>([]);
  let saving = $state('');
  let offUser = $state('');
  let offStart = $state('');
  let offEnd = $state('');

  const canEdit = (userId: string) => !locked && (canManage || userId === $user.id);
  const dayName = (day: number) =>
    new Date(Date.UTC(2023, 0, 1 + day)).toLocaleDateString($locale, { weekday: 'short', timeZone: 'UTC' });
  const formatDate = (value: string) =>
    new Date(`${value}T00:00:00Z`).toLocaleDateString($locale, { dateStyle: 'medium', timeZone: 'UTC' });
  const today = () => new Date().toISOString().slice(0, 10);
  const editable = $derived(members.filter(m => canEdit(m.user.id)));

  function loadAvailability() {
    xfetch(`${teamPrefix}/availability`)
      .then(res => res.json())
      .then(result => {
        members = result.data;
        drafts = Object.fromEntries(
          members.map(m => [m.user.id, { workingDays: [...m.workingDays], focusPercent: m.focusPercent }]),
        );
        if (!offUser || !members.some(m => m.user.id === offUser)) {
          offUser = members.some(m => m.user.id === $user.id) ? $user.id : (members[0]?.user.id ?? '');
        }
      })
      .catch(() => notifications.danger($LL.availabilityGetError()));
  }

  function loadTimeOff() {
    xfetch(`${teamPrefix}/time-off?from=${today()}`)
      .then(res => res.json())
      .then(result => {
        timeOff = result.data;
      })
      .catch(() => notifications.danger($LL.timeOffGetError()));
  }

  function toggleDay(userId: string, day: number) {
    const draft = drafts[userId];
    draft.workingDays = draft.workingDays.includes(day)
      ? draft.workingDays.filter(d => d !== day)
      : [...draft.workingDays, day];
  }

  function save(member: TeamMemberAvailability) {
    const draft = drafts[member.user.id];
    saving = member.user.id;
    xfetch(`${teamPrefix}/users/${member.user.id}/availability`, {
      method: 'PUT',
      body: { workingDays: draft.workingDays, focusPercent: Math.round(Number(draft.focusPercent) || 0) },
    })
      .then(() => {
        notifications.success($LL.availabilitySaved());
        loadAvailability();
      })
      .catch(() => notifications.danger($LL.availabilitySaveError()))
      .finally(() => (saving = ''));
  }

  function addTimeOff(event: Event) {
    event.preventDefault();
    xfetch(`${teamPrefix}/users/${offUser}/time-off`, {
      method: 'POST',
      body: { startDate: offStart, endDate: offEnd || offStart },
    })
      .then(() => {
        notifications.success($LL.timeOffAdded());
        offStart = '';
        offEnd = '';
        loadTimeOff();
      })
      .catch(() => notifications.danger($LL.timeOffAddError()));
  }

  function removeTimeOff(off: TimeOff) {
    xfetch(`${teamPrefix}/time-off/${off.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.timeOffRemoved());
        loadTimeOff();
      })
      .catch(() => notifications.danger($LL.timeOffRemoveError()));
  }

  onMount(() => {
    loadAvailability();
    loadTimeOff();
  });

  const inputClass =
    'w-20 rounded bg-gray-100 px-2 py-1 text-gray-900 dark:bg-gray-700 dark:text-white focus:ring-2 focus:ring-purple-500 dark:focus:ring-purple-400 outline-none';
</script>

<div class="w-full space-y-6" data-testid="team-availability">
  <p class="text-gray-700 dark:text-gray-300">{$LL.availabilityDescription()}</p>

  {#if locked}
    <FeatureSubscribeBanner salesPitch={$LL.availabilitySubscribe()} />
  {/if}

  <section class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" aria-labelledby="availability-heading">
    <h2 id="availability-heading" class="mb-1 font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {$LL.availability()}
    </h2>
    <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.availabilityFocusHelp()}</p>
    <div class="overflow-x-auto">
      <table class="w-full text-start">
        <thead>
          <tr class="text-sm uppercase text-gray-500 dark:text-gray-400">
            <th class="py-2 pe-3 text-start font-semibold">{$LL.timeOffPerson()}</th>
            <th class="px-2 text-start font-semibold">{$LL.availabilityWorkingDays()}</th>
            <th class="px-2 text-start font-semibold">{$LL.availabilityFocus()}</th>
            {#if editable.length > 0}<th class="ps-2"><span class="sr-only">{$LL.actions()}</span></th>{/if}
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
          {#each members as member (member.user.id)}
            {@const draft = drafts[member.user.id]}
            <tr data-testid="availability-member-{member.user.id}">
              <td class="py-2 pe-3">
                <span class="flex items-center gap-2 text-gray-900 dark:text-white">
                  <UserAvatar
                    warriorId={member.user.id}
                    avatar={member.user.avatar}
                    gravatarHash={member.user.gravatarHash}
                    pictureUrl={member.user.pictureUrl}
                    userName={member.user.name}
                    width={24}
                    class="h-6 w-6 rounded-full"
                  />
                  {member.user.name}
                </span>
              </td>
              <td class="px-2">
                <div class="flex gap-1" role="group" aria-label="{$LL.availabilityWorkingDays()}: {member.user.name}">
                  {#each weekdays as day (day)}
                    {@const on = draft?.workingDays.includes(day) ?? false}
                    <button
                      type="button"
                      class="w-10 rounded px-1 py-1 text-sm font-semibold {on
                        ? 'bg-blue-500 text-white dark:bg-sky-600'
                        : 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-300'} disabled:cursor-default disabled:opacity-70"
                      aria-pressed={on}
                      disabled={!canEdit(member.user.id)}
                      onclick={() => toggleDay(member.user.id, day)}
                      data-testid="availability-day-{member.user.id}-{day}"
                    >
                      {dayName(day)}
                    </button>
                  {/each}
                </div>
              </td>
              <td class="px-2">
                {#if canEdit(member.user.id) && draft}
                  <input
                    type="number"
                    min="1"
                    max="100"
                    step="5"
                    class={inputClass}
                    aria-label="{$LL.availabilityFocus()}: {member.user.name}"
                    bind:value={draft.focusPercent}
                  />
                {:else}
                  {member.focusPercent}%
                {/if}
              </td>
              {#if editable.length > 0}
                <td class="ps-2">
                  {#if canEdit(member.user.id)}
                    <SolidButton
                      color="blue"
                      disabled={saving === member.user.id || !draft || draft.workingDays.length === 0}
                      onClick={() => save(member)}
                      testid="availability-save-{member.user.id}"
                    >
                      {$LL.save()}
                    </SolidButton>
                  {/if}
                </td>
              {/if}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </section>

  <section class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" aria-labelledby="time-off-heading" data-testid="time-off">
    <h2 id="time-off-heading" class="mb-1 font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {$LL.timeOff()}
    </h2>
    <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.timeOffDescription()}</p>

    {#if timeOff.length === 0}
      <p class="py-3 text-gray-600 dark:text-gray-400">{$LL.timeOffNone()}</p>
    {:else}
      <ul class="divide-y divide-gray-200 dark:divide-gray-700">
        {#each timeOff as off (off.id)}
          <li class="flex items-center gap-3 py-2" data-testid="time-off-{off.id}">
            <span class="flex w-48 shrink-0 items-center gap-2 text-gray-900 dark:text-white">
              <UserAvatar
                warriorId={off.user.id}
                avatar={off.user.avatar}
                gravatarHash={off.user.gravatarHash}
                pictureUrl={off.user.pictureUrl}
                userName={off.user.name}
                width={24}
                class="h-6 w-6 rounded-full"
              />
              {off.user.name}
            </span>
            <span class="grow text-gray-700 dark:text-gray-300">
              {off.startDate === off.endDate
                ? formatDate(off.startDate)
                : `${formatDate(off.startDate)} – ${formatDate(off.endDate)}`}
            </span>
            {#if canEdit(off.user.id)}
              <button
                type="button"
                class="text-red-500 hover:text-red-700 dark:text-red-400"
                aria-label="{$LL.remove()}: {off.user.name}"
                onclick={() => removeTimeOff(off)}
                data-testid="time-off-remove-{off.id}"
              >
                <Trash2 class="h-5 w-5" />
              </button>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}

    {#if !locked && members.length > 0}
      <form class="mt-4 flex flex-wrap items-end gap-3" onsubmit={addTimeOff}>
        {#if canManage}
          <div>
            <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="time-off-person">
              {$LL.timeOffPerson()}
            </label>
            <SelectInput id="time-off-person" bind:value={offUser}>
              {#each members as member (member.user.id)}
                <option value={member.user.id}>{member.user.name}</option>
              {/each}
            </SelectInput>
          </div>
        {/if}
        <div>
          <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="time-off-start">
            {$LL.timeOffFirstDay()}
          </label>
          <TextInput id="time-off-start" type="date" bind:value={offStart} required data-testid="time-off-start" />
        </div>
        <div>
          <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="time-off-end">
            {$LL.timeOffLastDay()}
          </label>
          <TextInput id="time-off-end" type="date" bind:value={offEnd} min={offStart} data-testid="time-off-end" />
        </div>
        <SolidButton type="submit" testid="time-off-add">{$LL.timeOffAdd()}</SolidButton>
      </form>
    {/if}
  </section>

  <HolidaysList {xfetch} {notifications} apiPrefix={teamPrefix} ownScope="team" canManage={canManage && !locked} />
</div>
