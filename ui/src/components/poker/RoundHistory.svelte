<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { roundHistory } from './rounds';
  import type { PokerStory, PokerUser } from '../../types/poker';

  interface Props {
    story: Pick<PokerStory, 'votes' | 'previousRounds'>;
    users?: Array<PokerUser>;
    pointValues?: Array<string>;
    /** leave out the round being voted on while its votes are hidden */
    includeCurrent?: boolean;
  }

  let { story, users = [], pointValues = [], includeCurrent = true }: Props = $props();

  let rounds = $derived(roundHistory(story, users, pointValues, includeCurrent));
</script>

{#if rounds.length > 0}
  <div class="text-sm text-gray-700 dark:text-gray-300" data-testid="round-history" aria-label={$LL.pokerRoundHistory()}>
    {#each rounds as r, i (r.round)}
      {#if i > 0}<span aria-hidden="true"> &rarr; </span>{/if}
      <span data-testid="round-history-round">
        <span class="font-bold">{$LL.pokerRoundLabel({ round: r.round })}:</span>
        {r.values.length > 0 ? r.values.join(', ') : $LL.pokerRoundNoVotes()}
      </span>
    {/each}
  </div>
{/if}
