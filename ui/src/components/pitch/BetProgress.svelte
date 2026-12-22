<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import { today } from '../sprint/cooldown';
  import { timeLeft } from './appetite';
  import LL from '../../i18n/i18n-svelte';

  import type { ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    /** a pitch that is bet on */
    pitch: WorkItem;
    scopes: WorkItem[];
    lookups: ItemLookups;
    /** how long its appetite is, 0 when none is chosen */
    weeks: number;
    /** the last day of the sprint it is bet in, empty when not set */
    sprintEnd: string;
    readOnly?: boolean;
    /** marks the pitch done, in the status given */
    onDone: (statusId: string) => void;
  }

  let { pitch, scopes, lookups, weeks, sprintEnd, readOnly = false, onDone }: Props = $props();

  const statusOf = (item: WorkItem) => lookups.statuses.find(status => status.id === item.statusId);
  const isDone = (item: WorkItem) => statusOf(item)?.category === 'done';

  const left = $derived(weeks ? timeLeft(pitch.pitch?.startedAt, weeks, sprintEnd, today()) : null);
  // the status that means the pitch was delivered
  const doneStatus = $derived(
    lookups.statuses.find(status => status.category === 'done' && !status.notDelivered && !status.hidden),
  );
  const mustHaves = $derived(scopes.filter(scope => !scope.niceToHave && !statusOf(scope)?.notDelivered));
  const offerDone = $derived(
    !readOnly && !!doneStatus && !isDone(pitch) && mustHaves.length > 0 && mustHaves.every(isDone),
  );
</script>

<div class="space-y-3 rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="bet-progress">
  <p
    class={left && left.daysLeft < 0 && !isDone(pitch)
      ? 'font-semibold text-red-700 dark:text-red-400'
      : 'text-gray-900 dark:text-white'}
    data-testid="bet-time-left"
  >
    {#if !left}
      {$LL.betNotStarted()}
    {:else if left.daysLeft < 0}
      {$LL.betOver({ days: -left.daysLeft })}
    {:else}
      {$LL.betDaysLeft({ days: left.daysLeft })}
    {/if}
    {#if left}
      <span class="ms-2 text-sm font-normal text-gray-500 dark:text-gray-400">
        {$LL.betDue({ date: new Date(left.due).toLocaleDateString(undefined, { timeZone: 'UTC' }) })}
      </span>
    {/if}
  </p>
  {#if offerDone}
    <div class="flex flex-wrap items-center gap-3" data-testid="bet-done-offer">
      <span class="text-gray-700 dark:text-gray-300">{$LL.betMustHavesDone()}</span>
      <SolidButton onClick={() => onDone(doneStatus!.id)} testid="bet-mark-done">{$LL.betMarkDone()}</SolidButton>
    </div>
  {/if}
</div>
