<script lang="ts">
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { formatAge } from '../../dateUtils';
  import UserAvatar from '../user/UserAvatar.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import EmojiPicker from '../global/EmojiPicker.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { DEVELOPER_REACTION_OPTIONS, type EmojiPickerItem } from '../global/emoji-picker';
  import RichText from '../workitem/RichText.svelte';
  import CommentEditor from '../workitem/CommentEditor.svelte';
  import CommentEmptyState from './CommentEmptyState.svelte';
  import { threadComments, type ThreadedComment } from './threads';
  import type { UserDisplay } from '../../types/user';

  type ReactionToggle = EmojiPickerItem & { currentUserReactionId?: string };

  interface Props {
    comments?: ThreadedComment[];
    userMap?: Map<string, UserDisplay>;
    /** the people who can be mentioned by typing @ */
    people?: { id: string; name: string }[];
    /** admins may edit and remove what others wrote */
    isAdmin?: boolean;
    emptyText: string;
    /** whether a comment can be replied to, off where comments have no threads */
    allowReplies?: boolean;
    /** comments can be read, reacted to, changed and removed but not added to */
    readOnly?: boolean;
    /** adds a comment, as a reply when given the comment it answers */
    onCreate: (html: string, parentId?: string) => void;
    onEdit: (commentId: string, html: string) => void;
    onDelete: (commentId: string) => void;
    /** adds the emoji, or removes the reaction the user already made */
    onReaction: (commentId: string, reaction: ReactionToggle) => void;
  }

  let {
    comments = [],
    userMap = new Map<string, UserDisplay>(),
    people = [],
    isAdmin = false,
    emptyText,
    allowReplies = true,
    readOnly = false,
    onCreate,
    onEdit,
    onDelete,
    onReaction,
  }: Props = $props();

  const viewOnly = useViewOnly();

  const threads = $derived(threadComments(comments));
  // mentioning yourself notifies no one, so it isn't offered
  const mentionable = $derived(people.filter(person => person.id !== $user.id));

  // each editor opens and closes on its own, so that opening one doesn't throw away what is typed in another
  let composing = $state(false);
  let replying = $state<Record<string, boolean>>({});
  let editing = $state<Record<string, boolean>>({});
  let removeId = $state<string | null>(null);

  const nameOf = (comment: ThreadedComment) => userMap.get(comment.user_id)?.name ?? $LL.commentDeletedUser();

  const reactionOptions = (comment: ThreadedComment) =>
    DEVELOPER_REACTION_OPTIONS.map(option => {
      const matching = (comment.reactions ?? []).filter(reaction => reaction.reaction === option.value);
      const own = matching.find(reaction => reaction.user_id === $user.id);

      return {
        ...option,
        count: matching.length,
        currentUserReactionId: own?.id,
        selected: own !== undefined,
        pickerDisabled: own !== undefined,
      };
    });

  const save = (action: () => void, done: () => void) => {
    action();
    done();

    return Promise.resolve();
  };

  const handleDelete = () => {
    const id = removeId;
    removeId = null;
    if (id) {
      onDelete(id);
    }
  };

  const actionClass =
    'text-sm font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200';
</script>

{#snippet entry(comment: ThreadedComment, reply: boolean)}
  <article aria-label={$LL.commentBy({ name: nameOf(comment) })} data-testid="comment" data-commentid={comment.id}>
    <header class="flex flex-wrap items-center gap-2 text-sm">
      <UserAvatar
        warriorId={comment.user_id}
        avatar={userMap.get(comment.user_id)?.avatar || ''}
        gravatarHash={userMap.get(comment.user_id)?.gravatarHash || ''}
        pictureUrl={userMap.get(comment.user_id)?.pictureUrl || ''}
        userName={nameOf(comment)}
        width={28}
        class="h-7 w-7 rounded-full"
      />
      <span class="font-semibold text-gray-900 dark:text-gray-100">{nameOf(comment)}</span>
      <time class="text-gray-500 dark:text-gray-400" datetime={comment.created_date}>
        {formatAge(comment.created_date, $locale)}
      </time>
      {#if comment.updated_date !== comment.created_date}
        <span class="text-gray-500 dark:text-gray-400">({$LL.commentEdited()})</span>
      {/if}
    </header>

    {#if editing[comment.id] && !viewOnly()}
      <div class="mt-2">
        <CommentEditor
          content={comment.comment}
          label={$LL.commentLabel()}
          submitLabel={$LL.updateComment()}
          people={mentionable}
          onSubmit={html => save(() => onEdit(comment.id, html), () => delete editing[comment.id])}
          onCancel={() => delete editing[comment.id]}
        />
      </div>
    {:else}
      <RichText html={comment.comment} testid="comment-content" />
      <div class="flex flex-wrap items-center gap-4">
        <div data-testid="comment-reactions">
          <EmojiPicker
            options={reactionOptions(comment)}
            disabled={viewOnly()}
            onToggle={option => onReaction(comment.id, option as ReactionToggle)}
            toggleAriaLabel={$LL.commentReactionPicker()}
            toggleTestId="comment-reaction-picker-toggle"
            popoverTestId="comment-reaction-picker-popover"
          />
        </div>
        {#if !viewOnly()}
          {#if !reply && allowReplies && !readOnly}
            <button
              type="button"
              class={actionClass}
              data-testid="comment-reply"
              onclick={() => (replying[comment.id] = true)}
            >
              {$LL.commentReply()}
            </button>
          {/if}
          {#if comment.user_id === $user.id || isAdmin}
            <button type="button" class={actionClass} onclick={() => (editing[comment.id] = true)}>
              {$LL.edit()}
            </button>
          {/if}
          {#if comment.user_id === $user.id || isAdmin}
            <button type="button" class={actionClass} onclick={() => (removeId = comment.id)}>
              {$LL.delete()}
            </button>
          {/if}
        {/if}
      </div>
    {/if}
  </article>
{/snippet}

<section aria-label={$LL.comments()} class="text-gray-900 dark:text-gray-200" data-testid="threaded-comments">
  {#if threads.length > 0}
    <ul class="space-y-4">
      {#each threads as thread (thread.comment.id)}
        <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="comment-thread">
          {@render entry(thread.comment, false)}

          {#if thread.replies.length || (replying[thread.comment.id] && !viewOnly())}
            <!-- replies sit in from their comment, behind a line and on a panel, so that a thread reads as one -->
            <ul
              class="mt-3 ms-4 space-y-3 border-s-4 border-blue-300 ps-4 sm:ms-8 dark:border-sky-600"
              data-testid="comment-replies"
            >
              {#each thread.replies as reply (reply.id)}
                <li class="rounded-md bg-gray-50 p-3 dark:bg-gray-900/60" data-testid="comment-reply-item">
                  {@render entry(reply, true)}
                </li>
              {/each}
              {#if replying[thread.comment.id] && !viewOnly()}
                <li>
                  <CommentEditor
                    label={$LL.commentReplyLabel()}
                    submitLabel={$LL.commentPostReply()}
                    people={mentionable}
                    onSubmit={html =>
                      save(
                        () => onCreate(html, thread.comment.id),
                        () => delete replying[thread.comment.id],
                      )}
                    onCancel={() => delete replying[thread.comment.id]}
                  />
                </li>
              {/if}
            </ul>
          {/if}
        </li>
      {/each}
    </ul>
  {:else}
    <CommentEmptyState description={emptyText} />
  {/if}

  {#if !viewOnly() && !readOnly}
    <div class="mt-4">
      {#if composing}
        <CommentEditor
          label={$LL.commentLabel()}
          submitLabel={$LL.postComment()}
          people={mentionable}
          onSubmit={html => save(() => onCreate(html), () => (composing = false))}
          onCancel={() => (composing = false)}
        />
      {:else}
        <button
          type="button"
          class="w-full rounded-lg border border-gray-300 bg-white px-4 py-3 text-start text-gray-500 hover:border-gray-400 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-400"
          data-testid="comment-add"
          onclick={() => (composing = true)}
        >
          {$LL.writeCommentPlaceholder()}
        </button>
      {/if}
    </div>
  {/if}

  {#if removeId}
    <DeleteConfirmation
      toggleDelete={() => (removeId = null)}
      {handleDelete}
      confirmText={$LL.commentDeleteThreadConfirm()}
      confirmBtnText={$LL.delete()}
      permanent={true}
    />
  {/if}
</section>
