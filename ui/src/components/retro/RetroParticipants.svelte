<script lang="ts">
  import { ThumbsUp } from '@lucide/svelte';
  import ParticipantsMenu from '../global/ParticipantsMenu.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { user as sessionUser } from '../../stores';
  import { hasFinishedVoting, votesAvailablePerUser, votesCast } from './phaseReady';
  import type { Watcher } from '../../types/user';
  import type { Participant } from '../../types/participant';

  interface Props {
    users?: Participant[];
    watchers?: Watcher[];
    facilitators?: string[];
    readyUsers?: string[];
    votes?: { userId: string; count: number }[];
    items?: { groupId: string }[];
    maxVotes?: number;
    allowCumulativeVoting?: boolean;
    hideVotesDuringVoting?: boolean;
    phase?: string;
    viewOnly?: boolean;
    handleAddFacilitator?: (userId: string) => () => void;
    handleRemoveFacilitator?: (userId: string) => () => void;
    handleUserReady?: (userId: string) => () => void;
    handleUserUnReady?: (userId: string) => () => void;
  }

  let {
    users = [],
    watchers = [],
    facilitators = [],
    readyUsers = [],
    votes = [],
    items = [],
    maxVotes = 3,
    allowCumulativeVoting = false,
    hideVotesDuringVoting = false,
    phase = '',
    viewOnly = false,
    handleAddFacilitator = () => () => {},
    handleRemoveFacilitator = () => () => {},
    handleUserReady = () => () => {},
    handleUserUnReady = () => () => {},
  }: Props = $props();

  const present = $derived(users.filter(u => u.active));
  const canManage = $derived(!viewOnly && facilitators.includes($sessionUser.id));
  const takesPart = $derived(!viewOnly && present.some(u => u.id === $sessionUser.id));
  const imReady = $derived(!!readyUsers?.includes($sessionUser.id));

  const voting = $derived({ items: items ?? [], votes: votes ?? [], maxVotes, allowCumulativeVoting });
  const isDone = (userId: string) =>
    (phase === 'brainstorm' && !!readyUsers?.includes(userId)) ||
    (phase === 'vote' && hasFinishedVoting(voting, userId));
  const votedCount = $derived(present.filter(u => hasFinishedVoting(voting, u.id)).length);
  const readyCount = $derived(present.filter(u => readyUsers?.includes(u.id)).length);
</script>

<div class="flex flex-wrap items-center justify-end gap-3 ms-auto">
  {#if phase === 'vote'}
    <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="retro-voted-count">
      {$LL.retroVotedCount({ done: votedCount, total: present.length })}
    </span>
  {/if}
  {#if phase === 'brainstorm' && takesPart}
    <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="retro-ready-count">
      {$LL.retroReadyCount({ ready: readyCount, total: present.length })}
    </span>
    <button
      type="button"
      onclick={imReady ? handleUserUnReady($sessionUser.id) : handleUserReady($sessionUser.id)}
      class="inline-flex items-center gap-2 rounded-full border px-3 py-1 text-sm font-semibold transition-colors {imReady
        ? 'border-green-700 bg-green-700 text-white hover:bg-green-800 dark:border-lime-400 dark:bg-lime-400 dark:text-gray-900 dark:hover:bg-lime-300'
        : 'border-gray-400 bg-white text-gray-700 hover:border-green-700 hover:text-green-700 dark:border-gray-500 dark:bg-gray-700 dark:text-gray-200 dark:hover:border-lime-400 dark:hover:text-lime-400'}"
      aria-label={$LL.retroDoneBrainstormingQuestion()}
      aria-pressed={imReady}
      data-testid="retro-ready"
      data-retro-ready
    >
      <ThumbsUp class="h-4 w-4" aria-hidden="true" />
      {imReady ? $LL.retroUserDone() : $LL.retroDoneBrainstormingQuestion()}
    </button>
  {/if}

  <ParticipantsMenu
    {users}
    {watchers}
    {facilitators}
    {canManage}
    {isDone}
    onAddFacilitator={userId => handleAddFacilitator(userId)()}
    onRemoveFacilitator={userId => handleRemoveFacilitator(userId)()}
  >
    {#snippet status(person)}
      {#if phase === 'brainstorm'}
        {@const done = isDone(person.id)}
        <span
          class={done ? 'text-green-700 dark:text-lime-400' : 'text-gray-300 dark:text-gray-500'}
          role="img"
          title={done ? $LL.retroUserDone() : $LL.retroUserNotDone()}
          aria-label={done ? $LL.retroUserDone() : $LL.retroUserNotDone()}
        >
          <ThumbsUp class="h-6 w-6" />
        </span>
      {:else if phase === 'vote'}
        {#if isDone(person.id)}
          <span class="text-sm text-green-700 dark:text-lime-400">{$LL.allVotesIn()}</span>
        {:else}
          <span class="text-sm text-blue-600 dark:text-sky-400">
            {hideVotesDuringVoting
              ? $LL.retroVotingInProgress()
              : $LL.retroVotesLeft({ count: votesAvailablePerUser(voting) - votesCast(voting, person.id) })}
          </span>
        {/if}
      {/if}
    {/snippet}
  </ParticipantsMenu>
</div>
