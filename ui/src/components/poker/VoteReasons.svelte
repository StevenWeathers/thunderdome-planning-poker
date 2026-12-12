<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  import type { PokerStoryVote, PokerUser } from '../../types/poker';

  interface Props {
    votes: Array<PokerStoryVote>;
    users?: Array<PokerUser>;
    /** show the reasons without saying who gave them */
    hideVoterIdentity?: boolean;
  }

  let { votes, users = [], hideVoterIdentity = false }: Props = $props();

  // only votes that came with a reason, and only once they are revealed (hidden votes have no value)
  let reasons = $derived(votes.filter(v => v.comment && v.vote !== ''));
  const nameOf = (id: string) => users.find(u => u.id === id)?.name ?? '';
</script>

{#if reasons.length > 0}
  <div
    class="rounded-lg bg-white dark:bg-gray-800 shadow-lg border-s-4 border-indigo-500 dark:border-sky-400 p-4 dark:text-gray-300"
    data-testid="vote-reasons"
  >
    <div class="font-bold">{$LL.pokerVoteReasons()}</div>
    <ul class="space-y-1">
      {#each reasons as v (v.warriorId)}
        <li data-testid="vote-reason">
          <span class="font-bold">{v.vote}</span>{#if !hideVoterIdentity && nameOf(v.warriorId)}{' '}<span class="text-gray-600 dark:text-gray-400">{nameOf(v.warriorId)}</span>{/if}: <span class="break-words">{v.comment}</span>
        </li>
      {/each}
    </ul>
  </div>
{/if}
