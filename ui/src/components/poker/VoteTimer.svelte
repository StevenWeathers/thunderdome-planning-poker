<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { addTimeLeadZero, timeUnitsBetween } from '../../dateUtils';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    currentStoryId?: string;
    votingLocked?: boolean;
    voteStartTime?: Date;
    // 0 counts how long voting has been open, otherwise counts down from the limit
    timeLimitSec?: number;
    extensionSec?: number;
    onWarning?: () => void;
    onEnded?: () => void;
    // when provided, buttons to add more time are shown
    onExtend?: (seconds: number) => void;
  }

  let {
    currentStoryId = '',
    votingLocked = true,
    voteStartTime = new Date(),
    timeLimitSec = 0,
    extensionSec = 0,
    onWarning,
    onEnded,
    onExtend,
  }: Props = $props();

  let currentTime: Date = $state(new Date());

  let isVoting = $derived(currentStoryId !== '' && votingLocked === false);
  let isTimed = $derived(isVoting && timeLimitSec > 0);
  let voteDuration = $derived(isVoting && !isTimed ? timeUnitsBetween(voteStartTime, currentTime) : {});

  let allowedSec = $derived(timeLimitSec + extensionSec);
  // capped so a clock behind the server doesn't show more time than voting was given
  let remaining = $derived(
    Math.min(
      allowedSec,
      Math.max(0, Math.round((voteStartTime.getTime() + allowedSec * 1000 - currentTime.getTime()) / 1000)),
    ),
  );
  // short limits would otherwise start out in the warning
  let warningSec = $derived(timeLimitSec > 30 ? 30 : Math.floor(timeLimitSec / 2));
  let status = $derived(
    !isTimed ? 'idle' : remaining === 0 ? 'ended' : remaining <= warningSec ? 'warning' : 'running',
  );

  $effect(() => {
    // callbacks fire once each time the status is entered, including after time is added
    const current = status;
    untrack(() => {
      if (current === 'warning') {
        onWarning?.();
      } else if (current === 'ended') {
        onEnded?.();
      }
    });
  });

  onMount(() => {
    const voteCounter = setInterval(() => {
      currentTime = new Date();
    }, 1000);

    return () => {
      clearInterval(voteCounter);
    };
  });
</script>

<div
  class="font-semibold text-3xl md:text-4xl {status === 'ended'
    ? 'text-red-600 dark:text-red-400'
    : status === 'warning'
      ? 'text-amber-700 dark:text-amber-400'
      : 'text-gray-700 dark:text-gray-300'}"
  data-testid="vote-timer"
  data-status={status}
>
  {#if isTimed}
    {addTimeLeadZero(Math.floor(remaining / 60))}:{addTimeLeadZero(remaining % 60)}
  {:else if voteDuration.seconds !== undefined}
    {#if voteDuration.hours !== 0}
      {addTimeLeadZero(voteDuration.hours)}:
    {/if}
    {addTimeLeadZero(voteDuration.minutes)}:{addTimeLeadZero(voteDuration.seconds)}
  {/if}
</div>
{#if isTimed}
  <!-- shown to everyone, including those who turned game notifications off -->
  <div
    class="font-semibold text-lg {status === 'ended'
      ? 'text-red-600 dark:text-red-400'
      : 'text-amber-700 dark:text-amber-400'}"
    role="status"
  >
    {#if status === 'ended'}
      {$LL.phaseTimerUp()}
    {:else if status === 'warning'}
      {$LL.phaseTimerAlmostUp()}
    {/if}
  </div>
  {#if onExtend}
    <div class="mt-1 flex flex-wrap gap-2 justify-center md:justify-end">
      <HollowButton
        color="blue"
        onClick={() => onExtend(30)}
        testid="vote-timer-add-30"
        options={{ 'aria-label': $LL.voteTimerAddSecondsLabel({ seconds: 30 }) }}
      >
        {$LL.voteTimerAddSeconds({ seconds: 30 })}
      </HollowButton>
      <HollowButton
        color="blue"
        onClick={() => onExtend(60)}
        testid="vote-timer-add-60"
        options={{ 'aria-label': $LL.phaseTimerAddMinutesLabel({ minutes: 1 }) }}
      >
        {$LL.phaseTimerAddMinutes({ minutes: 1 })}
      </HollowButton>
    </div>
  {/if}
{/if}
