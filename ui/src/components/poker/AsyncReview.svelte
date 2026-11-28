<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import AsyncReviewStory from './AsyncReviewStory.svelte';
  import ViewStory from './ViewStory.svelte';
  import { needsDiscussion } from './asyncVoting';

  import type { PokerStory, PokerUser } from '../../types/poker';

  interface Props {
    plans: Array<PokerStory>;
    points: Array<string>;
    users: Array<PokerUser>;
    hideVoterIdentity?: boolean;
    canManage?: boolean;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { plans, points, users, hideVoterIdentity = false, canManage = false, sendSocketEvent }: Props = $props();

  let viewStory: PokerStory | null = $state(null);
  let revoteStoryId = $state('');

  // a story being revoted has its votes hidden, it's shown above with the voting cards instead
  let reviewable = $derived(plans.filter(p => !p.active));
  let discussionCount = $derived(reviewable.filter(needsDiscussion).length);

  function revote() {
    sendSocketEvent('activate_plan', revoteStoryId);
    revoteStoryId = '';
  }

  function savePoints(planId: string, planPoints: string) {
    sendSocketEvent('finalize_plan', JSON.stringify({ planId, planPoints }));
  }
</script>

<div class="shadow-lg mb-4 rounded-lg bg-white dark:bg-gray-800" data-testid="async-review">
  <div class="p-4 border-b border-gray-300 dark:border-gray-700 font-bold dark:text-gray-300">
    {$LL.asyncNeedsDiscussionCount({ count: discussionCount, total: reviewable.length })}
  </div>
  {#each reviewable as story (story.id)}
    <AsyncReviewStory
      {story}
      {points}
      {users}
      {hideVoterIdentity}
      {canManage}
      onView={() => (viewStory = story)}
      onRevote={() => (revoteStoryId = story.id)}
      onSavePoints={value => savePoints(story.id, value)}
    />
  {/each}
</div>

{#if revoteStoryId !== ''}
  <DeleteConfirmation
    toggleDelete={() => (revoteStoryId = '')}
    handleDelete={revote}
    confirmText={$LL.asyncRevoteConfirm()}
    confirmBtnText={$LL.asyncRevote()}
  />
{/if}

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
