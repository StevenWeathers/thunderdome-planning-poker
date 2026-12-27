<script lang="ts">
  import { readable } from 'svelte/store';

  import HollowButton from '../global/HollowButton.svelte';
  import Modal from '../global/Modal.svelte';
  import RetroActionForm from '../retro/RetroActionForm.svelte';
  import IssueLinks from '../integration/IssueLinks.svelte';
  import SessionWorkItemForm from '../integration/SessionWorkItemForm.svelte';
  import SessionWorkItemBadge from '../integration/SessionWorkItemBadge.svelte';
  import RichText from '../workitem/RichText.svelte';
  import { provideViewOnly } from '../global/viewOnly';
  import { plainText } from './plainText';
  import { useIssueLinks } from '../integration/issueLinks';
  import { assignable } from './assignable';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { IssueLink } from '../../types/integration';
  import type { SprintReview, SprintReviewFeedback } from '../../types/sprintreview';

  interface Props {
    review: SprintReview;
    entry: SprintReviewFeedback;
    /** facilitators make follow-ups, everyone else sees them */
    facilitator: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { review, entry, facilitator, xfetch, notifications }: Props = $props();

  // follow-ups are still made once a review is completed, when its feedback is read only
  provideViewOnly(() => false);

  const session = useIssueLinks();
  const said = $derived(plainText(entry.content));
  const links = session?.links ?? readable<IssueLink[]>([]);
  const issues = $derived($links.filter(link => link.recordId === entry.id && link.state === 'linked'));
  const actions = $derived(review.actions.filter(action => action.feedbackId === entry.id));
  // guests can't be given the team's list, so they are offered those in the review
  const users = $derived(assignable(review.users));

  let open = $state(false);

  function addAction(content: string, options: { dueDate: string; assignees: string[] }) {
    xfetch(`/api/sprint-reviews/${review.id}/feedback/${entry.id}/actions`, {
      body: { content, dueDate: options.dueDate, assigneeIds: options.assignees },
    })
      .then(() => notifications.success($LL.sprintReviewActionAdded()))
      .catch(() => notifications.danger($LL.sprintReviewActionError()));
  }
</script>

<div class="mt-2 flex flex-wrap items-center gap-3 text-sm text-gray-700 dark:text-gray-300">
  <SessionWorkItemBadge recordId={entry.id} />
  {#each issues as issue (issue.id)}
    <a
      href={issue.url}
      target="_blank"
      rel="noopener noreferrer"
      class="font-mono font-bold text-blue-700 underline dark:text-sky-400"
      dir="ltr"
      title={issue.title}>{issue.key}</a
    >
  {/each}
  {#if actions.length > 0}
    <span data-testid="sprint-review-action-count">{$LL.sprintReviewActionCount({ count: actions.length })}</span>
  {/if}
  {#if facilitator && $user.id}
    <button
      type="button"
      class="text-blue-600 hover:underline dark:text-sky-400"
      onclick={() => (open = true)}
      data-testid="sprint-review-follow-up">{$LL.sprintReviewFollowUp()}</button
    >
  {/if}
</div>

{#if open}
  <Modal closeModal={() => (open = false)} ariaLabel={$LL.sprintReviewFollowUp()}>
    <div class="space-y-4 pt-8">
      <RichText html={entry.content} class="text-gray-800 dark:text-gray-200" />
      <div>
        <h3 class="mb-2 text-lg text-gray-700 dark:text-gray-300">{$LL.actionItem()}</h3>
        <RetroActionForm
          draft={{ text: said.slice(0, 2000) }}
          {users}
          submitLabel={$LL.sprintReviewActionAdd()}
          onsubmit={addAction}
        />
      </div>
      <SessionWorkItemForm records="feedback" recordId={entry.id} />
      <IssueLinks
        records="feedback"
        recordId={entry.id}
        draft={() => ({ title: said.split('\n')[0], description: said })}
      />
      <div class="flex justify-end">
        <HollowButton color="blue" onClick={() => (open = false)}>{$LL.close()}</HollowButton>
      </div>
    </div>
  </Modal>
{/if}
