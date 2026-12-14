<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import CommentsHeader from '../comments/CommentsHeader.svelte';
  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import { provideViewOnly } from '../global/viewOnly';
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

  interface Props {
    // the API of the wiki, such as /api/teams/{id}/wiki
    path: string;
    pageId: string;
    canWrite: boolean;
    isAdmin: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { path, pageId, canWrite, isAdmin, xfetch, notifications }: Props = $props();

  // viewers read the comments, and change nothing
  provideViewOnly(() => !canWrite);

  let comments = $state.raw<WikiComment[]>([]);
  let people = $state.raw<{ id: string; name: string }[]>([]);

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
    xfetch(url, options)
      .then(load)
      .catch(() => notifications.danger($LL.wikiCommentError()));
  }
</script>

<section class="mt-8 border-t border-gray-300 pt-3 dark:border-gray-600" data-testid="wiki-comments">
  <CommentsHeader commentsCount={comments.length} title={$LL.comments()} />
  <ThreadedComments
    {comments}
    {userMap}
    {people}
    {isAdmin}
    emptyText={$LL.wikiCommentsEmpty()}
    onCreate={(comment, parentId) => change(commentsPath, { body: { comment, parentId } })}
    onEdit={(id, comment) => change(`${wiki}/comments/${id}`, { method: 'PUT', body: { comment } })}
    onDelete={id => change(`${wiki}/comments/${id}`, { method: 'DELETE' })}
    onReaction={(id, reaction) =>
      reaction.currentUserReactionId
        ? change(`${wiki}/comments/${id}/reactions/${reaction.currentUserReactionId}`, { method: 'DELETE' })
        : change(`${wiki}/comments/${id}/reactions`, { body: { reaction: reaction.value } })}
  />
</section>
