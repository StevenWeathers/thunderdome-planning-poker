<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { affinityColumns, columnOf, UNSIZED } from './affinity';
  import { countedVotes } from './consensus';

  import type { Snippet } from 'svelte';
  import type { PokerStory, PokerUser } from '../../types/poker';

  interface Props {
    story: PokerStory;
    votingLocked: boolean;
    users: Array<PokerUser>;
    points: Array<string>;
    isFacilitator: boolean;
    sendSocketEvent: (type: string, value: string) => void;
    /** the cards to vote with while open, the results once revealed */
    children?: Snippet;
  }

  let { story, votingLocked, users, points, isFacilitator, sendSocketEvent, children }: Props = $props();

  let columns = $derived(affinityColumns(points));

  // the most common vote, the highest of those tied as the results have it, or where the card is when no vote names a
  // column
  let suggested = $derived.by(() => {
    const votes = countedVotes(story.votes, users);
    let best = columnOf(story, columns);
    let most = 0;
    for (const column of columns) {
      const count = votes.filter(v => v.vote === column).length;
      if (count > 0 && count >= most) {
        best = column;
        most = count;
      }
    }

    return best === UNSIZED ? columns[0] : best;
  });
  let column = $derived(suggested);

  const place = () => sendSocketEvent('affinity_vote_column', JSON.stringify({ planId: story.id, column }));
</script>

<div class="mb-4 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="affinity-vote">
  <h2 class="break-words text-xl font-semibold dark:text-white">{$LL.affinityVotingOn({ name: story.name })}</h2>
  <p class="mb-3 text-sm text-gray-700 dark:text-gray-300">{$LL.affinityVoteFrozen()}</p>

  {@render children?.()}

  {#if isFacilitator}
    <div class="mt-4 flex flex-wrap items-end gap-2">
      {#if votingLocked}
        <label class="text-sm font-bold dark:text-gray-300">
          {$LL.affinityVoteColumn()}
          <select
            class="ms-2 rounded border border-gray-300 bg-white p-1 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            bind:value={column}
          >
            {#each columns as option (option)}
              <option value={option}>{option}</option>
            {/each}
          </select>
        </label>
        <SolidButton color="green" onClick={place} testid="affinity-vote-place">{$LL.affinityVotePlace()}</SolidButton>
        <HollowButton color="blue" onClick={() => sendSocketEvent('affinity_vote', story.id)} testid="affinity-vote-again">
          {$LL.affinityVoteAgain()}
        </HollowButton>
      {:else}
        <SolidButton onClick={() => sendSocketEvent('end_voting', story.id)} testid="affinity-vote-end">
          {$LL.affinityVoteEnd()}
        </SolidButton>
      {/if}
    </div>
  {/if}
</div>
