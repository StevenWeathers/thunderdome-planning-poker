<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { User } from '@lucide/svelte';

  interface Props {
    point?: string;
    active?: boolean;
    isLocked?: boolean;
    results?: { count: number; voters: string[] };
    hideVoterIdentity?: boolean;
    // roving tabindex, the group makes one card the tab stop
    tabindex?: number;
    onVote?: (point: string) => void;
    onRetract?: () => void;
    onKeydown?: (event: KeyboardEvent) => void;
    element?: HTMLButtonElement;
  }

  let {
    point = '1',
    active = false,
    isLocked = true,
    results = {
      count: 0,
      voters: [],
    },
    hideVoterIdentity = false,
    tabindex = 0,
    onVote,
    onRetract,
    onKeydown,
    element = $bindable(),
  }: Props = $props();

  let showVoters = $state(false);

  let activeColor = $derived(
    active
      ? 'border-green-500 bg-green-100 text-green-600 dark:border-lime-500 dark:bg-lime-100 dark:text-lime-700 ring-2 ring-green-500 dark:ring-lime-500'
      : 'border-gray-300 bg-white dark:bg-gray-600 dark:border-gray-500 dark:text-gray-200',
  );
  let lockedClass = $derived(isLocked ? 'opacity-25 cursor-not-allowed' : 'cursor-pointer');

  function voteAction() {
    if (isLocked) {
      return;
    }
    if (!active) {
      onVote?.(point);
    } else {
      onRetract?.();
    }
  }
</script>

<div
  data-testid="pointCard"
  data-active={active}
  data-locked={isLocked}
  data-point={point}
  class="relative select-none"
>
  {#if results.count}
    <div
      class="text-green-500 dark:text-lime-400 font-semibold inline-block absolute end-0
            top-0 p-2 text-4xl text-right {showVoters ? 'z-20' : 'z-10'}"
      data-testid="pointCardCount"
    >
      {results.count}
      <button
        onmouseenter={() => {
          if (!hideVoterIdentity) {
            showVoters = true;
          }
        }}
        onmouseleave={() => {
          if (!hideVoterIdentity) {
            showVoters = false;
          }
        }}
        title={$LL.showVoters()}
        class="text-green-500 dark:text-lime-400 relative leading-none"
      >
        <User class="h-5 w-5 inline-block" />
        <span
          class="text-right text-sm text-gray-900 font-normal w-48
                    absolute start-0 top-0 mt-0 ms-6 bg-white p-2 rounded
                    shadow-lg {showVoters ? '' : 'hidden'}"
        >
          {#each results.voters as voter}
            {voter}
            <br />
          {/each}
        </span>
      </button>
    </div>
  {/if}
  <button
    type="button"
    role="radio"
    bind:this={element}
    aria-checked={active}
    aria-disabled={isLocked}
    {tabindex}
    class="block w-full rounded overflow-hidden shadow-lg border {activeColor}
        {lockedClass} relative text-5xl lg:text-6xl z-0 font-rajdhani
        focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-blue-500
        dark:focus-visible:ring-sky-400 focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-900"
    onclick={voteAction}
    onkeydown={event => {
      // Enter doesn't click a radio the way Space does
      if (event.key === 'Enter') {
        event.preventDefault();
        voteAction();
        return;
      }
      onKeydown?.(event);
    }}
  >
    <span class="block py-12 md:py-16 text-center">{point}</span>
  </button>
</div>
