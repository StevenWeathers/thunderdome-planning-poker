<script lang="ts">
  import { Clock, EyeOff, Lock, Navigation, Vote } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { useWorkshop } from './workshop.svelte';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    sendSocketEvent: (type: string, value: string) => void;
    notifications: NotificationService;
  }

  let { sendSocketEvent, notifications }: Props = $props();

  const workshop = useWorkshop();

  // the countdown is read off the clock, which only needs to move while there is one
  $effect(() => {
    if (workshop.timerEndsAt === null) {
      return;
    }
    workshop.now = Date.now();
    const timer = setInterval(() => (workshop.now = Date.now()), 250);

    return () => clearInterval(timer);
  });

  // says so once, when a countdown that was running ends
  let wasRunning = false;
  $effect(() => {
    const left = workshop.remaining;
    if (left === 0 && wasRunning) {
      notifications.warning($LL.storyboardTimerEnded());
    }
    wasRunning = left !== null && left > 0;
  });

  const clock = (seconds: number) =>
    `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;

  const active = $derived(
    workshop.remaining !== null ||
      workshop.editingPaused ||
      workshop.brainstorm ||
      workshop.hiddenCount > 0 ||
      workshop.dotState !== 'off' ||
      (!workshop.isFacilitator && workshop.facilitatorSharing),
  );

  const chip = 'inline-flex items-center gap-1.5 rounded-lg px-3 py-1 text-sm font-semibold';
  const button =
    'rounded border border-current px-2 py-0.5 text-sm font-semibold hover:bg-white/60 dark:hover:bg-black/30 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500';
</script>

{#if active}
  <section
    class="flex flex-wrap items-center gap-2 border-b border-gray-200 px-6 py-2 dark:border-gray-700"
    aria-label={$LL.storyboardWorkshop()}
    data-testid="workshop-banner"
  >
    {#if workshop.remaining !== null}
      <span
        class="{chip} {workshop.remaining === 0
          ? 'bg-red-200 text-red-900 dark:bg-red-800 dark:text-red-100'
          : workshop.remaining <= 10
            ? 'bg-yellow-200 text-yellow-900 dark:bg-yellow-700 dark:text-yellow-50'
            : 'bg-blue-100 text-blue-900 dark:bg-blue-900 dark:text-blue-100'}"
        data-testid="workshop-timer"
        data-remaining={workshop.remaining}
        role="timer"
        aria-label={$LL.storyboardTimerRemaining({ time: clock(workshop.remaining) })}
      >
        <Clock class="h-4 w-4" aria-hidden="true" />
        <span class="tabular-nums" aria-hidden="true">{clock(workshop.remaining)}</span>
        {#if workshop.isFacilitator}
          <button type="button" class={button} onclick={() => sendSocketEvent('stop_timer', '')} data-testid="workshop-timer-stop">
            {$LL.storyboardTimerStop()}
          </button>
        {/if}
      </span>
    {/if}

    {#if workshop.editingPaused}
      <span
        class="{chip} bg-yellow-100 text-yellow-900 dark:bg-yellow-900 dark:text-yellow-100"
        role="status"
        data-testid="workshop-paused"
      >
        <Lock class="h-4 w-4" aria-hidden="true" />
        {workshop.isFacilitator ? $LL.storyboardEditingPausedFacilitator() : $LL.storyboardEditingPaused()}
        {#if workshop.isFacilitator}
          <button
            type="button"
            class={button}
            onclick={() => sendSocketEvent('set_editing_paused', JSON.stringify({ paused: false }))}
            data-testid="workshop-resume"
          >
            {$LL.storyboardResumeEditing()}
          </button>
        {/if}
      </span>
    {/if}

    {#if workshop.brainstorm || workshop.hiddenCount > 0}
      <span
        class="{chip} bg-purple-100 text-purple-900 dark:bg-purple-900 dark:text-purple-100"
        role="status"
        data-testid="workshop-brainstorm"
      >
        <EyeOff class="h-4 w-4" aria-hidden="true" />
        {workshop.brainstorm ? $LL.storyboardBrainstormActive() : $LL.storyboardBrainstormHidden({ count: workshop.hiddenCount })}
        {#if workshop.isFacilitator && workshop.hiddenCount > 0}
          <button type="button" class={button} onclick={() => sendSocketEvent('reveal_stories', '')} data-testid="workshop-reveal-stories">
            {$LL.storyboardRevealStories({ count: workshop.hiddenCount })}
          </button>
        {/if}
      </span>
    {/if}

    {#if workshop.dotState !== 'off'}
      <span
        class="{chip} bg-green-100 text-green-900 dark:bg-green-900 dark:text-green-100"
        role="status"
        data-testid="workshop-dots"
      >
        <Vote class="h-4 w-4" aria-hidden="true" />
        {#if workshop.dotState === 'voting'}
          <span data-testid="workshop-dots-left">{$LL.storyboardDotsLeft({ left: workshop.dotsLeft, total: workshop.dotsPerUser })}</span>
          {#if workshop.isFacilitator}
            <button type="button" class={button} onclick={() => sendSocketEvent('reveal_dots', '')} data-testid="workshop-reveal-dots">
              {$LL.storyboardDotVotingReveal()}
            </button>
          {/if}
        {:else}
          {$LL.storyboardDotVotingRevealed()}
          <label class="inline-flex items-center gap-1 font-normal">
            <input
              type="checkbox"
              checked={workshop.sortByVotes}
              onchange={event => (workshop.sortByVotes = (event.target as HTMLInputElement).checked)}
              data-testid="workshop-sort-votes"
            />
            {$LL.storyboardSortByVotes()}
          </label>
          {#if workshop.isFacilitator}
            <button type="button" class={button} onclick={() => sendSocketEvent('end_dot_voting', '')} data-testid="workshop-end-dots">
              {$LL.storyboardDotVotingEndShort()}
            </button>
          {/if}
        {/if}
      </span>
    {/if}

    {#if !workshop.isFacilitator && workshop.facilitatorSharing}
      <label
        class="{chip} cursor-pointer bg-indigo-100 text-indigo-900 dark:bg-indigo-900 dark:text-indigo-100"
        data-testid="workshop-follow"
      >
        <Navigation class="h-4 w-4" aria-hidden="true" />
        <input
          type="checkbox"
          checked={workshop.following}
          onchange={event => workshop.setFollowing((event.target as HTMLInputElement).checked)}
          data-testid="workshop-follow-toggle"
        />
        {$LL.storyboardFollowFacilitator()}
      </label>
    {/if}
  </section>
{/if}
