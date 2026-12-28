<script lang="ts">
  import HollowButton from '../global/HollowButton.svelte';
  import PublishPage from '../retro/PublishPage.svelte';
  import PublishWikiPage from '../retro/PublishWikiPage.svelte';
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SprintReview } from '../../types/sprintreview';

  interface Props {
    /** a completed review the person facilitates */
    review: SprintReview;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { review, xfetch, notifications }: Props = $props();

  const registered = $derived($user.rank !== 'GUEST');
  const toWiki = $derived(registered && AppConfig.FeatureWiki && !!review.teamId);
  const toTool = $derived(registered && (!AppConfig.SubscriptionsEnabled || Boolean($user.subscribed)));

  let publishingWiki = $state(false);
  let publishing = $state(false);

  const path = $derived(`/api/sprint-reviews/${review.id}`);
  const labels = () => ({
    presenterLabel: $LL.sprintReviewPresenter(),
    skippedLabel: $LL.sprintReviewSkipped(),
    feedbackLabel: $LL.sprintReviewGeneralFeedback(),
    notesLabel: $LL.sprintReviewNotes(),
    actionItemsLabel: $LL.actionItems(),
    attendeesLabel: $LL.sprintReviewAttendees(),
  });
</script>

{#if toWiki || toTool}
  <div class="mb-4 flex flex-wrap gap-2">
    {#if toWiki}
      <HollowButton color="blue" onClick={() => (publishingWiki = true)} testid="sprint-review-publish-wiki">
        {$LL.retroPublishWiki()}
      </HollowButton>
    {/if}
    {#if toTool}
      <HollowButton color="blue" onClick={() => (publishing = true)} testid="sprint-review-publish">
        {$LL.retroPublishConfluence()}
      </HollowButton>
    {/if}
  </div>
{/if}

{#if publishingWiki}
  <PublishWikiPage
    {path}
    name={review.name}
    {labels}
    notice={$LL.sprintReviewPublishWikiNotice()}
    {xfetch}
    {notifications}
    closeModal={() => (publishingWiki = false)}
  />
{/if}

{#if publishing}
  <PublishPage
    {path}
    name={review.name}
    {labels}
    notice={$LL.sprintReviewPublishNotice()}
    {xfetch}
    {notifications}
    closeModal={() => (publishing = false)}
  />
{/if}
