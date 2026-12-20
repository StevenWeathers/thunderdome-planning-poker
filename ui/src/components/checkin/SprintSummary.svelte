<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronDown, ChevronUp } from '@lucide/svelte';

  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { TeamSprintSummary } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    teamPrefix: string;
    userId: string;
    /** YYYY-MM-DD, which days left are counted from */
    today: string;
  }

  let { xfetch, teamPrefix, userId, today }: Props = $props();

  let summaries = $state<TeamSprintSummary[]>([]);
  // kept for the person in this browser
  const collapsedKey = $derived(`checkinSprintCollapsed:${userId}`);
  let collapsed = $state(false);

  function toggle() {
    collapsed = !collapsed;
    localStorage.setItem(collapsedKey, String(collapsed));
  }

  onMount(() => {
    collapsed = localStorage.getItem(collapsedKey) === 'true';
    xfetch(`${teamPrefix}/sprint-summary`)
      .then(res => res.json())
      .then(result => {
        summaries = Array.isArray(result.data) ? result.data : [];
      })
      // the check-ins don't depend on it, so it failing only leaves it out
      .catch(() => {});
  });

  function daysLeft(endDate: string): string {
    const days = Math.round((Date.parse(endDate) - Date.parse(today)) / 86_400_000);
    if (days === 0) {
      return $LL.sprintSummaryEndsToday();
    }
    return days > 0 ? $LL.sprintSummaryDaysLeft({ days }) : $LL.sprintSummaryDaysOver({ days: -days });
  }

  // by points where the sprint has them, otherwise by items
  function progress({ progress }: TeamSprintSummary['sprint']) {
    const byPoints = progress.points > 0;
    const done = byPoints ? progress.donePoints : progress.done;
    const total = byPoints ? progress.points : progress.toDo + progress.inProgress + progress.done;

    return {
      percent: total > 0 ? Math.round((100 * done) / total) : 0,
      text: byPoints
        ? $LL.sprintSummaryPoints({ done, total })
        : $LL.sprintSummaryItems({ done, total }),
    };
  }

  const badge = 'whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-semibold';
</script>

{#if summaries.length > 0}
  <section class="my-4 space-y-3" aria-label={$LL.sprintSummary()} data-testid="sprint-summary">
    <button
      type="button"
      class="flex items-center gap-2 font-rajdhani text-xl font-semibold uppercase dark:text-white"
      aria-expanded={!collapsed}
      data-testid="sprint-summary-toggle"
      onclick={toggle}
    >
      {#if collapsed}
        <ChevronDown class="h-5 w-5" aria-hidden="true" />
      {:else}
        <ChevronUp class="h-5 w-5" aria-hidden="true" />
      {/if}
      {$LL.sprintSummary()}
    </button>

    {#if !collapsed}
      {#each summaries as { projectName, sprint, items } (sprint.id)}
        {@const done = progress(sprint)}
        <div class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="sprint-summary-sprint">
          <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <a
              class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
              href="{appRoutes.projects}/{sprint.projectId}/sprints/{sprint.id}"
              dir="auto">{sprint.name}</a
            >
            <span class="text-sm text-slate-600 dark:text-slate-400" dir="auto">{projectName}</span>
            {#if sprint.endDate}
              <span class="text-sm font-semibold text-slate-700 dark:text-slate-300 sm:ms-auto">
                {daysLeft(sprint.endDate)}
              </span>
            {/if}
          </div>

          {#if sprint.goal}
            <p class="mt-1 whitespace-pre-line text-slate-800 dark:text-slate-200" dir="auto">{sprint.goal}</p>
          {/if}

          <div class="mt-2 flex items-center gap-3">
            <div
              class="h-2 grow overflow-hidden rounded-full bg-slate-200 dark:bg-gray-700"
              role="progressbar"
              aria-label={$LL.sprintSummaryProgress()}
              aria-valuemin="0"
              aria-valuemax="100"
              aria-valuenow={done.percent}
            >
              <div class="h-full bg-emerald-500" style="width: {done.percent}%"></div>
            </div>
            <span class="text-sm text-slate-600 dark:text-slate-400">{done.text}</span>
          </div>

          {#if items.length > 0}
            <h3 class="mt-3 text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
              {$LL.sprintSummaryAttention({ count: items.length })}
            </h3>
            <ul class="mt-1 max-h-60 divide-y divide-slate-200 overflow-y-auto dark:divide-gray-700">
              {#each items as entry (entry.item.id)}
                <li class="flex flex-wrap items-center gap-2 py-1.5">
                  <a
                    class="text-slate-800 hover:underline dark:text-slate-200"
                    href="{appRoutes.projects}/{entry.item.projectId}/items/{entry.item.id}"
                  >
                    <span class="font-mono text-xs font-semibold text-blue-600 dark:text-sky-400">
                      {entry.item.itemKey}
                    </span>
                    <span dir="auto">{entry.item.title}</span>
                  </a>
                  {#if entry.blocked}
                    <span class="{badge} bg-red-50 text-red-700 dark:bg-red-900/20 dark:text-red-300">
                      {$LL.blocked()}
                    </span>
                  {/if}
                  {#if entry.flagged}
                    <span class="{badge} bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-200">
                      {$LL.sprintSummaryFlagged()}
                    </span>
                  {/if}
                  {#if entry.staleDays > 0}
                    <span class="{badge} bg-slate-100 text-slate-700 dark:bg-gray-700 dark:text-slate-200">
                      {$LL.sprintSummaryStale({ days: entry.staleDays })}
                    </span>
                  {/if}
                  {#if entry.flagReason}
                    <span class="w-full text-sm text-slate-600 dark:text-slate-400" dir="auto">{entry.flagReason}</span>
                  {/if}
                </li>
              {/each}
            </ul>
          {/if}
        </div>
      {/each}
    {/if}
  </section>
{/if}
