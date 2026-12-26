<script lang="ts">
  // the threads of a board and its elements, beside the board
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import { linkFinder } from '../forms/linkTargets';
  import { provideViewOnly } from '../global/viewOnly';
  import { projectImageUploader } from '../workitem/uploadImage';
  import { elementKindName } from './sketchNames';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SketchboardComment } from '../../types/sketchboard';
  import type { SketchElement } from './sketchModel';
  import type { ThreadedComment } from '../comments/threads';
  import type { UserDisplay } from '../../types/user';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the board */
    boardPath: string;
    /** what is on the board now */
    elements: SketchElement[];
    comments: SketchboardComment[];
    /** the one element selected, whose threads are shown and which new comments are about */
    subject?: string | null;
    /** the comments can be read only */
    readOnly?: boolean;
    /** may delete anyone's comment */
    isAdmin?: boolean;
    /** reads the comments again */
    onChanged: () => unknown;
    /** selects what a thread is about */
    onShow: (targetId: string) => void;
    onClose: () => void;
  }

  let {
    xfetch,
    notifications,
    boardPath,
    elements,
    comments,
    subject = null,
    readOnly = false,
    isAdmin = false,
    onChanged,
    onShow,
    onClose,
  }: Props = $props();

  provideViewOnly(() => readOnly);

  const path = $derived(`${boardPath}/comments`);
  const findLinks = $derived(linkFinder(xfetch));
  const uploadImage = $derived(projectImageUploader(xfetch, notifications, boardPath));

  let people = $state.raw<{ id: string; name: string }[]>([]);
  let hideResolved = $state(true);
  // what is being written is about what was selected when it was started, whatever is clicked meanwhile
  let held = $state.raw<{ id: string | null } | null>(null);
  const about = $derived(held ? held.id : subject);

  const drawn = (id: string) => elements.find(el => el.id === id);

  /** what an element is called, as it is now or else as it was */
  function nameOf(id: string, type: string = '', text: string = '') {
    const found = drawn(id);
    const called = elementKindName($LL, found?.type ?? type);
    const label = (found ? (found.text ?? '') : text).split('\n')[0].trim();

    return label ? `${called} “${label}”` : called;
  }

  const shown = $derived.by(() => {
    const roots = new Set(
      comments
        .filter(c => !c.parent_id && (!hideResolved || !c.resolvedAt) && (!about || c.targetId === about))
        .map(c => c.id),
    );

    return comments.filter(c => roots.has(c.parent_id || c.id));
  });

  const userMap = $derived(
    new Map<string, UserDisplay>(
      comments.map(c => [
        c.user_id,
        { id: c.user_id, name: c.user_name, avatar: c.avatar, gravatarHash: c.gravatarHash, pictureUrl: c.pictureUrl },
      ]),
    ),
  );

  /** makes a change and reads the comments again, saying when it couldn't be made */
  function change(url: string, method: string, body: Record<string, unknown> | undefined, failed: string) {
    return xfetch(url, { method, body }).then(
      () => onChanged(),
      error => {
        notifications.danger(failed);
        throw error;
      },
    );
  }

  const quietly = (made: Promise<unknown>) => void made.catch(() => {});

  onMount(() => {
    if (readOnly) return;
    xfetch(`${boardPath}/mentionable`)
      .then(res => res.json())
      .then(result => (people = result.data ?? []))
      // without them there is no one to mention, and comments work as before
      .catch(() => {});
  });
</script>

{#snippet thread(comment: ThreadedComment)}
  {@const found = comment as SketchboardComment}
  {#if found.targetId}
    {#if drawn(found.targetId)}
      <button
        type="button"
        class="mb-1 block text-start text-sm font-semibold text-blue-600 hover:underline dark:text-sky-400"
        data-testid="sketchboard-comment-about"
        onclick={() => onShow(found.targetId)}
      >
        {$LL.sketchAbout({ name: nameOf(found.targetId) })}
      </button>
    {:else}
      <p class="mb-1 text-sm italic text-gray-500 dark:text-gray-400" data-testid="sketchboard-comment-about">
        {$LL.sketchAboutDeleted({ name: nameOf(found.targetId, found.targetType, found.targetText) })}
      </p>
    {/if}
  {/if}
{/snippet}

<aside
  class="flex max-h-[80vh] w-full shrink-0 flex-col overflow-hidden rounded-lg border border-gray-300 bg-gray-50 lg:w-80 dark:border-gray-700 dark:bg-gray-900"
  aria-label={$LL.sketchComments()}
  data-testid="sketchboard-comments-panel"
>
  <div class="space-y-1 border-b border-gray-300 p-3 text-gray-800 dark:border-gray-700 dark:text-gray-200">
    <div class="flex items-center justify-between gap-2">
      <h2 class="font-semibold">{$LL.sketchComments()}</h2>
      <button
        type="button"
        class="rounded p-1 hover:bg-gray-200 dark:hover:bg-gray-700"
        aria-label={$LL.sketchCloseComments()}
        onclick={onClose}
      >
        <X class="h-4 w-4" aria-hidden="true" />
      </button>
    </div>
    {#if !readOnly}
      <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="sketchboard-comment-subject">
        {$LL.sketchCommentAbout({ name: about && drawn(about) ? nameOf(about) : $LL.sketchWholeBoard() })}
      </p>
    {/if}
    <label class="flex items-center gap-2 text-sm">
      <input type="checkbox" bind:checked={hideResolved} />
      {$LL.sketchHideResolved()}
    </label>
  </div>
  <div class="min-h-0 flex-1 overflow-y-auto p-2">
    <ThreadedComments
      comments={shown}
      {userMap}
      {people}
      {findLinks}
      {uploadImage}
      about={thread}
      {isAdmin}
      ownEditsOnly
      emptyText={$LL.sketchNoComments()}
      onComposing={open => (held = open ? { id: subject } : null)}
      onCreate={(comment, parentId) =>
        change(
          path,
          'POST',
          parentId ? { comment, parentId } : { comment, targetId: about && drawn(about) ? about : '' },
          $LL.commentSaveError(),
        )}
      onEdit={(id, comment) => change(`${path}/${id}`, 'PUT', { comment }, $LL.commentSaveError())}
      onDelete={id => quietly(change(`${path}/${id}`, 'DELETE', undefined, $LL.commentDeleteError()))}
      onResolve={(id, resolved) =>
        quietly(change(`${path}/${id}/resolved`, 'PUT', { resolved }, $LL.commentSaveError()))}
      onReaction={(id, reaction) =>
        quietly(
          reaction.currentUserReactionId
            ? change(
                `${path}/${id}/reactions/${reaction.currentUserReactionId}`,
                'DELETE',
                undefined,
                $LL.commentReactionError(),
              )
            : change(`${path}/${id}/reactions`, 'POST', { reaction: reaction.value }, $LL.commentReactionError()),
        )}
    />
  </div>
</aside>
