<script lang="ts">
  import type { Snippet } from 'svelte';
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
  import type { LinkFinder } from '../forms/linkTargets';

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
    /** stores an image and gives its URL, images can't be added without it */
    uploadImage?: (file: File) => Promise<string>;
    /** finds the work items, retros, storyboards and poker games to link to */
    findLinks?: LinkFinder;
    /** what a thread is about, shown above the comment that starts it */
    about?: Snippet<[ThreadedComment]>;
    /** what follows each comment and reply */
    footer?: Snippet<[ThreadedComment]>;
    /** others' comments can be removed by an admin but not changed */
    ownEditsOnly?: boolean;
    /** told when the box for a new comment opens and closes */
    onComposing?: (open: boolean) => void;
    /** adds a comment, as a reply when given the comment it answers. A promise keeps the text until it is saved. */
    onCreate: (html: string, parentId?: string) => void | Promise<unknown>;
    onEdit: (commentId: string, html: string) => void | Promise<unknown>;
    onDelete: (commentId: string) => void;
    /** adds the emoji, or removes the reaction the user already made */
    onReaction: (commentId: string, reaction: ReactionToggle) => void;
    /** marks the thread a comment starts as done, or open again; the control is left out without it */
    onResolve?: (commentId: string, resolved: boolean) => void;
    /** threads whose text is gone from the page, which say so */
    unanchored?: Set<string>;
    /** the thread being read, which is marked */
    activeId?: string | null;
    /** moves to the text a thread is about; the control is left out without it */
    onShow?: (commentId: string) => void;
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
    onResolve,
    unanchored = new Set<string>(),
    activeId = null,
    onShow,
    findLinks,
    uploadImage,
    about,
    footer,
    ownEditsOnly = false,
    onComposing = () => {},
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

  const save = (action: () => void | Promise<unknown>, done: () => void) => {
    const saved = action();
    if (!saved) {
      done();

      return Promise.resolve();
    }

    // what couldn't be saved is left to try again, whoever gave the promise having said why
    return saved.then(done, () => {});
  };

  const compose = (open: boolean) => {
    composing = open;
    onComposing(open);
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

    {#if !reply && about}
      {@render about(comment)}
    {/if}
    {#if !reply && comment.anchor}
      <blockquote
        class="mt-2 border-s-4 border-yellow-400 bg-yellow-50 px-3 py-1 text-sm text-gray-700 dark:border-yellow-500 dark:bg-yellow-900/20 dark:text-gray-300"
        aria-label={$LL.wikiCommentQuoteLabel()}
        data-testid="comment-anchor"
      >
        <p class="line-clamp-3 break-words">{comment.anchor.quote}</p>
        {#if unanchored.has(comment.id)}
          <p class="mt-1 text-xs italic text-gray-500 dark:text-gray-400" data-testid="comment-unanchored">
            {$LL.wikiCommentUnanchored()}
          </p>
        {:else if onShow}
          <button
            type="button"
            class="mt-1 text-xs font-semibold text-blue-600 hover:underline dark:text-sky-400"
            data-testid="comment-show-in-page"
            onclick={() => onShow(comment.id)}
          >
            {$LL.wikiCommentShowInPage()}
          </button>
        {/if}
      </blockquote>
    {/if}
    {#if !reply && comment.resolvedAt}
      <p class="mt-2 text-sm font-semibold text-green-700 dark:text-green-400" data-testid="comment-resolved">
        {comment.resolvedByName
          ? $LL.wikiCommentResolvedBy({
              name: comment.resolvedByName,
              date: new Date(comment.resolvedAt).toLocaleString($locale),
            })
          : $LL.wikiCommentResolvedOn({ date: new Date(comment.resolvedAt).toLocaleString($locale) })}
      </p>
    {/if}

    {#if editing[comment.id] && !viewOnly()}
      <div class="mt-2">
        <CommentEditor
          content={comment.comment}
          label={$LL.commentLabel()}
          submitLabel={$LL.updateComment()}
          people={mentionable}
          {findLinks}
          {uploadImage}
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
          {#if !reply && onResolve}
            <button
              type="button"
              class={actionClass}
              data-testid="comment-resolve"
              onclick={() => onResolve(comment.id, !comment.resolvedAt)}
            >
              {comment.resolvedAt ? $LL.wikiCommentReopen() : $LL.wikiCommentResolve()}
            </button>
          {/if}
          {#if comment.user_id === $user.id || (isAdmin && !ownEditsOnly)}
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
    {@render footer?.(comment)}
  </article>
{/snippet}

<section aria-label={$LL.comments()} class="text-gray-900 dark:text-gray-200" data-testid="threaded-comments">
  {#if threads.length > 0}
    <ul class="space-y-4">
      {#each threads as thread (thread.comment.id)}
        <li
          class="rounded-lg bg-white p-4 shadow dark:bg-gray-800 {thread.comment.resolvedAt ? 'opacity-75' : ''} {activeId ===
          thread.comment.id
            ? 'ring-2 ring-orange-400'
            : ''}"
          data-testid="comment-thread"
          data-resolved={thread.comment.resolvedAt ? 'true' : 'false'}
        >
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
                    {findLinks}
                    {uploadImage}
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
          {findLinks}
          {uploadImage}
          onSubmit={html => save(() => onCreate(html), () => compose(false))}
          onCancel={() => compose(false)}
        />
      {:else}
        <button
          type="button"
          class="w-full rounded-lg border border-gray-300 bg-white px-4 py-3 text-start text-gray-500 hover:border-gray-400 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-400"
          data-testid="comment-add"
          onclick={() => compose(true)}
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
