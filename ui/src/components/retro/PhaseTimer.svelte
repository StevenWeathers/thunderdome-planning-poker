<script lang="ts">
  import { onDestroy, untrack } from 'svelte';
  import { addMinutesToDate } from '../../dateUtils';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    retroId?: string;
    timeLimitMin?: number;
    timeStart?: Date;
    onWarning?: () => void;
    onEnded?: () => void;
    // when provided, buttons to add more time are shown
    onExtend?: (minutes: number) => void;
  }

  let props: Props = $props();

  const defaultTimeStart = new Date();
  const extensionOptions = [1, 5];

  let phaseEndTime: Date = $derived.by(() =>
    addMinutesToDate(props.timeStart ?? defaultTimeStart, props.timeLimitMin ?? 0),
  );
  let now: Date = $state(new Date());

  let count = $derived(Math.max(0, Math.round((phaseEndTime.getTime() - now.getTime()) / 1000)));
  let m = $derived(Math.floor(count / 60));
  let s = $derived(count % 60);

  // a one minute timer would otherwise start out in the warning
  let warningSeconds = $derived((props.timeLimitMin ?? 0) > 1 ? 60 : 30);
  let status = $derived(count === 0 ? 'ended' : count <= warningSeconds ? 'warning' : 'running');

  function updateTimer() {
    now = new Date();
  }

  let interval = setInterval(updateTimer, 1000);
  $effect(() => {
    // callbacks fire once each time the status is entered, including after time is added
    const current = status;
    untrack(() => {
      if (current === 'warning') {
        props.onWarning?.();
      } else if (current === 'ended') {
        props.onEnded?.();
      }
    });
  });

  function padValue(value: number, length = 2, char = '0') {
    const { length: currentLength } = value.toString();
    if (currentLength >= length) return value.toString();
    return `${char.repeat(length - currentLength)}${value}`;
  }

  onDestroy(() => {
    clearInterval(interval);
  });
</script>

<div class="inline-flex flex-wrap items-center gap-2 me-2 align-middle">
  <div
    class="font-semibold md:text-lg {status === 'ended'
      ? 'text-red-600 dark:text-red-400'
      : status === 'warning'
        ? 'text-amber-700 dark:text-amber-400'
        : 'dark:text-gray-200'}"
    data-testid="phase-timer"
    data-status={status}
  >
    {#each Object.entries({ m, s }) as [key, value]}
      <span class="me-2">{padValue(value)}{key}</span>
    {/each}
    {#if status === 'ended'}
      <span>{$LL.phaseTimerUp()}</span>
    {:else if status === 'warning'}
      <span>{$LL.phaseTimerAlmostUp()}</span>
    {/if}
  </div>
  {#if props.onExtend}
    {#each extensionOptions as minutes}
      <HollowButton
        color="blue"
        onClick={() => props.onExtend?.(minutes)}
        testid="phase-timer-add-{minutes}"
        options={{ 'aria-label': $LL.phaseTimerAddMinutesLabel({ minutes }) }}
      >
        {$LL.phaseTimerAddMinutes({ minutes })}
      </HollowButton>
    {/each}
  {/if}
</div>
