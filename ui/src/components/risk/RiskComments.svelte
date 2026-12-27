<script lang="ts">
  import { onMount } from 'svelte';
  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import { linkFinder } from '../forms/linkTargets';
  import { provideViewOnly } from '../global/viewOnly';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RiskComment } from '../../types/risk';
  import type { UserDisplay } from '../../types/user';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of what the risk is registered in */
    apiPrefix: string;
    riskId: string;
    /** the comments can be read only */
    readOnly?: boolean;
  }

  let { xfetch, notifications, apiPrefix, riskId, readOnly = false }: Props = $props();

  let comments = $state.raw<RiskComment[]>([]);
  let people = $state.raw<{ id: string; name: string }[]>([]);
  // nothing is offered until the server says it may be
  let canComment = $state(false);
  let canModerate = $state(false);

  provideViewOnly(() => readOnly || !canComment);

  const path = $derived(`${apiPrefix}/risks/${riskId}/comments`);
  const findLinks = $derived(linkFinder(xfetch));

  const userMap = $derived(
    new Map<string, UserDisplay>(
      comments.map(c => [
        c.user_id,
        { id: c.user_id, name: c.user_name, avatar: c.avatar, gravatarHash: c.gravatarHash, pictureUrl: c.pictureUrl },
      ]),
    ),
  );

  function load() {
    return xfetch(path)
      .then(res => res.json())
      .then(result => {
        comments = result.data.comments;
        canComment = result.data.canComment;
        canModerate = result.data.canModerate;
      })
      .catch(() => notifications.danger($LL.riskCommentsLoadError()));
  }

  /** makes a change and reads the comments again, saying when it couldn't be made */
  function change(url: string, method: string, body: Record<string, unknown> | undefined, failed: string) {
    return xfetch(url, { method, body }).then(
      () => load(),
      error => {
        notifications.danger(failed);
        throw error;
      },
    );
  }

  const quietly = (made: Promise<unknown>) => void made.catch(() => {});

  onMount(() => {
    load();
    xfetch(`${apiPrefix}/risk-owners`)
      .then(res => res.json())
      .then(result => (people = result.data ?? []))
      // without them there is no one to mention, and comments work as before
      .catch(() => {});
  });
</script>

<div data-testid="risk-comments">
  <h3 class="mb-2 text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.comments()}</h3>
  <ThreadedComments
    {comments}
    {userMap}
    {people}
    {findLinks}
    isAdmin={canModerate}
    ownEditsOnly
    emptyText={$LL.riskNoComments()}
    onCreate={(comment, parentId) =>
      change(path, 'POST', parentId ? { comment, parentId } : { comment }, $LL.commentSaveError())}
    onEdit={(id, comment) => change(`${path}/${id}`, 'PUT', { comment }, $LL.commentSaveError())}
    onDelete={id => quietly(change(`${path}/${id}`, 'DELETE', undefined, $LL.commentDeleteError()))}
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
