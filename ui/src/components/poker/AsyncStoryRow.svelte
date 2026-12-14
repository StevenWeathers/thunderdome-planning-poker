<script lang="ts">
  import { untrack } from 'svelte';
  import {
    Ban,
    ChevronDown,
    ChevronRight,
    ChevronsDown,
    ChevronsUp,
    ChevronUp,
    ExternalLink,
    Grip,
  } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import Bars2 from '../icons/Bars2.svelte';
  import Badge from '../global/Badge.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import AsyncPointsForm from './AsyncPointsForm.svelte';
  import VoteTimer from './VoteTimer.svelte';
  import RoundHistory from './RoundHistory.svelte';
  import VoteReasons from './VoteReasons.svelte';
  import VoteReasonInput from './VoteReasonInput.svelte';
  import StoryDiscussion from './StoryDiscussion.svelte';
  import { user } from '../../stores';
  import { linksInNewTab } from './linksInNewTab';
  import { needsDiscussion, voteResults } from './asyncVoting';

  import type { PokerStory, PokerUser } from '../../types/poker';

  interface Props {
    story: PokerStory;
    points: Array<string>;
    users: Array<PokerUser>;
    /** the session user's vote on this story */
    ownVote?: string;
    /** show the ballot, either because async voting is open or the story is being revoted */
    canVote?: boolean;
    voteDisabled?: boolean;
    /** the story is being revoted live */
    live?: boolean;
    /** show the vote results */
    reveal?: boolean;
    hideVoterIdentity?: boolean;
    isFacilitator?: boolean;
    canReorder?: boolean;
    onVote: (value: string, comment: string) => void;
    onRetract: () => void;
    onRevote: () => void;
    onSkip: () => void;
    onFinishVoting: () => void;
    onSavePoints: (points: string, rationale: string) => void;
    onSaveNotes?: (notes: string) => void;
    onSaveRationale?: (rationale: string) => void;
    onSaveNeedsInfo?: (needsInfo: boolean, note: string) => void;
    onEdit: () => void;
    onDelete: () => void;
  }

  let {
    story,
    points,
    users,
    ownVote = '',
    canVote = false,
    voteDisabled = false,
    live = false,
    reveal = false,
    hideVoterIdentity = false,
    isFacilitator = false,
    canReorder = false,
    onVote,
    onRetract,
    onRevote,
    onSkip,
    onFinishVoting,
    onSavePoints,
    onSaveNotes = () => {},
    onSaveRationale = () => {},
    onSaveNeedsInfo = () => {},
    onEdit,
    onDelete,
  }: Props = $props();

  const priorities: Record<number, { label: () => string; icon: any }> = {
    1: { label: () => $LL.planPriorityBlocker(), icon: Ban },
    2: { label: () => $LL.planPriorityHighest(), icon: ChevronsUp },
    3: { label: () => $LL.planPriorityHigh(), icon: ChevronUp },
    4: { label: () => $LL.planPriorityMedium(), icon: Bars2 },
    5: { label: () => $LL.planPriorityLow(), icon: ChevronDown },
    6: { label: () => $LL.planPriorityLowest(), icon: ChevronsDown },
  };

  // stories start expanded so everything can be read without extra clicks
  let collapsed = $state(false);
  let element: HTMLElement | undefined = $state();

  // the reason given with the user's vote, sent along with it
  let reason = $state(untrack(() => story.votes.find(v => v.warriorId === $user.id)?.comment ?? ''));
  // what the server last had, so leaving the box unchanged sends nothing
  let sentReason = untrack(() => reason);
  const commitReason = (value: string) => {
    if (ownVote === '' || value === sentReason) {
      return;
    }
    sentReason = value;
    onVote(ownVote, value);
  };

  let open = $derived(!collapsed || live);
  let decided = $derived(story.points !== '');
  // once a final score is set the vote tiles and discussion flag are noise; the voters stay in the details
  let results = $derived(reveal ? voteResults(story, points) : []);
  let participants = $derived(users.filter(u => u.active && !u.spectator));
  // a game hiding voter identity sends revealed votes without their voters
  let votedCount = $derived(
    hideVoterIdentity && reveal
      ? Math.min(story.votes.length, participants.length)
      : participants.filter(u => story.votes.some(v => v.warriorId === u.id)).length,
  );

  // bring everyone to the story being revoted
  $effect(() => {
    if (live) {
      element?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
    }
  });

  const voterNames = (ids: Array<string>) => ids.map(id => users.find(u => u.id === id)?.name ?? '').join(', ');
</script>

<div
  bind:this={element}
  class="p-4 border-b border-gray-300 dark:border-gray-700 {live
    ? 'border-s-4 border-s-blue-500 dark:border-s-sky-400'
    : ''}"
  data-testid="async-story"
  data-storyid={story.id}
  data-live={live}
>
  <div class="flex flex-wrap items-center gap-2 dark:text-white">
    {#if canReorder}
      <Grip class="inline-block text-gray-400 dark:text-gray-500" />
    {/if}
    <button
      type="button"
      class="flex flex-1 items-center gap-2 text-start font-bold"
      aria-expanded={open}
      onclick={() => (collapsed = open)}
      data-testid="async-story-toggle"
    >
      {#if open}
        <ChevronDown class="w-5 h-5 flex-shrink-0" />
      {:else}
        <ChevronRight class="w-5 h-5 flex-shrink-0 rtl:rotate-180" />
      {/if}
      <Badge label={story.type} testId="plan-type" />
      {#if story.referenceId}<span>[{story.referenceId}]</span>{/if}
      {#if priorities[story.priority]}
        {@const PriorityIcon = priorities[story.priority].icon}
        <span title={priorities[story.priority].label()}><PriorityIcon class="inline-block w-5 h-5" /></span>
      {/if}
      <span data-testid="plan-name">{story.name}</span>
    </button>
    {#if story.link}
      <a href={story.link} target="_blank" class="text-blue-800 dark:text-sky-400" aria-label={$LL.planLink()}>
        <ExternalLink class="inline-block" />
      </a>
    {/if}

    {#if live}
      <span class="font-bold text-blue-700 dark:text-sky-300">{$LL.asyncRevoting()}</span>
    {:else if reveal && !decided}
      {#if results.length === 0}
        <span class="text-sm text-gray-600 dark:text-gray-400">{$LL.asyncNoVotes()}</span>
      {/if}
      {#each results as result (result.value)}
        <span class="bg-gray-100 dark:bg-gray-700 rounded px-2 py-1 text-sm" data-testid="async-result">
          <span class="font-bold">{result.value}</span> &times; {result.voterIds.length}
        </span>
      {/each}
      {#if needsDiscussion(story)}
        <span
          class="text-sm font-bold text-yellow-800 dark:text-yellow-400 border border-yellow-500 rounded px-2 py-1"
          data-testid="async-needs-discussion"
        >
          {$LL.asyncNeedsDiscussion()}
        </span>
      {/if}
    {/if}

    {#if decided}
      <span
        class="font-bold text-green-600 dark:text-lime-400 border border-green-500 dark:border-lime-400 rounded px-2 py-1"
        data-testid="plan-points"
      >
        {story.points}
      </span>
    {/if}
  </div>

  {#if canVote}
    <div class="flex flex-wrap gap-2 mt-3" role="group" aria-label={story.name}>
      {#each points as point}
        <button
          type="button"
          class="min-w-[3rem] px-3 py-2 rounded border font-bold font-rajdhani text-xl disabled:opacity-25 disabled:cursor-not-allowed {ownVote ===
          point
            ? 'border-green-500 bg-green-100 text-green-700 dark:border-lime-500 dark:bg-lime-100 dark:text-lime-700'
            : 'border-gray-300 bg-white dark:bg-gray-600 dark:border-gray-500 dark:text-gray-200'}"
          aria-pressed={ownVote === point}
          disabled={voteDisabled}
          onclick={() => {
            if (ownVote === point) {
              reason = '';
              sentReason = '';
              onRetract();
            } else {
              sentReason = reason.trim();
              onVote(point, sentReason);
            }
          }}
          data-testid="async-point"
          data-point={point}
        >
          {point}
        </button>
      {/each}
    </div>
    <VoteReasonInput id="reason-{story.id}" bind:value={reason} disabled={voteDisabled} onCommit={commitReason} />
  {/if}

  {#if live}
    <div class="flex flex-wrap items-center justify-between gap-2 mt-3 dark:text-gray-300">
      <div class="flex items-center gap-4">
        <VoteTimer currentStoryId={story.id} votingLocked={false} voteStartTime={new Date(story.voteStartTime)} />
        <span data-testid="async-voted-count">
          {$LL.asyncVotedCount({ voted: votedCount, total: participants.length })}
        </span>
      </div>
      {#if isFacilitator}
        <div class="flex gap-2">
          <HollowButton color="blue" onClick={onSkip} testid="voting-skip">{$LL.planSkip()}</HollowButton>
          <SolidButton onClick={onFinishVoting} testid="voting-finish">{$LL.votingFinish()}</SolidButton>
        </div>
      {/if}
    </div>
  {/if}

  {#if open}
    <div class="mt-3 space-y-3 dark:text-gray-300" data-testid="async-story-details">
      {#if reveal && !hideVoterIdentity && results.length > 0}
        <ul class="text-sm">
          {#each results as result (result.value)}
            <li><span class="font-bold">{result.value}</span>: {voterNames(result.voterIds)}</li>
          {/each}
        </ul>
      {/if}
      {#if reveal}
        <VoteReasons votes={story.votes} {users} {hideVoterIdentity} />
      {/if}
      <RoundHistory {story} {users} pointValues={points} includeCurrent={reveal} />
      {#if reveal}
        <!-- the final points form below takes the rationale -->
        <StoryDiscussion {story} editable={isFacilitator} withRationale={false} {onSaveNotes} {onSaveRationale} {onSaveNeedsInfo} />
      {/if}
      <!-- descriptions are sanitized by the server -->
      {#if story.description}
        <div>
          <div class="font-bold text-sm">{$LL.planDescription()}</div>
          <div class="unreset [&_img]:h-auto [&_img]:max-w-full" use:linksInNewTab>{@html story.description}</div>
        </div>
      {/if}
      {#if story.acceptanceCriteria}
        <div>
          <div class="font-bold text-sm">{$LL.planAcceptanceCriteria()}</div>
          <div class="unreset [&_img]:h-auto [&_img]:max-w-full" use:linksInNewTab>{@html story.acceptanceCriteria}</div>
        </div>
      {/if}
      {#if isFacilitator}
        <div class="flex flex-wrap items-center justify-end gap-2">
          <div class="flex gap-2 me-auto">
            <HollowButton color="purple" onClick={onEdit} testid="plan-edit">{$LL.edit()}</HollowButton>
            {#if !live}
              <HollowButton color="red" onClick={onDelete} testid="plan-delete">{$LL.delete()}</HollowButton>
            {/if}
          </div>
          {#if reveal}
            <HollowButton color="blue" onClick={onRevote} testid="async-revote">{$LL.asyncRevote()}</HollowButton>
            <AsyncPointsForm {story} {points} onSave={onSavePoints} />
          {/if}
        </div>
      {/if}
    </div>
  {/if}
</div>
