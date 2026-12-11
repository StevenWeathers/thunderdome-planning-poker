<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { RetroAction, RetroActionComment, RetroUser } from '../../types/retro';
  import type { UserDisplay } from '../../types/user';
  import CommentsHeader from '../comments/CommentsHeader.svelte';
  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import type { EmojiPickerItem } from '../global/emoji-picker';
  import { useMentionable } from './mentionable';
  import { useCommentModerator } from './commentModerator';

  interface Props {
    toggleComments?: any;
    item?: RetroAction;
    users?: RetroUser[];

    sendSocketEvent?: any;
  }

  let {
    toggleComments = () => {},
    item = {
      id: '',
      comments: [] as RetroActionComment[],
    } as RetroAction,
    users = [] as RetroUser[],

    sendSocketEvent = (event: string, value: any) => {},
  }: Props = $props();

  const mentionable = useMentionable();
  // a facilitator or an admin of the retro's team may edit and delete anyone's comments
  const moderatesComments = useCommentModerator();

  // everyone who joined the retro, and its team, who can all be named and mentioned whether they are there or not
  const people = $derived.by(() => {
    const everyone = new Map<string, { id: string; name: string }>();
    for (const person of [...users, ...(mentionable?.() ?? [])]) {
      everyone.set(person.id, { id: person.id, name: person.name });
    }

    return [...everyone.values()];
  });

  const userMap: Map<string, UserDisplay> = $derived(
    users.reduce((prev, cur) => {
      prev.set(cur.id, {
        id: cur.id,
        name: cur.name,
        avatar: cur.avatar,
        gravatarHash: cur.gravatarHash,
        pictureUrl: cur.pictureUrl || '',
      });
      return prev;
    }, new Map<string, UserDisplay>(people.map(person => [person.id, { ...person, pictureUrl: '' }]))),
  );

  function handleCreate(commentText: string, parentId?: string) {
    sendSocketEvent(
      'item_comment_add',
      JSON.stringify({
        item_id: item.id,
        comment: commentText,
        parent_id: parentId ?? "",
      }),
    );
  }

  const handleCommentDelete = (commentId: string) => {
    sendSocketEvent(
      'item_comment_delete',
      JSON.stringify({
        comment_id: commentId,
      }),
    );
  };

  const handleCommentEdit = (commentId: string, comment: string) => {
    sendSocketEvent(
      'item_comment_edit',
      JSON.stringify({
        comment_id: commentId,
        comment,
      }),
    );
  };

  const handleReactionToggle = (commentId: string, reaction: EmojiPickerItem & { currentUserReactionId?: string }) => {
    if (reaction.currentUserReactionId) {
      sendSocketEvent(
        'item_comment_reaction_delete',
        JSON.stringify({
          reaction_id: reaction.currentUserReactionId,
        }),
      );

      return;
    }

    sendSocketEvent(
      'item_comment_reaction_add',
      JSON.stringify({
        comment_id: commentId,
        reaction: reaction.value,
      }),
    );
  };
</script>

<Modal closeModal={toggleComments} widthClasses="md:w-2/3 lg:w-3/5 xl:w-1/2" ariaLabel={$LL.modalRetroItemComments()}>
  <div
    class="mt-6 dark:text-gray-300 flex flex-col gap-3 bg-gray-50 dark:bg-gray-700/30 rounded-xl p-4 pt-2 border border-gray-200/50 dark:border-gray-600/30"
  >
    <CommentsHeader commentsCount={item.comments.length} />
    <ThreadedComments
      comments={item.comments}
      {userMap}
      {people}
      emptyText={$LL.retroItemCommentsEmpty()}
      isAdmin={moderatesComments()}
      onCreate={handleCreate}
      onEdit={handleCommentEdit}
      onDelete={handleCommentDelete}
      onReaction={handleReactionToggle}
    />
  </div>
</Modal>
