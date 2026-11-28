<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import Badge from '../global/Badge.svelte';
  import ViewStory from './ViewStory.svelte';
  import type { OwnVotes } from './asyncVoting';

  import type { PokerStory } from '../../types/poker';

  interface Props {
    plans: Array<PokerStory>;
    points: Array<string>;
    ownVotes: OwnVotes;
    deadline?: string | null;
    isSpectator?: boolean;
    onVote: (storyId: string, value: string) => void;
    onRetract: (storyId: string) => void;
  }

  let { plans, points, ownVotes, deadline = null, isSpectator = false, onVote, onRetract }: Props = $props();

  let now = $state(Date.now());
  let viewStory: PokerStory | null = $state(null);

  let deadlinePassed = $derived(!!deadline && new Date(deadline).getTime() <= now);
  let votedCount = $derived(plans.filter(p => ownVotes[p.id]).length);
  let locked = $derived(isSpectator || deadlinePassed);

  onMount(() => {
    const ticker = setInterval(() => {
      now = Date.now();
    }, 1000);

    return () => clearInterval(ticker);
  });

  function toggleVote(storyId: string, value: string) {
    if (ownVotes[storyId] === value) {
      onRetract(storyId);
    } else {
      onVote(storyId, value);
    }
  }
</script>

<div class="shadow-lg mb-4 rounded-lg bg-white dark:bg-gray-800" data-testid="async-voting">
  <div class="p-4 border-b border-gray-300 dark:border-gray-700 dark:text-gray-300">
    {#if isSpectator}
      <p>{$LL.asyncSpectatorNotice()}</p>
    {:else}
      <p class="font-bold" data-testid="async-own-progress">
        {$LL.asyncYourProgress({ voted: votedCount, total: plans.length })}
      </p>
    {/if}
    {#if deadlinePassed}
      <p class="text-red-600 dark:text-red-400" data-testid="async-deadline-passed">{$LL.asyncDeadlinePassed()}</p>
    {:else if deadline}
      <p>{$LL.asyncDeadline({ deadline: new Date(deadline).toLocaleString() })}</p>
    {/if}
  </div>

  {#each plans as story (story.id)}
    <div
      class="p-4 border-b border-gray-300 dark:border-gray-700"
      data-testid="async-story"
      data-storyid={story.id}
    >
      <div class="flex items-center gap-2 mb-3 dark:text-white">
        <Badge label={story.type} />
        {#if story.referenceId}<span>[{story.referenceId}]</span>{/if}
        <span class="flex-1 font-bold">{story.name}</span>
        <HollowButton color="blue" onClick={() => (viewStory = story)} testid="async-story-view">
          {$LL.view()}
        </HollowButton>
      </div>
      <div class="flex flex-wrap gap-2" role="group" aria-label={story.name}>
        {#each points as point}
          <button
            type="button"
            class="min-w-[3rem] px-3 py-2 rounded border font-bold font-rajdhani text-xl disabled:opacity-25 disabled:cursor-not-allowed {ownVotes[
              story.id
            ] === point
              ? 'border-green-500 bg-green-100 text-green-700 dark:border-lime-500 dark:bg-lime-100 dark:text-lime-700'
              : 'border-gray-300 bg-white dark:bg-gray-600 dark:border-gray-500 dark:text-gray-200'}"
            aria-pressed={ownVotes[story.id] === point}
            disabled={locked}
            onclick={() => toggleVote(story.id, point)}
            data-testid="async-point"
            data-point={point}
          >
            {point}
          </button>
        {/each}
      </div>
    </div>
  {/each}
</div>

{#if viewStory}
  <ViewStory
    togglePlanView={() => (viewStory = null)}
    planName={viewStory.name}
    planType={viewStory.type}
    referenceId={viewStory.referenceId}
    planLink={viewStory.link}
    description={viewStory.description}
    acceptanceCriteria={viewStory.acceptanceCriteria}
    priority={viewStory.priority}
  />
{/if}
