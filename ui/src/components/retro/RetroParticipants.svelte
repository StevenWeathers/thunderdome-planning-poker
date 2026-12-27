<script lang="ts">
  import { Check, ChevronDown, Crown, Eye, ThumbsUp } from '@lucide/svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import Watchers from '../global/Watchers.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { user as sessionUser } from '../../stores';
  import { hasFinishedVoting, votesAvailablePerUser, votesCast } from './phaseReady';
  import type { Watcher } from '../../types/user';

  interface Participant {
    id: string;
    name: string;
    avatar?: string;
    gravatarHash?: string;
    pictureUrl?: string;
    active?: boolean;
  }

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

  // more than this and the rest are counted, so the bar keeps to one line
  const maxAvatars = 5;

  let open = $state(false);
  let trigger = $state<HTMLButtonElement>();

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

  function dismissable(node: HTMLElement) {
    const onClick = (event: MouseEvent) => {
      if (open && !node.contains(event.target as Node)) {
        open = false;
      }
    };
    const onKey = (event: KeyboardEvent) => {
      if (open && event.key === 'Escape') {
        open = false;
        trigger?.focus();
      }
    };

    document.addEventListener('click', onClick, true);
    node.addEventListener('keydown', onKey);

    return {
      destroy() {
        document.removeEventListener('click', onClick, true);
        node.removeEventListener('keydown', onKey);
      },
    };
  }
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

  <div class="relative" use:dismissable>
    <button
      bind:this={trigger}
      type="button"
      class="flex items-center gap-2 rounded-full py-0.5 pe-2 ps-1 text-gray-700 hover:bg-gray-200 dark:text-gray-200 dark:hover:bg-gray-700"
      onclick={() => (open = !open)}
      aria-expanded={open}
      aria-label={$LL.retroParticipantsCount({ count: present.length })}
      title={$LL.retroParticipants()}
      data-testid="retro-participants-toggle"
    >
      <span class="isolate flex items-center -space-x-1.5 rtl:space-x-reverse" aria-hidden="true">
        {#each present.slice(0, maxAvatars) as person (person.id)}
          <span class="relative inline-block">
            <UserAvatar
              warriorId={person.id}
              avatar={person.avatar}
              gravatarHash={person.gravatarHash}
              pictureUrl={person.pictureUrl}
              userName={person.name}
              width={32}
              class="h-8 w-8 overflow-hidden rounded-full bg-gray-300 ring-2 ring-gray-100 dark:bg-gray-600 dark:ring-gray-800"
            />
            {#if isDone(person.id)}
              <span
                class="absolute -bottom-0.5 -end-0.5 z-10 flex h-3.5 w-3.5 items-center justify-center rounded-full bg-green-700 text-white dark:bg-lime-400 dark:text-gray-900"
                data-testid="retro-participant-done"
              >
                <Check class="h-2.5 w-2.5" />
              </span>
            {/if}
          </span>
        {/each}
      </span>
      {#if present.length > maxAvatars}
        <span class="text-sm font-semibold" aria-hidden="true">+{present.length - maxAvatars}</span>
      {/if}
      {#if watchers.length}
        <span class="flex items-center gap-1 text-sm text-gray-500 dark:text-gray-400" aria-hidden="true">
          <Eye class="h-4 w-4" />{watchers.length}
        </span>
      {/if}
      <ChevronDown class="h-4 w-4 {open ? 'rotate-180' : ''}" aria-hidden="true" />
    </button>

    {#if open}
      <div
        class="absolute end-0 z-20 mt-2 max-h-[70vh] w-80 max-w-[calc(100vw-3rem)] overflow-y-auto rounded-lg border border-gray-200 bg-white p-3 shadow-xl dark:border-gray-600 dark:bg-gray-700"
        data-testid="retro-participants"
      >
        <h2 class="mb-2 text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">
          {$LL.retroParticipants()} ({present.length})
        </h2>
        <ul class="divide-y divide-gray-200 dark:divide-gray-600">
          {#each present as person (person.id)}
            {@const facilitates = facilitators.includes(person.id)}
            <li class="flex items-center gap-3 py-2" data-testid="retro-participant" data-username={person.name}>
              <UserAvatar
                warriorId={person.id}
                avatar={person.avatar}
                gravatarHash={person.gravatarHash}
                pictureUrl={person.pictureUrl}
                userName={person.name}
                width={32}
                class="h-8 w-8 shrink-0 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-600"
              />
              <div class="min-w-0 grow">
                <div class="truncate font-bold leading-tight text-gray-800 dark:text-white" title={person.name}>
                  {person.name}
                </div>
                <div class="flex flex-wrap items-center gap-x-3 text-sm">
                  {#if facilitates}
                    <span class="inline-flex items-center gap-1 text-indigo-600 dark:text-violet-300">
                      <Crown class="h-3.5 w-3.5" aria-hidden="true" />{$LL.facilitator()}
                    </span>
                  {/if}
                  {#if canManage}
                    {#if facilitates}
                      <button
                        type="button"
                        class="text-red-600 hover:underline dark:text-red-400"
                        onclick={handleRemoveFacilitator(person.id)}>{$LL.remove()}</button
                      >
                    {:else}
                      <button
                        type="button"
                        class="text-blue-600 hover:underline dark:text-sky-400"
                        onclick={handleAddFacilitator(person.id)}>{$LL.makeFacilitator()}</button
                      >
                    {/if}
                  {/if}
                </div>
              </div>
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
            </li>
          {/each}
        </ul>
        <Watchers {watchers} class="mt-3 border-t border-gray-200 pt-3 dark:border-gray-600" />
      </div>
    {/if}
  </div>
</div>
