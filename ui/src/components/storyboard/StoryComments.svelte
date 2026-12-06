<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import Comment from '../comments/Comment.svelte';
  import CommentsHeader from '../comments/CommentsHeader.svelte';
  import CommentEmptyState from '../comments/CommentEmptyState.svelte';
  import CommentForm from '../comments/CommentForm.svelte';
  import CommentEditor from '../workitem/CommentEditor.svelte';
  import type { EmojiPickerItem } from '../global/emoji-picker';
  import type { StoryboardStory, StoryComment } from '../../types/storyboard';
  import type { UserDisplay } from '../../types/user';
  import { useViewOnly } from '../global/viewOnly';
  import { threadComments } from './comments';

  interface Props {
    story: StoryboardStory;
    userMap?: Map<string, UserDisplay>;
    /** the people who can be mentioned by typing @ */
    people?: { id: string; name: string }[];
    /** facilitators may change what others wrote */
    isAdmin?: boolean;
    sendSocketEvent?: (event: string, value: string) => void;
  }

  let { story, userMap = new Map(), people = [], isAdmin = false, sendSocketEvent = () => {} }: Props = $props();

  const viewOnly = useViewOnly();

  const threads = $derived(threadComments(story.comments ?? []));
  // the comment being replied to, one at a time
  let replyingTo = $state<string | null>(null);
  const mentionable = $derived(people.filter(person => person.id !== $user.id));

  const handleSubmit = (comment: string) => {
    if (comment.trim() !== '') {
      sendSocketEvent('add_story_comment', JSON.stringify({ storyId: story.id, comment }));
    }
  };

  const handleReply = (parentId: string) => (comment: string) => {
    if (comment.trim() !== '') {
      sendSocketEvent('add_story_comment', JSON.stringify({ storyId: story.id, comment, parentId }));
    }
    replyingTo = null;

    return Promise.resolve();
  };

  const handleEdit = (commentId: string, data: { userId: string; comment: string }) => {
    sendSocketEvent('edit_story_comment', JSON.stringify({ commentId, comment: data.comment }));
  };

  const handleDelete = (commentId: string) => {
    sendSocketEvent('delete_story_comment', JSON.stringify({ commentId }));
  };

  const handleReaction = (commentId: string, reaction: EmojiPickerItem & { currentUserReactionId?: string }) => {
    if (reaction.currentUserReactionId) {
      sendSocketEvent('story_comment_reaction_delete', JSON.stringify({ reactionId: reaction.currentUserReactionId }));

      return;
    }
    sendSocketEvent('story_comment_reaction_add', JSON.stringify({ commentId, reaction: reaction.value }));
  };
</script>

{#snippet entry(comment: StoryComment, canReply: boolean)}
  <Comment
    rich
    {comment}
    {userMap}
    {isAdmin}
    {people}
    handleEdit={handleEdit}
    handleDelete={handleDelete}
    onReactionToggle={handleReaction}
    onReply={canReply ? id => (replyingTo = replyingTo === id ? null : id) : undefined}
  />
{/snippet}

<div
  class="flex flex-col gap-3 rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30"
>
  <CommentsHeader commentsCount={story.comments ? story.comments.length : 0} />

  {#if threads.length > 0}
    <div class="flex flex-col gap-3">
      {#each threads as thread (thread.comment.id)}
        <div class="flex flex-col gap-3" data-testid="comment-thread">
          {@render entry(thread.comment, true)}
          {#if thread.replies.length > 0 || (replyingTo === thread.comment.id && !viewOnly())}
            <!-- replies sit in from their comment, behind a line, so that a thread reads as one -->
            <div
              class="ms-4 flex flex-col gap-3 border-s-4 border-blue-300 ps-4 sm:ms-8 dark:border-sky-600"
              data-testid="comment-replies"
            >
              {#each thread.replies as reply (reply.id)}
                <div data-testid="comment-reply-item">
                  {@render entry(reply, false)}
                </div>
              {/each}
              {#if replyingTo === thread.comment.id && !viewOnly()}
                <CommentEditor
                  label={$LL.commentReplyLabel()}
                  submitLabel={$LL.commentPostReply()}
                  people={mentionable}
                  onSubmit={handleReply(thread.comment.id)}
                  onCancel={() => (replyingTo = null)}
                />
              {/if}
            </div>
          {/if}
        </div>
      {/each}
    </div>
  {:else}
    <CommentEmptyState description={$LL.storyboardStoryNoComments()} />
  {/if}

  <CommentForm rich people={mentionable} onSubmit={handleSubmit} />
</div>
