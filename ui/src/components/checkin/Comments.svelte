<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import type { UserDisplay } from '../../types/user';
  import LL from '../../i18n/i18n-svelte';
  import { MessageSquareMore } from '@lucide/svelte';
  import CommentsHeader from '../comments/CommentsHeader.svelte';
  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import type { EmojiPickerItem } from '../global/emoji-picker';

  interface Props {
    checkin?: any;
    userMap?: Map<string, UserDisplay>;
    isAdmin?: boolean;
    /** whether the comments start open, only read when the component is created */
    open?: boolean;
    handleCreate?: (checkinId: string, data: { comment: string; parentId?: string }) => void;
    handleEdit?: (checkinId: string, commentId: string, data: { comment: string }) => void;
    handleDelete?: (checkinId: string, commentId: string) => void;
    /** adds the emoji, or removes the reaction the user already made */
    handleReaction?: (
      checkinId: string,
      commentId: string,
      reaction: EmojiPickerItem & { currentUserReactionId?: string },
    ) => void;
  }

  let {
    checkin = {},
    userMap = new Map<string, UserDisplay>(),
    isAdmin = false,
    open = false,
    handleCreate = () => {},
    handleEdit = () => {},
    handleDelete = () => {},
    handleReaction = () => {},
  }: Props = $props();

  // svelte-ignore state_referenced_locally
  let showComments = $state(open);

  // the team can all be mentioned, as the check-in is theirs
  const people = $derived([...userMap.values()].map(person => ({ id: person.id, name: person.name })));

  function toggleComments() {
    showComments = !showComments;
  }
</script>

<div class="space-y-4">
  <button
    onclick={toggleComments}
    class="group inline-flex items-center gap-2 rounded-full border border-gray-200 bg-white px-3 py-1.5 text-sm text-gray-600 transition-colors duration-200 hover:border-blue-200 hover:text-blue-600 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-300 dark:hover:border-blue-500/50 dark:hover:text-blue-400 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800"
    aria-expanded={showComments}
    aria-haspopup="dialog"
    data-testid="checkin-comments-toggle"
  >
    <MessageSquareMore class="h-4 w-4" />
    <span class="font-medium leading-none text-gray-900 dark:text-white">{checkin.comments.length}</span>
    <span class="leading-none">{checkin.comments.length === 1 ? $LL.comment() : $LL.comments()}</span>
    <span class="sr-only">
      {showComments
        ? `Hide ${checkin.comments.length === 1 ? $LL.comment() : $LL.comments()}`
        : `Show ${checkin.comments.length === 1 ? $LL.comment() : $LL.comments()}`}
    </span>
  </button>

  {#if showComments}
    <Modal
      closeModal={toggleComments}
      widthClasses="md:w-2/3 lg:w-3/5 xl:w-1/2"
      ariaLabel={`${$LL.checkIn()} ${$LL.comments()}`}
    >
      <div
        class="mt-6 flex flex-col gap-2 rounded-xl border border-gray-200/50 bg-gray-50 p-4 pt-2 dark:border-gray-600/30 dark:bg-gray-700/30 dark:text-gray-300"
      >
        <CommentsHeader commentsCount={checkin.comments.length} title={$LL.comments()} />
        <ThreadedComments
          comments={checkin.comments}
          {userMap}
          {people}
          {isAdmin}
          emptyText={$LL.checkinCommentsEmpty()}
          onCreate={(comment, parentId) => handleCreate(checkin.id, { comment, parentId })}
          onEdit={(commentId, comment) => handleEdit(checkin.id, commentId, { comment })}
          onDelete={commentId => handleDelete(checkin.id, commentId)}
          onReaction={(commentId, reaction) => handleReaction(checkin.id, commentId, reaction)}
        />
      </div>
    </Modal>
  {/if}
</div>
