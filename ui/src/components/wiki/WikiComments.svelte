<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import CommentsHeader from '../comments/CommentsHeader.svelte';
  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import CommentEditor from '../workitem/CommentEditor.svelte';
  import { provideViewOnly } from '../global/viewOnly';
  import {
    anchorOfRange,
    canHighlight,
    clearHighlights,
    findAnchors,
    highlight,
    type CommentAnchor,
  } from './commentAnchors';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ThreadedComment } from '../comments/threads';

  type WikiComment = ThreadedComment & {
    user_name: string;
    avatar: string;
    gravatarHash: string;
    pictureUrl: string;
  };

  type Filter = 'all' | 'open' | 'resolved';

  interface Props {
    // the API of the wiki, such as /api/teams/{id}/wiki
    path: string;
    pageId: string;
    canWrite: boolean;
    isAdmin: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** what holds the page as it is shown, where text that comments are about is marked and can be selected */
    bodyRoot?: HTMLElement;
    /** the page's body, which the text is found in again when it changes */
    bodyHtml?: string;
  }

  let { path, pageId, canWrite, isAdmin, xfetch, notifications, bodyRoot, bodyHtml = '' }: Props = $props();

  // viewers read the comments, and change nothing
  provideViewOnly(() => !canWrite);

  let comments = $state.raw<WikiComment[]>([]);
  let people = $state.raw<{ id: string; name: string }[]>([]);
  let filter = $state<Filter>('all');
  // what is selected in the page, and the text a comment being written is about
  let selection = $state.raw<{ anchor: CommentAnchor; top: number; left: number } | null>(null);
  let pending = $state.raw<CommentAnchor | null>(null);
  let activeId = $state<string | null>(null);
  let unanchored = $state.raw<Set<string>>(new Set());
  let ranges = new Map<string, Range>();
  let section: HTMLElement | undefined;

  // those who have written here are named by what they wrote
  const userMap = $derived(
    new Map(
      comments.map(comment => [
        comment.user_id,
        {
          id: comment.user_id,
          name: comment.user_name,
          avatar: comment.avatar,
          gravatarHash: comment.gravatarHash,
          pictureUrl: comment.pictureUrl,
        },
      ]),
    ),
  );

  // a reply is open or resolved with the thread it is in
  const resolvedThreads = $derived(new Set(comments.filter(c => !c.parent_id && c.resolvedAt).map(c => c.id)));
  const isResolved = (comment: WikiComment) => resolvedThreads.has(comment.parent_id ?? comment.id);
  const shown = $derived(filter === 'all' ? comments : comments.filter(c => (filter === 'resolved') === isResolved(c)));
  const counts = $derived({
    all: comments.filter(c => !c.parent_id).length,
    resolved: resolvedThreads.size,
  });

  const data = (url: string) => xfetch(url).then(res => res.json().then((result: any) => result.data));

  // Read once, as these are one page's comments. The page is taken away while it loads again, and what arrives after
  // that must not ask which page it was.
  const wiki = untrack(() => path);
  const commentsPath = untrack(() => `${path}/pages/${pageId}/comments`);

  function load() {
    data(commentsPath)
      .then(result => (comments = Array.isArray(result) ? result : []))
      .catch(() => notifications.danger($LL.wikiCommentsLoadError()));
  }

  onMount(() => {
    load();
    if (canWrite) {
      data(`${wiki}/mentionable`)
        .then(result => (people = Array.isArray(result) ? result : []))
        // comments are still written without mentions
        .catch(() => {});
    }
  });

  // what changed is read back, along with what others have written meanwhile
  function change(url: string, options: Parameters<ApiClient>[1]) {
    return xfetch(url, options)
      .then(load)
      .catch(() => {
        notifications.danger($LL.wikiCommentError());
        return Promise.reject();
      });
  }

  // a comment that couldn't be saved stays where it is written
const post = (comment: string, parentId?: string, anchor?: CommentAnchor) =>
    change(commentsPath, { body: { comment, parentId, anchor } });

  // open threads are marked in the page, and say so when their text is gone from it
  $effect(() => {
    const root = bodyRoot;
    // read, so that the text is looked for again when the page or the threads change
    bodyHtml;
    const anchored = comments.filter(c => !c.parent_id && c.anchor?.quote);
    if (!root || !canHighlight()) {
      ranges = new Map();
      unanchored = new Set();
      return;
    }
    const found = findAnchors(root, new Map(anchored.map(c => [c.id, c.anchor as CommentAnchor])));
    ranges = new Map([...found].filter((entry): entry is [string, Range] => entry[1] !== null));
    unanchored = new Set(anchored.filter(c => !found.get(c.id)).map(c => c.id));

    const open = anchored.filter(c => !c.resolvedAt && ranges.has(c.id));
    highlight(
      'wiki-comment',
      open.filter(c => c.id !== activeId).map(c => ranges.get(c.id)!),
    );
    const active = activeId ? ranges.get(activeId) : undefined;
    highlight('wiki-comment-active', active ? [active] : []);

    return () => clearHighlights('wiki-comment', 'wiki-comment-active');
  });

  // a click on marked text goes to its thread
  $effect(() => {
    const root = bodyRoot;
    if (!root) {
      return;
    }
    const onClick = () => {
      const caret = window.getSelection();
      if (!caret || !caret.isCollapsed || !caret.anchorNode) {
        return;
      }
      const hit = [...ranges].find(([, range]) => range.isPointInRange(caret.anchorNode!, caret.anchorOffset));
      if (hit) {
        show(hit[0]);
      }
    };
    root.addEventListener('click', onClick);

    return () => root.removeEventListener('click', onClick);
  });

  // text selected in the page can be commented on
  $effect(() => {
    const root = bodyRoot;
    if (!root || !canWrite) {
      selection = null;
      return;
    }
    const onSelect = () => {
      const current = window.getSelection();
      const range = current && current.rangeCount > 0 ? current.getRangeAt(0) : null;
      const anchor = range ? anchorOfRange(root, range) : null;
      if (!range || !anchor) {
        selection = null;
        return;
      }
      const box = range.getBoundingClientRect();
      selection = { anchor, top: box.bottom + 6, left: Math.max(8, Math.min(box.left, window.innerWidth - 200)) };
    };
    document.addEventListener('selectionchange', onSelect);

    return () => {
      document.removeEventListener('selectionchange', onSelect);
      selection = null;
    };
  });

  function show(id: string) {
    activeId = id;
    filter = filter === 'resolved' && !resolvedThreads.has(id) ? 'all' : filter;
    // after the thread is on screen
    requestAnimationFrame(() =>
      section?.querySelector(`[data-commentid="${id}"]`)?.scrollIntoView({ block: 'center', behavior: 'smooth' }),
    );
  }

  // the text of the page, brought into view from its thread
  function showInPage(id: string) {
    activeId = id;
    const range = ranges.get(id);
    if (range) {
      (range.startContainer.parentElement ?? bodyRoot)?.scrollIntoView({ block: 'center', behavior: 'smooth' });
    }
  }

  function startAnchored() {
    if (!selection) {
      return;
    }
    pending = selection.anchor;
    selection = null;
    window.getSelection()?.removeAllRanges();
    requestAnimationFrame(() => section?.scrollIntoView({ block: 'start', behavior: 'smooth' }));
  }

  const filters: { value: Filter; label: () => string; count: () => number }[] = [
    { value: 'all', label: () => $LL.wikiCommentFilterAll(), count: () => counts.all },
    { value: 'open', label: () => $LL.wikiCommentFilterOpen(), count: () => counts.all - counts.resolved },
    { value: 'resolved', label: () => $LL.wikiCommentFilterResolved(), count: () => counts.resolved },
  ];
</script>

<section
  bind:this={section}
  class="mt-8 border-t border-gray-300 pt-3 dark:border-gray-600"
  data-testid="wiki-comments"
>
  <CommentsHeader commentsCount={comments.length} title={$LL.comments()} />
  {#if counts.all > 0}
    <div class="mb-3 mt-2 flex flex-wrap gap-2" role="group" aria-label={$LL.wikiCommentFilter()}>
      {#each filters as option (option.value)}
        <button
          type="button"
          class="rounded-full border px-3 py-1 text-sm {filter === option.value
            ? 'border-blue-600 bg-blue-600 text-white dark:border-sky-500 dark:bg-sky-600'
            : 'border-gray-300 text-gray-700 hover:border-gray-400 dark:border-gray-600 dark:text-gray-300'}"
          aria-pressed={filter === option.value}
          data-testid="wiki-comment-filter-{option.value}"
          onclick={() => (filter = option.value)}
        >
          {option.label()} ({option.count()})
        </button>
      {/each}
    </div>
  {/if}

  {#if pending && canWrite}
    <div class="mb-4 space-y-2" data-testid="wiki-comment-anchored-form">
      <blockquote
        class="border-s-4 border-yellow-400 bg-yellow-50 px-3 py-1 text-sm text-gray-700 dark:border-yellow-500 dark:bg-yellow-900/20 dark:text-gray-300"
      >
        <span class="block text-xs font-semibold">{$LL.wikiCommentAbout()}</span>
        <span class="line-clamp-3 break-words">{pending.quote}</span>
      </blockquote>
      <CommentEditor
        label={$LL.commentLabel()}
        submitLabel={$LL.postComment()}
        {people}
        onSubmit={html =>
          post(html, undefined, pending!)
            .then(() => {
              pending = null;
            })
            .catch(() => {})}
        onCancel={() => (pending = null)}
      />
    </div>
  {/if}

  <ThreadedComments
    comments={shown}
    {userMap}
    {people}
    {isAdmin}
    {unanchored}
    {activeId}
    emptyText={filter === 'open' && comments.length > 0
      ? $LL.wikiCommentsNoOpen()
      : filter === 'resolved'
        ? $LL.wikiCommentsNoResolved()
        : $LL.wikiCommentsEmpty()}
    onCreate={(comment, parentId) => void post(comment, parentId).catch(() => {})}
    onEdit={(id, comment) => void change(`${wiki}/comments/${id}`, { method: 'PUT', body: { comment } }).catch(() => {})}
    onDelete={id => void change(`${wiki}/comments/${id}`, { method: 'DELETE' }).catch(() => {})}
    onReaction={(id, reaction) =>
      void (reaction.currentUserReactionId
        ? change(`${wiki}/comments/${id}/reactions/${reaction.currentUserReactionId}`, { method: 'DELETE' })
        : change(`${wiki}/comments/${id}/reactions`, { body: { reaction: reaction.value } })
      ).catch(() => {})}
    onResolve={(id, resolved) =>
      void change(`${wiki}/comments/${id}/resolved`, { method: 'PUT', body: { resolved } }).catch(() => {})}
    onShow={canHighlight() ? showInPage : undefined}
  />
</section>

{#if selection}
  <!-- the click doesn't take the selection away, which is what the comment is about -->
  <button
    type="button"
    class="fixed z-40 rounded-lg bg-blue-600 px-3 py-1.5 text-sm font-semibold text-white shadow-lg hover:bg-blue-700 dark:bg-sky-600"
    style="top: {selection.top}px; inset-inline-start: {selection.left}px"
    data-testid="wiki-comment-on-selection"
    onmousedown={event => event.preventDefault()}
    onclick={startAnchored}
  >
    {$LL.wikiCommentOnSelection()}
  </button>
{/if}
