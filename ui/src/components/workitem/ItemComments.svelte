<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import RichText from './RichText.svelte';
  import CommentEditor from './CommentEditor.svelte';
  import EmojiPicker from '../global/EmojiPicker.svelte';
  import { DEVELOPER_REACTION_OPTIONS, type EmojiPickerItem } from '../global/emoji-picker';
  import { projectImageUploader } from './uploadImage';
  import { linkFinder } from '../forms/linkTargets';
  import { apiErrorCode } from './itemLookups';
  import { formatAge } from '../../dateUtils';
  import { user } from '../../stores';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemComment } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** project admins may delete anyone's comment */
    isAdmin?: boolean;
    /** an archived item takes no new or changed comments, they can still be deleted */
    readOnly?: boolean;
    /** who can be mentioned */
    people?: { id: string; name: string }[];
    /** changes when the comments may have been changed by someone else, to read them again */
    version?: number;
    /** after a comment or reply is saved */
    onSaved?: () => void;
    /** whether there is typing in a comment or reply that isn't posted */
    onDirty?: (dirty: boolean) => void;
  }

  let {
    xfetch,
    notifications,
    projectPrefix,
    itemId,
    isAdmin = false,
    readOnly = false,
    people = [],
    version = 0,
    onSaved = () => {},
    onDirty = () => {},
  }: Props = $props();

  const commentsPrefix = $derived(`${projectPrefix}/items/${itemId}/comments`);
  const uploadImage = $derived(projectImageUploader(xfetch, notifications, projectPrefix));
  const findLinks = $derived(linkFinder(xfetch));

  // mentioning yourself notifies no one, so it isn't offered
  const mentionable = $derived(people.filter(person => person.id !== $user.id));

  let comments = $state<ItemComment[]>([]);
  let loaded = $state(false);
  // each editor opens and closes on its own, so that opening one doesn't throw away what is typed in another
  let composing = $state(false);
  let replying = $state<Record<string, boolean>>({});
  let editing = $state<Record<string, boolean>>({});
  let removeId = $state<string | null>(null);

  const count = $derived(
    comments.reduce((total, comment) => total + (comment.isDeleted ? 0 : 1) + comment.replies.length, 0),
  );
  const nameOf = (comment: ItemComment) =>
    comment.author?.name ?? (comment.importedAuthor || $LL.commentDeletedUser());

  // the editors with typing in them
  const unsaved = new Set<string>();
  function setDirty(editor: string, dirty: boolean) {
    if (dirty) {
      unsaved.add(editor);
    } else {
      unsaved.delete(editor);
    }
    onDirty(unsaved.size > 0);
  }

  function getComments() {
    return xfetch(commentsPrefix)
      .then(res => res.json())
      .then(result => {
        comments = result.data;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.commentsError());
      });
  }

  function save(url: string, method: string, body: Record<string, string>, done: () => void) {
    return xfetch(url, { method, body })
      .then(() => {
        done();
        onSaved();
        return getComments();
      })
      .catch(async error => {
        const code = await apiErrorCode(error);
        if (code === 'COMMENT_EMPTY') {
          notifications.danger($LL.commentEmpty());
        } else if (code === 'REQUEST_TOO_LARGE') {
          notifications.danger($LL.commentTooLarge());
        } else {
          notifications.danger($LL.commentSaveError());
        }
        throw error;
      })
      .catch(() => {});
  }

  type ReactionOption = EmojiPickerItem & { currentUserReactionId?: string };

  // the emoji offered, and any others that were reacted with through the API, each counted with who reacted
  function reactionOptions(comment: ItemComment): ReactionOption[] {
    const offered = DEVELOPER_REACTION_OPTIONS.map(option => option.value);
    const others = [...new Set(comment.reactions.map(reaction => reaction.reaction))]
      .filter(value => !offered.includes(value))
      .map((value, index) => ({ key: `other-${index}`, value, label: value }));

    return [...DEVELOPER_REACTION_OPTIONS, ...others].map(option => {
      const matching = comment.reactions.filter(reaction => reaction.reaction === option.value);
      const own = matching.find(reaction => reaction.userId === $user.id);

      return {
        ...option,
        count: matching.length,
        title: matching.map(reaction => reaction.userName).join(', '),
        selected: own !== undefined,
        currentUserReactionId: own?.id,
        // the picker adds, the reaction under it takes back
        pickerDisabled: own !== undefined,
      };
    });
  }

  function toggleReaction(comment: ItemComment, option: ReactionOption) {
    const url = `${commentsPrefix}/${comment.id}/reactions`;
    const request = option.currentUserReactionId
      ? xfetch(`${url}/${option.currentUserReactionId}`, { method: 'DELETE' })
      : xfetch(url, { method: 'POST', body: { reaction: option.value } });

    return request.catch(() => notifications.danger($LL.commentReactionError())).then(getComments);
  }

  function handleDelete() {
    const id = removeId;
    removeId = null;

    xfetch(`${commentsPrefix}/${id}`, { method: 'DELETE' })
      .then(getComments)
      .catch(() => {
        notifications.danger($LL.commentDeleteError());
      });
  }

  /** opens the box for a new comment */
  export function compose() {
    composing = true;
  }

  onMount(getComments);

  let seen = untrack(() => version);
  $effect(() => {
    if (version !== seen) {
      seen = version;
      getComments();
    }
  });

  const actionClass =
    'text-sm font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200';
</script>

{#snippet entry(comment: ItemComment, reply: boolean)}
  <article
    aria-label={comment.isDeleted ? $LL.commentDeleted() : $LL.commentBy({ name: nameOf(comment) })}
    data-testid="comment"
  >
    {#if comment.isDeleted}
      <p class="italic text-gray-500 dark:text-gray-400">{$LL.commentDeleted()}</p>
    {:else}
      <header class="flex flex-wrap items-center gap-2 text-sm">
        {#if comment.author}
          <UserAvatar
            warriorId={comment.author.id}
            avatar={comment.author.avatar}
            gravatarHash={comment.author.gravatarHash}
            pictureUrl={comment.author.pictureUrl}
            userName={comment.author.name}
            width={28}
            class="h-7 w-7 rounded-full"
          />
        {/if}
        <span class="font-semibold">{nameOf(comment)}</span>
        <time class="text-gray-500 dark:text-gray-400" datetime={comment.createdAt}>
          {formatAge(comment.createdAt, $locale)}
        </time>
        {#if comment.isEdited}
          <span class="text-gray-500 dark:text-gray-400">({$LL.commentEdited()})</span>
        {/if}
      </header>
    {/if}

    {#if editing[comment.id] && !readOnly}
      <div class="mt-2">
        <CommentEditor
          content={comment.content}
          label={$LL.commentLabel()}
          submitLabel={$LL.updateComment()}
          onSubmit={content =>
            save(`${commentsPrefix}/${comment.id}`, 'PUT', { content }, () => delete editing[comment.id])}
          onCancel={() => delete editing[comment.id]}
          onDirty={dirty => setDirty(`edit:${comment.id}`, dirty)}
          {uploadImage}
          people={mentionable}
          {findLinks}
        />
      </div>
    {:else if !comment.isDeleted}
      <RichText html={comment.content} testid="comment-content" />
      {#if comment.reactions.length || !readOnly}
        <div class="mt-2" data-testid="comment-reactions">
          <EmojiPicker
            options={reactionOptions(comment)}
            disabled={readOnly}
            onToggle={option => toggleReaction(comment, option as ReactionOption)}
            toggleAriaLabel={$LL.commentReactionPicker()}
            toggleTestId="comment-reaction-picker-toggle"
            popoverTestId="comment-reaction-picker-popover"
          />
        </div>
      {/if}
      <div class="flex gap-4">
        {#if !reply && !readOnly}
          <button type="button" class={actionClass} onclick={() => (replying[comment.id] = true)}>
            {$LL.commentReply()}
          </button>
        {/if}
        {#if comment.author?.id === $user.id && !readOnly}
          <button type="button" class={actionClass} onclick={() => (editing[comment.id] = true)}>
            {$LL.edit()}
          </button>
        {/if}
        {#if comment.author?.id === $user.id || isAdmin}
          <button type="button" class={actionClass} onclick={() => (removeId = comment.id)}>
            {$LL.delete()}
          </button>
        {/if}
      </div>
    {/if}
  </article>
{/snippet}

<section class="mt-8" aria-labelledby="item-comments" data-testid="item-comments">
  <!-- the tab above names these to the eye -->
  <h2 id="item-comments" class="sr-only">
    {$LL.comments()}
    {#if loaded}<span class="text-gray-500 dark:text-gray-400">{count}</span>{/if}
  </h2>

  <ul class="space-y-4">
    {#each comments as comment (comment.id)}
      <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
        {@render entry(comment, false)}

        {#if comment.replies.length || (replying[comment.id] && !readOnly)}
          <!-- replies sit in from their comment, behind a line and on a panel, so that a thread reads as one -->
          <ul
            class="mt-3 ms-4 space-y-3 border-s-4 border-blue-300 ps-4 sm:ms-8 dark:border-sky-600"
            data-testid="comment-replies"
          >
            {#each comment.replies as reply (reply.id)}
              <li class="rounded-md bg-gray-50 p-3 dark:bg-gray-900/60" data-testid="comment-reply">
                {@render entry(reply, true)}
              </li>
            {/each}
            {#if replying[comment.id] && !readOnly}
              <li>
                <CommentEditor
                  label={$LL.commentReplyLabel()}
                  submitLabel={$LL.commentPostReply()}
                  onSubmit={content =>
                    save(commentsPrefix, 'POST', { content, parentId: comment.id }, () => delete replying[comment.id])}
                  onCancel={() => delete replying[comment.id]}
                  onDirty={dirty => setDirty(`reply:${comment.id}`, dirty)}
                  {uploadImage}
                  people={mentionable}
                  {findLinks}
                />
              </li>
            {/if}
          </ul>
        {/if}
      </li>
    {/each}
  </ul>

  {#if loaded && !readOnly}
    <div class="mt-4">
      {#if composing}
        <CommentEditor
          label={$LL.commentLabel()}
          submitLabel={$LL.postComment()}
          onSubmit={content => save(commentsPrefix, 'POST', { content }, () => (composing = false))}
          onCancel={() => (composing = false)}
          onDirty={dirty => setDirty('new', dirty)}
          {uploadImage}
          people={mentionable}
          {findLinks}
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
      confirmText={$LL.commentDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
</section>
