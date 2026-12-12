<script lang="ts">
  import { onMount } from 'svelte';
  import { dndzone } from 'svelte-dnd-action';
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import AddStory from './AddStory.svelte';
  import ImportModal from './ImportModal.svelte';
  import AsyncStoryRow from './AsyncStoryRow.svelte';
  import { needsDiscussion, type OwnVotes } from './asyncVoting';

  import type { PokerStory, PokerUser } from '../../types/poker';
  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    plans: Array<PokerStory>;
    phase: string;
    points: Array<string>;
    users: Array<PokerUser>;
    ownVotes: OwnVotes;
    votingLocked?: boolean;
    deadline?: string | null;
    isSpectator?: boolean;
    isFacilitator?: boolean;
    gameOver?: boolean;
    hideVoterIdentity?: boolean;
    gameId: string;
    onVote: (storyId: string, value: string, comment?: string) => void;
    onRetract: (storyId: string) => void;
    sendSocketEvent: (type: string, value: string) => void;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let {
    plans,
    phase,
    points,
    users,
    ownVotes,
    votingLocked = true,
    deadline = null,
    isSpectator = false,
    isFacilitator = false,
    gameOver = false,
    hideVoterIdentity = false,
    gameId,
    onVote,
    onRetract,
    sendSocketEvent,
    notifications,
    xfetch,
  }: Props = $props();

  const newStory = () => ({
    id: '',
    name: '',
    type: $LL.planTypeStory(),
    referenceId: '',
    link: '',
    description: '',
    acceptanceCriteria: '',
    priority: 99,
  });

  let now = $state(Date.now());
  // the story being added or edited
  let editing: any = $state(null);
  let showImport = $state(false);

  /** opens the form for a new story */
  export function openAddStory() {
    if (canManage && !editing) {
      editing = newStory();
    }
  }
  let revoteStoryId = $state('');
  // a copy the drag and drop library can reorder before the server confirms
  let items = $derived([...plans]);

  let canManage = $derived(isFacilitator && !gameOver);
  // the order stops mattering once everyone has voted
  let canReorder = $derived(canManage && phase !== 'review');
  let deadlinePassed = $derived(!!deadline && new Date(deadline).getTime() <= now);
  let votedCount = $derived(plans.filter(p => ownVotes[p.id]).length);
  let discussionCount = $derived(plans.filter(p => !p.active && p.points === '' && needsDiscussion(p)).length);
  let totalPoints = $derived(
    plans.reduce((total, story) => {
      const value = story.points === '1/2' ? 0.5 : Number(story.points);
      return Number.isNaN(value) ? total : total + value;
    }, 0),
  );

  onMount(() => {
    const ticker = setInterval(() => {
      now = Date.now();
    }, 1000);

    return () => clearInterval(ticker);
  });

  const isLive = (story: PokerStory) => phase === 'review' && story.active && !votingLocked;

  function reorder(e: CustomEvent) {
    items = e.detail.items;
    const storyId = e.detail.info.id;
    const next = items[items.findIndex(s => s.id === storyId) + 1];

    sendSocketEvent('story_arrange', JSON.stringify({ story_id: storyId, before_story_id: next ? next.id : '' }));
  }

  function revote() {
    sendSocketEvent('activate_plan', revoteStoryId);
    revoteStoryId = '';
  }

  const addStory = (story: unknown) => sendSocketEvent('add_plan', JSON.stringify(story));
  const addWorkItems = (itemIds: string[]) => sendSocketEvent('add_work_items', JSON.stringify({ itemIds }));
</script>

<div class="shadow-lg mb-4 rounded-lg bg-white dark:bg-gray-800" data-testid="async-stories" data-phase={phase}>
  <div class="flex flex-wrap items-center gap-4 bg-gray-200 dark:bg-gray-700 p-4 rounded-t-lg">
    <h3 class="text-3xl leading-tight font-semibold font-rajdhani uppercase dark:text-white">{$LL.plans()}</h3>
    <div class="flex-1 dark:text-gray-300" data-testid="async-summary">
      {#if gameOver}
        <span class="font-bold">{$LL.totalPoints()}: {totalPoints}</span>
      {:else if phase === 'setup'}
        <span data-testid="async-setup">{$LL.asyncSetupWaiting()}</span>
      {:else if phase === 'voting'}
        <span class="font-bold">
          {#if isSpectator}
            {$LL.asyncSpectatorNotice()}
          {:else}
            {$LL.asyncYourProgress({ voted: votedCount, total: plans.length })}
          {/if}
        </span>
        {#if deadlinePassed}
          <span class="block text-red-600 dark:text-red-400" data-testid="async-deadline-passed">
            {$LL.asyncDeadlinePassed()}
          </span>
        {:else if deadline}
          <span class="block">{$LL.asyncDeadline({ deadline: new Date(deadline).toLocaleString() })}</span>
        {/if}
      {:else}
        <span class="font-bold">
          {$LL.asyncNeedsDiscussionCount({ count: discussionCount, total: plans.length })}
        </span>
        <span class="block">{$LL.totalPoints()}: {totalPoints}</span>
      {/if}
    </div>
    {#if canManage}
      <div class="flex gap-2">
        <HollowButton color="blue" onClick={() => (showImport = true)}>{$LL.importPlans()}</HollowButton>
        <HollowButton onClick={() => (editing = newStory())} testid="plans-add" options={{ 'aria-keyshortcuts': 'n' }}>{$LL.planAdd()}</HollowButton>
      </div>
    {/if}
  </div>

  <div
    use:dndzone={{ items, type: 'story', dropTargetStyle: {}, dragDisabled: !canReorder }}
    onconsider={e => (items = e.detail.items)}
    onfinalize={reorder}
  >
    {#each items as story (story.id)}
      <div>
        <AsyncStoryRow
          {story}
          {points}
          {users}
          {hideVoterIdentity}
          {canReorder}
          isFacilitator={canManage}
          ownVote={ownVotes[story.id]}
          canVote={!gameOver && (phase === 'voting' || (isLive(story) && !isSpectator))}
          voteDisabled={phase === 'voting' && (isSpectator || deadlinePassed)}
          live={!gameOver && isLive(story)}
          reveal={phase === 'review' && !isLive(story)}
          onVote={(value, comment) => onVote(story.id, value, comment)}
          onRetract={() => onRetract(story.id)}
          onRevote={() => (revoteStoryId = story.id)}
          onSkip={() => sendSocketEvent('skip_plan', story.id)}
          onFinishVoting={() => sendSocketEvent('end_voting', story.id)}
          onSavePoints={(planPoints, rationale) =>
            sendSocketEvent('finalize_plan', JSON.stringify({ planId: story.id, planPoints, rationale }))}
          onSaveNotes={notes => sendSocketEvent('story_notes', JSON.stringify({ planId: story.id, notes }))}
          onSaveRationale={rationale =>
            sendSocketEvent('story_rationale', JSON.stringify({ planId: story.id, rationale }))}
          onSaveNeedsInfo={(needsInfo, note) =>
            sendSocketEvent('story_needs_info', JSON.stringify({ planId: story.id, needsInfo, note }))}
          onEdit={() => (editing = story)}
          onDelete={() => sendSocketEvent('burn_plan', story.id)}
        />
      </div>
    {/each}
  </div>
</div>

{#if editing}
  <AddStory
    handlePlanAdd={addStory}
    toggleAddPlan={() => (editing = null)}
    handlePlanRevision={(story: unknown) => sendSocketEvent('revise_plan', JSON.stringify(story))}
    planId={editing.id}
    planName={editing.name}
    planType={editing.type}
    referenceId={editing.referenceId}
    planLink={editing.link}
    description={editing.description}
    acceptanceCriteria={editing.acceptanceCriteria}
    priority={editing.priority}
    {notifications}
  />
{/if}

{#if showImport}
  <ImportModal
    {notifications}
    toggleImport={() => (showImport = false)}
    handlePlanAdd={addStory}
    handleWorkItems={addWorkItems}
    {xfetch}
    {gameId}
  />
{/if}

{#if revoteStoryId !== ''}
  <DeleteConfirmation
    toggleDelete={() => (revoteStoryId = '')}
    handleDelete={revote}
    confirmText={$LL.asyncRevoteConfirm()}
    confirmBtnText={$LL.asyncRevote()}
  />
{/if}
