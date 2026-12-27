<script lang="ts">
  import type { Snippet } from 'svelte';

  import EmojiPicker from '../global/EmojiPicker.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { DEVELOPER_REACTION_OPTIONS, type EmojiPickerItem } from '../global/emoji-picker';
  import LL from '../../i18n/i18n-svelte';

  import type { SprintReviewFeedback } from '../../types/sprintreview';

  interface Props {
    title: string;
    /** empty for feedback on the whole review */
    itemId: string;
    feedback: SprintReviewFeedback[];
    userId: string;
    facilitator: boolean;
    readOnly: boolean;
    /** returns false when it could not be sent, so what was typed is kept */
    send: (type: string, value: object) => boolean;
    /** what was made of an entry, and the way to make more */
    followUp?: Snippet<[SprintReviewFeedback]>;
  }

  let { title, itemId, feedback, userId, facilitator, readOnly, send, followUp }: Props = $props();

  let content = $state('');
  let editingId = $state('');
  let editing = $state('');

  const entries = $derived(feedback.filter(entry => entry.itemId === itemId));

  function add(event: Event) {
    event.preventDefault();
    if (content.trim() && send('feedback_add', { itemId, content })) {
      content = '';
    }
  }

  function saveEdit(event: Event) {
    event.preventDefault();
    if (editing.trim() && send('feedback_edit', { feedbackId: editingId, content: editing })) {
      editingId = '';
    }
  }

  function reactions(entry: SprintReviewFeedback) {
    return DEVELOPER_REACTION_OPTIONS.map(option => {
      const given = entry.reactions.filter(reaction => reaction.reaction === option.value);
      const mine = given.find(reaction => reaction.userId === userId);

      return {
        ...option,
        count: given.length,
        currentUserReactionId: mine?.id,
        selected: mine !== undefined,
        pickerDisabled: mine !== undefined,
      };
    });
  }

  function toggle(feedbackId: string, option: EmojiPickerItem & { currentUserReactionId?: string }) {
    if (option.currentUserReactionId) {
      send('reaction_remove', { reactionId: option.currentUserReactionId });
      return;
    }
    send('reaction_add', { feedbackId, reaction: option.value });
  }

  const inputClass =
    'w-full rounded border-2 border-gray-300 bg-white p-2 text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-200';
  const linkClass = 'text-sm text-blue-600 hover:underline dark:text-sky-400';
</script>

<section aria-label={title} class="space-y-3">
  <h3 class="text-lg font-bold text-gray-800 dark:text-gray-200">{title}</h3>

  {#each entries as entry (entry.id)}
    <article class="rounded border border-gray-200 p-3 dark:border-gray-700" data-testid="sprint-review-feedback">
      <div class="text-sm font-bold text-gray-700 dark:text-gray-300">{entry.userName}</div>
      {#if editingId === entry.id}
        <form onsubmit={saveEdit} class="space-y-2">
          <textarea class={inputClass} bind:value={editing} maxlength="2000" aria-label={$LL.edit()}></textarea>
          <div class="flex gap-3">
            <SolidButton type="submit">{$LL.save()}</SolidButton>
            <button type="button" class={linkClass} onclick={() => (editingId = '')}>{$LL.cancel()}</button>
          </div>
        </form>
      {:else}
        <p class="whitespace-pre-wrap break-words text-gray-800 dark:text-gray-200">{entry.content}</p>
      {/if}
      <div class="mt-2 flex flex-wrap items-center gap-3">
        <EmojiPicker
          options={reactions(entry)}
          disabled={readOnly}
          onToggle={option => toggle(entry.id, option)}
          toggleAriaLabel={$LL.commentReactionPicker()}
          toggleTestId="reaction-picker-toggle"
          popoverTestId="reaction-picker-popover"
        />
        {#if !readOnly && entry.userId === userId}
          <button
            type="button"
            class={linkClass}
            onclick={() => {
              editingId = entry.id;
              editing = entry.content;
            }}>{$LL.edit()}</button
          >
        {/if}
        {#if !readOnly && (entry.userId === userId || facilitator)}
          <button type="button" class={linkClass} onclick={() => send('feedback_delete', { feedbackId: entry.id })}>
            {$LL.delete()}
          </button>
        {/if}
      </div>
      {@render followUp?.(entry)}
    </article>
  {:else}
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.sprintReviewNoFeedback()}</p>
  {/each}

  {#if !readOnly}
    <form onsubmit={add} class="space-y-2">
      <textarea
        class={inputClass}
        bind:value={content}
        maxlength="2000"
        placeholder={$LL.sprintReviewFeedbackPlaceholder()}
        aria-label={title}
      ></textarea>
      <div class="flex justify-end">
        <SolidButton type="submit">{$LL.sprintReviewFeedbackAdd()}</SolidButton>
      </div>
    </form>
  {/if}
</section>
