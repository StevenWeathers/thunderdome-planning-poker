<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import CommentsHeader from '../comments/CommentsHeader.svelte';
  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import type { RetroAction } from '../../types/retro';
  import type { UserDisplay } from '../../types/user';
  import type { TeamUser } from '../../types/team';
  import type { EmojiPickerItem } from '../global/emoji-picker';
  import { useMentionable, type Mentionable } from './mentionable';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    toggleComments?: () => void;
    getRetrosActions?: () => void;
    actions?: RetroAction[];
    users?: TeamUser[];
    selectedActionId: string;
    isAdmin?: boolean;
    // comments can be read but not added to
    readOnly?: boolean;
  }

  let {
    xfetch,
    notifications,
    toggleComments = () => {},
    getRetrosActions = () => {},
    actions = [] as RetroAction[],
    users = [] as TeamUser[],
    selectedActionId = '',
    isAdmin = false,
    readOnly = false,
  }: Props = $props();

  let selectedAction = $derived(actions && actions.find((action: RetroAction) => action.id === selectedActionId));

  // the retro page already knows who can be mentioned, anywhere else it is asked of the server
  const known = useMentionable();
  let fetched = $state<Mentionable[]>([]);
  let fetchedRetroId = $state('');

  $effect(() => {
    const retroId = selectedAction?.retroId ?? '';
    if (known || retroId === '' || fetchedRetroId === retroId) {
      return;
    }

    fetchedRetroId = retroId;

    xfetch(`/api/retros/${retroId}/mentionable`)
      .then(res => res.json())
      .then(function (result) {
        fetched = result.data ?? [];
      })
      .catch(function () {
        notifications.danger($LL.teamGetUsersError());
      });
  });

  // everyone who joined the retro, and its team, who can all be named and mentioned whether they are there or not
  const people = $derived(known ? known() : fetched);

  const userMap: Map<string, UserDisplay> = $derived(
    users.reduce(
      (prev, cur) => {
        prev.set(cur.id, {
          id: cur.id,
          name: cur.name,
          avatar: cur.avatar,
          gravatarHash: cur.gravatarHash,
          pictureUrl: cur.pictureUrl || '',
        });
        return prev;
      },
      new Map<string, UserDisplay>(people.map(person => [person.id, { ...person, pictureUrl: '' }])),
    ),
  );

  const commentsPath = $derived(`/api/retros/${selectedAction?.retroId}/actions/${selectedAction?.id}/comments`);

  function handleCreate(commentText: string, parentId?: string) {
    xfetch(commentsPath, { body: { comment: commentText, parentId: parentId ?? "" } })
      .then(res => res.json())
      .then(function () {
        getRetrosActions();
      })
      .catch(function () {
        notifications.danger($LL.retroActionCommentAddError());
      });
  }

  const handleCommentDelete = (commentId: string) => {
    xfetch(`${commentsPath}/${commentId}`, { method: 'DELETE' })
      .then(res => res.json())
      .then(function () {
        getRetrosActions();
      })
      .catch(function () {
        notifications.danger($LL.retroActionCommentDeleteError());
      });
  };

  const handleCommentEdit = (commentId: string, comment: string) => {
    xfetch(`${commentsPath}/${commentId}`, { body: { comment }, method: 'PUT' })
      .then(res => res.json())
      .then(function () {
        getRetrosActions();
      })
      .catch(function () {
        notifications.danger($LL.retroActionCommentAddError());
      });
  };

  const handleReactionToggle = (commentId: string, reaction: EmojiPickerItem & { currentUserReactionId?: string }) => {
    const base = `${commentsPath}/${commentId}/reactions`;
    const request = reaction.currentUserReactionId
      ? xfetch(`${base}/${reaction.currentUserReactionId}`, { method: 'DELETE' })
      : xfetch(base, { body: { reaction: reaction.value } });

    request
      .then(res => res.json())
      .then(function () {
        getRetrosActions();
      })
      .catch(function () {
        notifications.danger($LL.retroActionCommentReactionError());
      });
  };
</script>

<Modal closeModal={toggleComments} widthClasses="md:w-2/3 lg:w-3/5 xl:w-1/2" ariaLabel={$LL.modalRetroActionComments()}>
  <div
    class="mt-6 dark:text-gray-300 flex flex-col gap-3 bg-gray-50 dark:bg-gray-700/30 rounded-xl p-4 pt-2 border border-gray-200/50 dark:border-gray-600/30"
  >
    <CommentsHeader commentsCount={selectedAction?.comments?.length || 0} title={$LL.actionComments()} />
    <div data-testid="action-comments">
      <ThreadedComments
        comments={selectedAction?.comments ?? []}
        {userMap}
        {people}
        {isAdmin}
        {readOnly}
        emptyText={$LL.retroActionCommentsEmpty()}
        onCreate={handleCreate}
        onEdit={handleCommentEdit}
        onDelete={handleCommentDelete}
        onReaction={handleReactionToggle}
      />
    </div>
  </div>
</Modal>
