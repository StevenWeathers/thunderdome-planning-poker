<script lang="ts">
  import { untrack } from 'svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sprint, SprintCapacity, SprintCapacityMember, SprintCapacityValues } from '../../types/sprint';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    sprint: Sprint;
    /** project admins set what any member can give, members only their own */
    canManage?: boolean;
  }

  let { xfetch, notifications, projectPrefix, sprint, canManage = false }: Props = $props();

  let capacity = $state<SprintCapacity | null>(null);
  // what is being typed for each member, by user ID
  let drafts = $state<Record<string, SprintCapacityValues>>({});
  let saving = $state('');
  // only the answer to the latest request is used
  let latest = 0;
  // which sprint's capacity is shown
  let shownSprint = '';
  // members saved or cleared, whose inputs take what the server kept
  const written = new Set<string>();

  const open = $derived(sprint.state !== 'completed');
  const canEdit = (member: SprintCapacityMember) => open && (canManage || member.user.id === $user.id);
  const anyEditable = $derived(!!capacity?.members.some(canEdit));
  const round = (value: number) => Math.round(value * 100) / 100;
  const base = '/capacity';

  const valuesOf = ({ points, hours, daysOff, allocationPercent }: SprintCapacityMember): SprintCapacityValues => ({
    points,
    hours,
    daysOff,
    allocationPercent,
  });

  // the server's values, but keeping what has been typed over the last ones, so that a reload doesn't lose it
  function draftOf(member: SprintCapacityMember, shown: SprintCapacityMember | undefined) {
    const values = valuesOf(member);
    const draft = drafts[member.user.id];
    if (!draft || !shown) {
      return values;
    }
    const before = valuesOf(shown);
    for (const key of Object.keys(values) as (keyof SprintCapacityValues)[]) {
      if (draft[key] !== before[key]) {
        values[key] = draft[key];
      }
    }
    return values;
  }

  function load(sprintId: string) {
    const request = ++latest;
    xfetch(`${projectPrefix}/sprints/${sprintId}${base}`)
      .then(res => res.json())
      .then(result => {
        if (request !== latest) {
          return;
        }
        const shown = shownSprint === sprintId ? (capacity?.members ?? []) : [];
        drafts = Object.fromEntries(
          result.data.members.map((m: SprintCapacityMember) => [
            m.user.id,
            draftOf(
              m,
              shown.find(s => s.user.id === m.user.id && !written.has(s.user.id)),
            ),
          ]),
        );
        written.clear();
        shownSprint = sprintId;
        capacity = result.data;
      })
      .catch(() => {
        notifications.danger($PL.sprintCapacityError());
      });
  }

  // reloaded when the sprint changes, such as its dates, which set the working days
  $effect(() => {
    const id = sprint.id;
    void sprint.updatedAt;
    untrack(() => load(id));
  });

  const memberPath = (userId: string) => `${projectPrefix}/sprints/${sprint.id}${base}/${userId}`;

  function save(member: SprintCapacityMember) {
    const draft = drafts[member.user.id];
    saving = member.user.id;
    xfetch(memberPath(member.user.id), {
      method: 'PUT',
      body: {
        points: Number(draft.points) || 0,
        hours: Number(draft.hours) || 0,
        daysOff: Number(draft.daysOff) || 0,
        allocationPercent: Math.round(Number(draft.allocationPercent) || 0),
      },
    })
      .then(() => {
        notifications.success($LL.sprintCapacitySaved());
        written.add(member.user.id);
        load(sprint.id);
      })
      .catch(() => notifications.danger($LL.sprintCapacitySaveError()))
      .finally(() => (saving = ''));
  }

  function clear(member: SprintCapacityMember) {
    saving = member.user.id;
    xfetch(memberPath(member.user.id), { method: 'DELETE' })
      .then(() => {
        written.add(member.user.id);
        load(sprint.id);
      })
      .catch(() => notifications.danger($LL.sprintCapacitySaveError()))
      .finally(() => (saving = ''));
  }

  const overMembers = $derived(capacity ? capacity.members.filter(m => m.over) : []);
  const over = $derived(capacity ? round(capacity.plannedPoints - capacity.points) : 0);
  const fill = $derived(
    capacity && capacity.points > 0
      ? Math.min(100, (capacity.plannedPoints / capacity.points) * 100)
      : capacity && capacity.plannedPoints > 0
        ? 100
        : 0,
  );
  const inputClass =
    'w-20 rounded bg-gray-100 px-2 py-1 text-gray-900 dark:bg-gray-700 dark:text-white focus:ring-2 focus:ring-purple-500 dark:focus:ring-purple-400 outline-none';
</script>

{#if capacity}
  <section
    class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
    aria-labelledby="sprint-capacity"
    data-testid="sprint-capacity"
  >
    <h2 id="sprint-capacity" class="mb-3 font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {$LL.sprintCapacity()}
    </h2>

    <div class="mb-3" data-testid="capacity-summary">
      <div
        class="h-3 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
        role="progressbar"
        aria-label={$LL.sprintCapacityPlanned({ planned: round(capacity.plannedPoints), capacity: round(capacity.points) })}
        aria-valuemin={0}
        aria-valuemax={Math.max(capacity.points, capacity.plannedPoints)}
        aria-valuenow={capacity.plannedPoints}
      >
        <div class="h-full {over > 0 ? 'bg-red-500' : 'bg-green-500'}" style="width: {fill}%"></div>
      </div>
      <div class="mt-1 flex flex-wrap gap-x-4 text-sm text-gray-600 dark:text-gray-400">
        <span>
          {$LL.sprintCapacityPlanned({ planned: round(capacity.plannedPoints), capacity: round(capacity.points) })}
        </span>
        <span>{$LL.sprintCapacityHoursTotal({ count: round(capacity.hours) })}</span>
        {#if capacity.averageVelocity !== null}
          <span>{$LL.sprintCapacityVelocity({ count: round(capacity.averageVelocity) })}</span>
        {/if}
        {#if capacity.workingDays > 0}
          <span>{$LL.sprintCapacityWorkingDays({ count: capacity.workingDays })}</span>
        {/if}
      </div>
      {#if over > 0}
        <p class="mt-1 font-semibold text-red-600 dark:text-red-400" role="status" data-testid="capacity-over">
          {$LL.sprintCapacityOver({ count: over })}
        </p>
      {/if}
      {#if capacity.holidays.length > 0}
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400" data-testid="capacity-holidays">
          {$PL.sprintCapacityHolidays({ list: capacity.holidays.map(h => `${h.name} (${h.date})`).join(', ') })}
        </p>
      {/if}
      {#if (capacity.ceremonyHoursPerPerson ?? 0) > 0}
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400" data-testid="capacity-ceremonies">
          {capacity.ceremoniesSubtracted
            ? $PL.sprintCapacityCeremoniesApplied({ hours: round(capacity.ceremonyHoursPerPerson ?? 0) })
            : $PL.sprintCapacityCeremoniesNotApplied({ hours: round(capacity.ceremonyHoursPerPerson ?? 0) })}
        </p>
      {/if}
      {#if overMembers.length > 0}
        <p class="mt-1 font-semibold text-red-600 dark:text-red-400" role="status" data-testid="capacity-members-over">
          {$LL.sprintCapacityMemberOver()}: {overMembers.map(m => m.user.name).join(', ')}
        </p>
      {/if}
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">
        {$LL.sprintCapacityAvailabilityNote()}
        {#if sprint.teamId}
          <a
            class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href="{appRoutes.team}/{sprint.teamId}/availability"
          >
            {$LL.sprintCapacityManageAvailability()}
          </a>
        {/if}
      </p>
      {#if capacity.workingDays === 0}
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$PL.sprintCapacityNoDates()}</p>
      {/if}
    </div>

    {#if capacity.members.length === 0}
      <p class="py-4 text-center text-gray-600 dark:text-gray-400">{$LL.sprintCapacityNoMembers()}</p>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-start">
          <thead>
            <tr class="text-sm uppercase text-gray-500 dark:text-gray-400">
              <th class="py-2 pe-3 text-start font-semibold">{$LL.sprintCapacityMember()}</th>
              <th class="px-2 text-start font-semibold">{$LL.sprintCapacityPointsLabel()}</th>
              <th class="px-2 text-start font-semibold">{$LL.sprintCapacityHours()}</th>
              <th class="px-2 text-start font-semibold">{$LL.sprintCapacityDaysOff()}</th>
              <th class="px-2 text-start font-semibold">{$LL.sprintCapacityAllocation()}</th>
              <th class="px-2 text-start font-semibold">{$LL.sprintCapacityAvailable()}</th>
              <th class="px-2 text-start font-semibold">{$LL.sprintCapacityPlannedWork()}</th>
              {#if anyEditable}<th class="ps-2"><span class="sr-only">{$LL.actions()}</span></th>{/if}
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
            {#each capacity.members as member (member.user.id)}
              {@const draft = drafts[member.user.id]}
              <tr data-testid="capacity-member-{member.user.id}">
                <td class="py-2 pe-3">
                  <span class="flex items-center gap-2">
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
                {#if canEdit(member) && draft}
                  {@const label = (name: string) => `${name}: ${member.user.name}`}
                  <td class="px-2">
                    <input
                      type="number"
                      min="0"
                      step="0.5"
                      class={inputClass}
                      aria-label={label($LL.sprintCapacityPointsLabel())}
                      bind:value={draft.points}
                    />
                  </td>
                  <td class="px-2">
                    <input
                      type="number"
                      min="0"
                      step="0.5"
                      class={inputClass}
                      aria-label={label($LL.sprintCapacityHours())}
                      bind:value={draft.hours}
                    />
                  </td>
                  <td class="px-2">
                    <input
                      type="number"
                      min="0"
                      step="0.5"
                      class={inputClass}
                      aria-label={label($LL.sprintCapacityDaysOff())}
                      bind:value={draft.daysOff}
                    />
                  </td>
                  <td class="px-2">
                    <input
                      type="number"
                      min="0"
                      max="100"
                      step="5"
                      class={inputClass}
                      aria-label={label($LL.sprintCapacityAllocation())}
                      bind:value={draft.allocationPercent}
                    />
                  </td>
                {:else}
                  <td class="px-2">{member.set ? member.points : '–'}</td>
                  <td class="px-2">{member.set ? member.hours : '–'}</td>
                  <td class="px-2">{member.set ? member.daysOff : '–'}</td>
                  <td class="px-2">{member.set ? `${member.allocationPercent}%` : '–'}</td>
                {/if}
                <td class="px-2 text-sm" data-testid="capacity-available-{member.user.id}">
                  {#if member.set}
                    {$LL.sprintCapacityAvailableValue({
                      points: round(member.effectivePoints),
                      hours: round(member.effectiveHours),
                    })}
                    {#if capacity.workingDays > 0}
                      <span class="block text-xs text-gray-500 dark:text-gray-400">
                        {$LL.sprintCapacityDaysAvailable({
                          available: member.availableDays,
                          total: capacity.workingDays,
                        })}
                      </span>
                    {/if}
                  {:else}
                    <span class="text-gray-500 dark:text-gray-400">{$LL.sprintCapacityNotSet()}</span>
                  {/if}
                </td>
                <td class="px-2 text-sm" data-testid="capacity-planned-{member.user.id}">
                  <span class={member.over ? 'font-semibold text-red-600 dark:text-red-400' : ''}>
                    {$LL.sprintCapacityPlannedValue({
                      points: round(member.plannedPoints),
                      hours: round(member.plannedHours),
                    })}
                  </span>
                  {#if member.over}
                    <span
                      class="ms-1 rounded bg-red-100 px-1.5 py-0.5 text-xs font-semibold uppercase text-red-700 dark:bg-red-900 dark:text-red-200"
                      data-testid="capacity-member-over-{member.user.id}"
                    >
                      {$LL.sprintCapacityMemberOver()}
                    </span>
                  {/if}
                </td>
                {#if canEdit(member)}
                  <td class="ps-2">
                    <span class="flex gap-2">
                      <SolidButton
                        color="blue"
                        disabled={saving === member.user.id}
                        onClick={() => save(member)}
                        testid="capacity-save-{member.user.id}"
                      >
                        {$LL.save()}
                      </SolidButton>
                      {#if member.set}
                        <HollowButton
                          color="red"
                          disabled={saving === member.user.id}
                          onClick={() => clear(member)}
                          testid="capacity-clear-{member.user.id}"
                        >
                          {$LL.sprintCapacityClear()}
                        </HollowButton>
                      {/if}
                    </span>
                  </td>
                {:else if anyEditable}
                  <td></td>
                {/if}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>
{/if}
