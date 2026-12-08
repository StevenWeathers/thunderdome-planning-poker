<script lang="ts">
  import { user } from '../../stores';
  import type { RetroGroup } from '../../types/retro';
  import RetroFeedbackGroup from './RetroFeedbackGroup.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    phase?: string;
    groups?: Array<RetroGroup>;
    handleVote?: any;
    handleVoteSubtract?: any;
    voteLimit?: number;
    columns?: any;
    allowCumulativeVoting?: boolean;
    isFacilitator?: boolean;
    users?: any;
    columnColors?: any;
    sendSocketEvent?: any;
    hideVotesDuringVoting?: boolean;
  }

  let {
    phase = 'vote',
    groups = [] as RetroGroup[],
    handleVote = () => {},
    handleVoteSubtract = () => {},
    voteLimit = 3,
    columns = [],
    allowCumulativeVoting = false,
    isFacilitator = false,
    users = [],
    columnColors = {},
    hideVotesDuringVoting = false,
    sendSocketEvent = (event: string, value: any) => {},
  }: Props = $props();

  const viewOnly = useViewOnly();

  // Calculate total votes used by current user across all groups
  const userVotesUsed = $derived(
    groups.reduce((acc, group) => {
      const userVotes = group.votes?.find(v => v.userId === $user.id)?.count || 0;
      return acc + userVotes;
    }, 0),
  );

  const votesRemaining = $derived(Math.max(voteLimit - userVotesUsed, 0));
  // lowering the vote limit mid vote leaves votes cast under the old one in place
  const votesOver = $derived(Math.max(userVotesUsed - voteLimit, 0));

  // Get user votes for a specific group
  const getUserVotesOnGroup = (group: RetroGroup) => {
    return group.votes?.find(v => v.userId === $user.id)?.count || 0;
  };
</script>

{#if !viewOnly()}
<div
  class="col-span-full flex flex-wrap items-baseline gap-x-3 gap-y-1 px-4 py-3 rounded-lg border bg-blue-50 dark:bg-blue-900/20 border-blue-200 dark:border-blue-800 text-blue-700 dark:text-blue-300"
  role="status"
  data-testid="vote-summary"
>
  <p class="font-bold">{$LL.retroVotesRemaining({ remaining: votesRemaining, limit: voteLimit })}</p>
  <p class="text-sm">
    {#if votesOver > 0}
      <span data-testid="vote-over-limit">{$LL.retroVotesOverLimit({ count: votesOver })}</span>
    {:else if votesRemaining === 0}
      {$LL.retroVoteHintMove()}
    {:else if allowCumulativeVoting}
      {$LL.retroVoteHintCumulative()}
    {:else}
      {$LL.retroVoteHintSingle()}
    {/if}
  </p>
</div>
{/if}

{#if groups.every(g => (g.items ?? []).length === 0)}
  <p class="col-span-full py-8 text-center text-gray-500 dark:text-gray-400" data-testid="retro-no-groups">
    {$LL.retroNoGroupsYet()}
  </p>
{/if}

{#each groups as group, _ (group.id)}
  {#if (group.items ?? []).length > 0}
    {@const userVotesOnThisGroup = getUserVotesOnGroup(group)}

    <RetroFeedbackGroup
      {phase}
      group={{
        ...group,
      }}
      {handleVote}
      {handleVoteSubtract}
      {allowCumulativeVoting}
      {voteLimit}
      {userVotesOnThisGroup}
      {userVotesUsed}
      {users}
      {isFacilitator}
      {sendSocketEvent}
      {columnColors}
      {hideVotesDuringVoting}
    />
  {/if}
{/each}
