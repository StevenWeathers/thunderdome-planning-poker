  <h3 class="text-xl font-semibold font-rajdhani uppercase mb-4 dark:text-white text-start">{$LL.retroFollowThrough()}</h3>
<script lang="ts">
  import { onMount } from 'svelte';
  import { CalendarDays, Hourglass } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import DisabledBadge from '../global/DisabledBadge.svelte';
  import { shortDate } from '../report/figures';
  import { formatDueDate } from './actionDueDate';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { RetroFollowThrough } from '../../types/retro';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    // the team's API path, such as /api/teams/{id}
    teamPrefix: string;
    // whether actions made into work items can be counted by the work item's status
    workItems?: boolean;
  }

  let { xfetch, notifications, teamPrefix, workItems = false }: Props = $props();

  let report = $state<RetroFollowThrough | null>(null);
  let assigneeId = $state('');
  let retroId = $state('');
  let countWorkItems = $state(false);
  let loaded = $state(false);

  const load = () => {
    const params = new URLSearchParams();
    if (assigneeId) params.set('assigneeId', assigneeId);
    if (retroId) params.set('retroId', retroId);
    if (countWorkItems) params.set('workItems', 'true');
    xfetch(`${teamPrefix}/retro-follow-through?${params.toString()}`)
      .then(response => response.json())
      .then(result => {
        report = Array.isArray(result.data?.retros) && Array.isArray(result.data?.open) ? result.data : null;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.retroFollowThroughError());
      });
  };

  onMount(load);

  const rate = (completed: number, created: number) => (created ? Math.round((completed / created) * 100) : null);
  const overall = $derived(report ? rate(report.summary.completed, report.summary.created) : null);

  const selectClasses =
    'bg-gray-100 dark:bg-gray-900 border-2 border-gray-300 dark:border-gray-700 rounded py-1 px-2 text-sm dark:text-white focus:outline-none focus:border-indigo-500';
</script>

{#if loaded && report && (report.retros.length > 0 || report.summary.open > 0)}
  <div class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4 text-start dark:text-white" data-testid="retro-follow-through">
    <div class="grid grid-cols-2 md:grid-cols-5 gap-3 mb-4" data-testid="follow-through-summary">
      {#each [
        { key: 'created', label: $LL.retroFollowThroughCreated(), value: report.summary.created, tone: '' },
        { key: 'completed', label: $LL.retroFollowThroughCompleted(), value: overall === null ? `${report.summary.completed}` : `${report.summary.completed} (${overall}%)`, tone: 'text-green-600 dark:text-green-400' },
        { key: 'open', label: $LL.retroFollowThroughOpen(), value: report.summary.open, tone: '' },
        { key: 'carried', label: $LL.retroFollowThroughCarriedOver(), value: report.summary.carriedOver, tone: 'text-yellow-600 dark:text-yellow-400' },
        { key: 'overdue', label: $LL.retroFollowThroughOverdue(), value: report.summary.overdue, tone: 'text-red-600 dark:text-red-400' },
      ] as tile (tile.key)}
        <div class="rounded bg-gray-50 dark:bg-gray-700/40 p-3" data-testid="follow-through-{tile.key}">
          <div class="text-sm text-gray-600 dark:text-gray-400">{tile.label}</div>
          <div class="text-2xl font-semibold font-rajdhani {tile.tone}">{tile.value}</div>
        </div>
      {/each}
    </div>

    {#if workItems}
      <label class="mb-4 flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          class="rounded"
          checked={countWorkItems}
          onchange={e => { countWorkItems = e.currentTarget.checked; load(); }}
          data-testid="follow-through-work-items"
        />
        {$LL.retroFollowThroughWorkItems()}
      </label>
    {/if}

    {#if report.retros.length > 0}
      <h4 class="font-semibold mb-2">{$LL.retroFollowThroughByRetro()}</h4>
      <div class="overflow-x-auto mb-6">
        <table class="w-full text-sm" data-testid="follow-through-retros">
          <thead>
            <tr class="text-start text-gray-600 dark:text-gray-400">
              <th class="text-start py-1 pe-2 font-medium">{$LL.retro()}</th>
              <th class="text-end px-2 font-medium">{$LL.retroFollowThroughCreated()}</th>
              <th class="text-end px-2 font-medium">{$LL.retroFollowThroughCompleted()}</th>
              <th class="px-2 font-medium w-40">{$LL.retroFollowThroughRate()}</th>
              <th class="text-end px-2 font-medium">{$LL.retroFollowThroughCarriedOver()}</th>
              <th class="text-end ps-2 font-medium">{$LL.retroFollowThroughOverdue()}</th>
            </tr>
          </thead>
          <tbody>
            {#each report.retros as point (point.retroId)}
              {@const pct = rate(point.completed, point.created)}
              <tr class="border-t border-gray-200 dark:border-gray-700" data-testid="follow-through-retro">
                <td class="py-1 pe-2">
                  <span class="font-medium">{point.name}</span>
                  <span class="text-gray-600 dark:text-gray-400">{shortDate(point.date)}</span>
                </td>
                <td class="text-end px-2">{point.created}</td>
                <td class="text-end px-2">{point.completed}</td>
                <td class="px-2">
                  {#if pct === null}
                    <span class="text-gray-500">–</span>
                  {:else}
                    <div class="flex items-center gap-2">
                      <div class="flex-grow h-2 rounded bg-gray-200 dark:bg-gray-700" aria-hidden="true">
                        <div class="h-2 rounded bg-green-600 dark:bg-green-400" style="width: {pct}%"></div>
                      </div>
                      <span class="w-10 text-end" data-testid="follow-through-rate">{pct}%</span>
                    </div>
                  {/if}
                </td>
                <td class="text-end px-2">{point.carriedOver}</td>
                <td class="text-end ps-2 {point.overdue ? 'font-semibold text-red-600 dark:text-red-400' : ''}">
                  {point.overdue}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}

    <div class="flex flex-wrap items-center gap-2 mb-2">
      <h4 class="font-semibold flex-grow">{$LL.retroFollowThroughOpenActions()}</h4>
      <select
        class={selectClasses}
        aria-label={$LL.retroFollowThroughFilterAssignee()}
        value={assigneeId}
        onchange={e => { assigneeId = e.currentTarget.value; load(); }}
        data-testid="follow-through-assignee"
      >
        <option value="">{$LL.retroFollowThroughAllAssignees()}</option>
        {#each report.people as person (person.id)}
          <option value={person.id}>{person.name}</option>
        {/each}
      </select>
      <select
        class={selectClasses}
        aria-label={$LL.retroFollowThroughFilterRetro()}
        value={retroId}
        onchange={e => { retroId = e.currentTarget.value; load(); }}
        data-testid="follow-through-retro-filter"
      >
        <option value="">{$LL.retroFollowThroughAllRetros()}</option>
        {#each report.openRetros as openRetro (openRetro.id)}
          <option value={openRetro.id}>{openRetro.name}</option>
        {/each}
      </select>
    </div>
    {#if report.open.length === 0}
      <p class="text-gray-600 dark:text-gray-400" data-testid="follow-through-none">{$LL.retroFollowThroughNoOpen()}</p>
    {:else}
      <ul class="flex flex-col gap-2" data-testid="follow-through-open-list">
        {#each report.open as action (action.id)}
          <li class="p-3 rounded bg-gray-50 dark:bg-gray-700/40" data-testid="follow-through-action">
            <div class="flex items-start gap-2">
              <div class="flex-grow min-w-0">
                <span class="whitespace-pre-wrap break-words">{action.content}</span>
                <div class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
                  <span>{action.retroName}</span>
                  <span class="inline-flex items-center gap-1" data-testid="follow-through-age">
                    <Hourglass class="w-4 h-4" aria-hidden="true" />
                    {$LL.retroFollowThroughAge({ days: action.ageDays })}
                  </span>
                  {#if action.dueDate}
                    <span
                      class="inline-flex items-center gap-1 {action.overdue ? 'font-semibold text-red-600 dark:text-red-400' : ''}"
                      data-testid="follow-through-due"
                    >
                      <CalendarDays class="w-4 h-4" aria-hidden="true" />
                      {$LL.retroActionDueOn({ date: formatDueDate(action.dueDate) })}
                      {#if action.overdue}
                        <span class="uppercase tracking-wide">{$LL.retroActionOverdue()}</span>
                      {/if}
                    </span>
                  {/if}
                  {#if action.carriedOver}
                    <span class="text-yellow-700 dark:text-yellow-400">{$LL.retroFollowThroughCarriedOver()}</span>
                  {/if}
                </div>
              </div>
              <div class="flex-shrink-0 flex items-center gap-1" data-testid="follow-through-assignees">
                {#each action.assignees as assignee (assignee.id)}
                  <UserAvatar
                    warriorId={assignee.id}
                    gravatarHash={assignee.gravatarHash}
                    avatar={assignee.avatar}
                    userName={assignee.name}
                    width={24}
                  />
                  {#if assignee.disabled}
                    <span class="sr-only">{assignee.name}</span>
                    <DisabledBadge />
                  {/if}
                {:else}
                  <span class="text-sm text-gray-500">{$LL.retroFollowThroughUnassigned()}</span>
                {/each}
              </div>
            </div>
          </li>
        {/each}
      </ul>
      {#if report.open.length < report.openTotal}
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
          {$LL.retroFollowThroughShowing({ shown: report.open.length, total: report.openTotal })}
        </p>
      {/if}
    {/if}
  </div>
{/if}
