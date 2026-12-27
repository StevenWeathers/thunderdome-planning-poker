<script lang="ts">
  import { GripVertical, MessageSquare, Pencil, Trash2 } from '@lucide/svelte';
  import EmojiPicker from '../global/EmojiPicker.svelte';
  import { DEVELOPER_REACTION_OPTIONS, type EmojiPickerItem, type EmojiPickerOption } from '../global/emoji-picker';
  import ItemComments from './ItemComments.svelte';
  import ItemTags from './ItemTags.svelte';
  import MoveToGroup from './MoveToGroup.svelte';
  import CreateRiskFromItem from '../risk/CreateRiskFromItem.svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { useShowAuthors } from './showAuthors';
  import { user } from '../../stores';
  import type { Claimer } from '../../claims.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { RetroItem, RetroItemReaction } from '../../types/retro';

  interface Props {
    class?: string;
    phase?: string;
    item?: any;
    feedbackVisibility?: string;
    isFacilitator?: boolean;
    users?: any;
    columnColors?: any;
    sendSocketEvent?: any;
    // someone else is moving this card
    lockedBy?: Claimer | null;
    // groups this card can be moved to without dragging, other than its own
    moveTargets?: { id: string; label: string }[];
    canSplit?: boolean;
    onMove?: ((groupId: string) => void) | null;
    // a grip to drag by, so a swipe on a touch screen scrolls the page instead
    dragHandle?: boolean;
    children?: import('svelte').Snippet;
  }

  let {
    class: klass = '',
    phase = '',
    item = {
      id: '',
      type: '',
      content: '',
      comments: [],
      reactions: [],
      tags: [],
    },
    feedbackVisibility = 'visible',
    isFacilitator = false,
    users = [],
    columnColors = {},
    sendSocketEvent = (event: string, value: any) => {},
    lockedBy = null,
    moveTargets = [],
    canSplit = false,
    onMove = null,
    dragHandle = false,
    children,
  }: Props = $props();

  const viewOnly = useViewOnly();
  const showAuthors = useShowAuthors();
  const authorName = $derived(
    showAuthors() && item.userId ? (users as { id: string; name: string }[]).find(u => u.id === item.userId)?.name : undefined,
  );

  let showComments = $state(false);
  let selectedItem = $state<RetroItem | null>(null);

  // nobody can comment on or react to what they can't read, the author still can on their own
  const interactionsDisabled = $derived(
    phase === 'brainstorm' &&
      feedbackVisibility === 'hidden' &&
      item.userId !== $user.id,
  );
  // tags would hint at the content of feedback that is still hidden from this user
  const showTags = $derived(!interactionsDisabled || item.userId === $user.id);
  const canEditTags = $derived(!viewOnly() && isFacilitator && !interactionsDisabled);
  const itemReactions = $derived((item.reactions ?? []) as RetroItemReaction[]);
  const reactionSummary = $derived(
    DEVELOPER_REACTION_OPTIONS.map((option: EmojiPickerOption) => {
      const matchingReactions = itemReactions.filter(reaction => reaction.reaction === option.value);
      const currentUserReaction = matchingReactions.find(reaction => reaction.user_id === $user.id);

      return {
        ...option,
        count: matchingReactions.length,
        currentUserReactionId: currentUserReaction?.id,
        selected: currentUserReaction !== undefined,
        pickerDisabled: interactionsDisabled || currentUserReaction !== undefined,
      };
    }),
  );

  const toggleComments = (item: RetroItem | null) => () => {
    showComments = !showComments;
    selectedItem = item;
  };

  // authors change their own feedback while brainstorming, after that only a facilitator can change any of it
  const canChange = $derived(
    !viewOnly() &&
      (phase === 'brainstorm'
        ? item.userId === $user.id
        : ['group', 'vote', 'discuss', 'action'].includes(phase) && isFacilitator),
  );
  let editing = $state(false);
  let draft = $state('');

  const startEdit = () => {
    draft = item.content;
    editing = true;
  };

  const cancelEdit = () => {
    editing = false;
  };

  const saveEdit = (e: Event) => {
    e.preventDefault();
    const content = draft.trim();
    if (content === '') {
      return;
    }
    if (content !== item.content) {
      // a failed send keeps the form open so the edit isn't lost
      if (sendSocketEvent('update_item', JSON.stringify({ id: item.id, content })) === false) {
        return;
      }
    }
    editing = false;
  };

  const handleDelete = () => {
    sendSocketEvent(
      `delete_item`,
      JSON.stringify({
        id: item.id,
        type: item.type,
        phase,
      }),
    );
  };

  const handleReactionToggle = (reaction: EmojiPickerItem & { currentUserReactionId?: string }) => {
    if (reaction.currentUserReactionId) {
      sendSocketEvent(
        'item_reaction_delete',
        JSON.stringify({
          reaction_id: reaction.currentUserReactionId,
        }),
      );

      return;
    }

    sendSocketEvent(
      'item_reaction_add',
      JSON.stringify({
        item_id: item.id,
        reaction: reaction.value,
      }),
    );
  };

  const getTypeTagColors = (type: string) => {
    const typeColor = columnColors[type];
    switch (typeColor) {
      case 'green':
        return 'bg-green-300 text-green-800 dark:bg-green-600 dark:text-green-200';
      case 'red':
        return 'bg-red-300 text-red-800 dark:bg-red-600 dark:text-red-200';
      case 'blue':
        return 'bg-blue-300 text-blue-800 dark:bg-blue-600 dark:text-blue-200';
      case 'yellow':
        return 'bg-yellow-300 text-yellow-800 dark:bg-yellow-600 dark:text-yellow-200';
      case 'orange':
        return 'bg-orange-300 text-orange-800 dark:bg-orange-600 dark:text-orange-200';
      case 'teal':
        return 'bg-teal-300 text-teal-800 dark:bg-teal-600 dark:text-teal-200';
      case 'purple':
        return 'bg-purple-300 text-purple-800 dark:bg-purple-600 dark:text-purple-200';
      default:
        return 'bg-gray-300 text-gray-800 dark:bg-gray-600 dark:text-gray-200';
    }
  };
</script>

<!-- inert keeps everyone else from picking the card up by mouse, touch or keyboard while it is claimed -->
<div
  class="{klass} p-2 mb-3 border-s-4 border-gray-300 dark:border-gray-600 transition-all duration-200 ease-in-out hover:border-blue-500 dark:hover:border-sky-400 focus:outline focus:outline-2 focus:outline-indigo-500 dark:focus:outline-yellow-400"
  tabindex="-1"
  data-retro-stop="card"
  class:opacity-60={lockedBy}
  style:outline={lockedBy ? `2px solid ${lockedBy.color}` : undefined}
  inert={lockedBy ? true : undefined}
  data-testid="retro-feedback-item"
  data-itemid={item.id}
  data-claimed={lockedBy ? 'true' : undefined}
>
  {#if lockedBy}
    <span
      class="absolute -top-2.5 end-2 z-10 px-2 py-0.5 rounded text-xs font-semibold text-white shadow"
      style:background-color={lockedBy.color}
      role="status"
      data-testid="retro-item-claimed"
    >
      {$LL.retroItemBeingMoved({ name: lockedBy.name })}
    </span>
  {/if}
  <div class="flex items-center justify-between mb-1">
    <div class="flex items-center space-x-2">
      {#if dragHandle && !viewOnly()}
        <span
          class="retro-drag-handle inline-flex touch-none cursor-grab text-gray-500 dark:text-gray-400"
          title={$LL.retroDragHandle()}
          data-testid="retro-drag-handle"
        >
          <GripVertical class="w-5 h-5" aria-hidden="true" />
        </span>
      {/if}
      {#if phase !== 'brainstorm'}
        <span
          class="text-xs font-medium px-2 py-1 rounded-full {getTypeTagColors(item.type)}"
          data-testid="retro-feedback-item-type"
        >
          {item.type}
        </span>
      {/if}
      <button
        aria-label={$LL.retroCommentsCount({ count: item.comments?.length ?? 0 })}
        class="inline-block leading-none text-gray-700 dark:text-gray-300 hover:text-blue-500 dark:hover:text-sky-400 transition-colors duration-200"
        class:cursor-not-allowed={interactionsDisabled}
        onclick={toggleComments(item)}
        disabled={interactionsDisabled}
      >
        <MessageSquare class="inline w-4 h-4" />
        <span data-testid="retro-feedback-item-comments">{item.comments?.length ?? 0}</span>
      </button>
    </div>
    {#if canChange}
      <div class="flex items-center space-x-2">
        <button
          aria-label={$LL.retroEditFeedback()}
          onclick={startEdit}
          data-testid="retro-feedback-item-edit"
          class="inline-block leading-none text-gray-700 dark:text-gray-300 hover:text-blue-500 dark:hover:text-sky-400 transition-colors duration-200"
        >
          <Pencil class="w-5 h-5" />
        </button>
        <button
        aria-label={$LL.retroDeleteFeedback()}
        onclick={handleDelete}
        class="float-right inline-block leading-none text-gray-700 dark:text-gray-300 hover:text-red-500 dark:hover:text-red-400 transition-colors duration-200"
      >
        <Trash2 class="w-5 h-5" />
      </button>
      </div>
    {/if}
  </div>
  {#if editing}
    <form onsubmit={saveEdit} class="space-y-2" data-testid="retro-feedback-item-edit-form">
      <textarea
        bind:value={draft}
        aria-label={$LL.retroFeedbackContentLabel()}
        data-testid="retro-feedback-item-edit-input"
        rows="3"
        class="w-full rounded border-2 border-gray-300 dark:border-gray-700 p-2 bg-gray-100 dark:bg-gray-900 dark:text-white focus:outline-none focus:border-indigo-500"
        required
      ></textarea>
      <div class="flex justify-end space-x-2">
        <button type="button" onclick={cancelEdit} data-testid="retro-feedback-item-edit-cancel" class="px-3 py-1 text-sm rounded border border-gray-300 dark:border-gray-600 dark:text-gray-300">
          {$LL.cancel()}
        </button>
        <button type="submit" data-testid="retro-feedback-item-edit-save" class="px-3 py-1 text-sm rounded bg-indigo-600 text-white hover:bg-indigo-700">
          {$LL.save()}
        </button>
      </div>
    </form>
  {:else}
  <p data-testid="retro-feedback-item-content" class="whitespace-pre-wrap break-words">
    {#if phase === 'brainstorm' && feedbackVisibility === 'hidden' && item.userId !== $user.id}
      <span class="italic">{$LL.retroFeedbackHidden()}</span>
    {:else}
      {item.content}
    {/if}
  </p>
  {#if authorName}
    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400" data-testid="retro-feedback-item-author">{authorName}</p>
  {/if}
  {/if}
  {#if showTags && (canEditTags || item.tags?.length)}
    <div class="mt-2">
      <ItemTags itemId={item.id} tags={item.tags ?? []} disabled={!canEditTags} {sendSocketEvent} />
    </div>
  {/if}
  <div class="mt-3 flex flex-wrap items-center gap-2" data-testid="retro-feedback-item-reactions">
    <EmojiPicker
      options={reactionSummary}
      disabled={interactionsDisabled || viewOnly()}
      onToggle={handleReactionToggle}
      toggleAriaLabel={$LL.commentReactionPicker()}
      toggleTestId="reaction-picker-toggle"
      popoverTestId="reaction-picker-popover"
    />
    <!-- not for feedback still hidden from this person -->
    {#if !interactionsDisabled}
      <span class="ms-auto">
        <CreateRiskFromItem itemId={item.id} title={item.content} />
      </span>
    {/if}
  </div>
  {#if onMove && !viewOnly()}
    <div class="mt-3">
      <MoveToGroup targets={moveTargets} {canSplit} {onMove} />
    </div>
  {/if}
  {@render children?.()}

  {#if showComments}
    <ItemComments toggleComments={toggleComments(null)} {item} {users} {sendSocketEvent} />
  {/if}
</div>
