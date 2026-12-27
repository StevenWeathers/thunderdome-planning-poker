<script lang="ts">
  import type { Snippet } from 'svelte';

  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import { provideViewOnly } from '../global/viewOnly';
  import LL from '../../i18n/i18n-svelte';

  import type { EmojiPickerItem } from '../global/emoji-picker';
  import type { LinkFinder } from '../forms/linkTargets';
  import type { SprintReviewFeedback, SprintReviewUser } from '../../types/sprintreview';
  import type { UserDisplay } from '../../types/user';

  interface Props {
    title: string;
    /** empty for feedback on the whole review */
    itemId: string;
    feedback: SprintReviewFeedback[];
    /** those who joined, to show who wrote what */
    users?: SprintReviewUser[];
    /** who can be mentioned by typing @ */
    people?: { id: string; name: string }[];
    findLinks?: LinkFinder;
    facilitator: boolean;
    readOnly: boolean;
    /** returns false when it could not be sent, so what was typed is kept */
    send: (type: string, value: object) => boolean;
    /** what was made of an entry, and the way to make more */
    followUp?: Snippet<[SprintReviewFeedback]>;
  }

  let {
    title,
    itemId,
    feedback,
    users = [],
    people = [],
    findLinks,
    facilitator,
    readOnly,
    send,
    followUp,
  }: Props = $props();

  // a completed review takes no changes at all
  provideViewOnly(() => readOnly);

  const entries = $derived(feedback.filter(entry => entry.itemId === itemId));

  const comments = $derived(
    entries.map(entry => ({
      id: entry.id,
      user_id: entry.userId,
      comment: entry.content,
      created_date: entry.createdDate,
      updated_date: entry.updatedDate,
      parent_id: entry.parentId || null,
      reactions: entry.reactions.map(reaction => ({
        id: reaction.id,
        reaction: reaction.reaction,
        user_id: reaction.userId,
      })),
    })),
  );

  // someone who left is no longer among the users, their feedback still says their name
  const userMap = $derived(
    new Map<string, UserDisplay>([
      ...entries.map(entry => [entry.userId, { id: entry.userId, name: entry.userName }] as [string, UserDisplay]),
      ...users.map(person => [person.id, person] as [string, UserDisplay]),
    ]),
  );

  const sent = (type: string, value: object) => (send(type, value) ? undefined : Promise.reject(new Error('not sent')));

  function react(feedbackId: string, option: EmojiPickerItem & { currentUserReactionId?: string }) {
    if (option.currentUserReactionId) {
      send('reaction_remove', { reactionId: option.currentUserReactionId });
      return;
    }
    send('reaction_add', { feedbackId, reaction: option.value });
  }
</script>

<section class="space-y-3" aria-label={title} data-testid="sprint-review-feedback">
  <h3 class="text-lg font-bold dark:text-white">{title}</h3>
  <ThreadedComments
    {comments}
    {userMap}
    {people}
    {findLinks}
    {readOnly}
    isAdmin={facilitator}
    emptyText={$LL.sprintReviewNoFeedback()}
    onCreate={(content, parentId) => sent('feedback_add', { itemId, content, parentId })}
    onEdit={(feedbackId, content) => sent('feedback_edit', { feedbackId, content })}
    onDelete={feedbackId => send('feedback_delete', { feedbackId })}
    onReaction={react}
    footer={followUp ? footer : undefined}
  />
</section>

{#snippet footer(comment: { id: string })}
  {@const entry = entries.find(candidate => candidate.id === comment.id)}
  {#if entry}
    {@render followUp?.(entry)}
  {/if}
{/snippet}

