<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import ProgressBar from '../workitem/ProgressBar.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { formatReleaseDate } from '../release/releases';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import type { Sprint } from '../../types/sprint';

  interface Props {
    /** the sprint the board is showing */
    sprint: Sprint;
    onComplete: () => void;
  }

  let { sprint, onComplete }: Props = $props();

  const viewOnly = useViewOnly();

  // whole days from today to the end date, negative once it has passed
  const daysLeft = $derived.by(() => {
    if (!sprint.endDate) {
      return null;
    }
    const now = new Date();
    const today = Date.UTC(now.getFullYear(), now.getMonth(), now.getDate());

    return Math.round((Date.parse(sprint.endDate) - today) / 86400000);
  });
</script>

<section
  class="mb-4 rounded-lg bg-white p-4 text-gray-800 shadow dark:bg-gray-800 dark:text-gray-200"
  aria-label={sprint.name}
  data-testid="board-sprint"
>
  <div class="mb-2 flex flex-wrap items-start justify-between gap-3">
    <div class="min-w-0">
      <h2 class="break-words font-rajdhani text-2xl font-semibold uppercase dark:text-white">
        <a class="hover:underline" href="{appRoutes.projects}/{sprint.projectId}/sprints/{sprint.id}">{sprint.name}</a>
      </h2>
      <div class="flex flex-wrap gap-x-3 text-sm text-gray-600 dark:text-gray-400">
        <span class="font-semibold">{sprint.state === 'active' ? $LL.sprintActive() : $LL.sprintPlanned()}</span>
        {#if sprint.endDate}
          <span>{$LL.workItemEndDate()}: {formatReleaseDate(sprint.endDate)}</span>
        {/if}
        {#if sprint.state === 'active' && daysLeft !== null}
          {#if daysLeft > 0}
            <span>{$LL.sprintDaysLeft({ count: daysLeft })}</span>
          {:else if daysLeft === 0}
            <span class="font-semibold text-amber-700 dark:text-amber-300">{$LL.sprintEndsToday()}</span>
          {:else}
            <span class="font-semibold text-red-700 dark:text-red-300">
              {$LL.sprintDaysOverdue({ count: -daysLeft })}
            </span>
          {/if}
        {/if}
      </div>
    </div>
    {#if sprint.state === 'active' && !viewOnly()}
      <SolidButton onClick={onComplete} testid="sprint-complete">{$PL.sprintComplete()}</SolidButton>
    {/if}
  </div>
  {#if sprint.goal}
    <p class="mb-2 whitespace-pre-wrap break-words">{sprint.goal}</p>
  {/if}
  <ProgressBar progress={sprint.progress} />
</section>
