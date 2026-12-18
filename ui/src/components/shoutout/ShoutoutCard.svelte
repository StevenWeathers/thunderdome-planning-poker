<script lang="ts">
  import { Eye, EyeOff, Trash2 } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import EmojiPicker from '../global/EmojiPicker.svelte';
  import { SHOUTOUT_REACTION_OPTIONS, type EmojiPickerItem } from '../global/emoji-picker';
  import UserAvatar from '../user/UserAvatar.svelte';
  import RichText from '../workitem/RichText.svelte';

  import type { Shoutout } from '../../types/shoutout';

  interface Props {
    shoutout: Shoutout;
    onDelete: () => void;
    onHide: (hidden: boolean) => void;
    /** adds the reaction, or removes the one named */
    onReact: (reaction: string, reactionId?: string) => void;
    /** shows the feed of those carrying the value */
    onValue: (valueId: string) => void;
  }

  let { shoutout, onDelete, onHide, onReact, onValue }: Props = $props();

  let confirmDelete = $state(false);

  const authorName = $derived(shoutout.author?.name ?? $LL.shoutoutFormerMember());

  const reactions = $derived(
    SHOUTOUT_REACTION_OPTIONS.map(option => {
      const matching = shoutout.reactions.filter(reaction => reaction.reaction === option.value);
      const own = matching.find(reaction => reaction.userId === $user.id);

      return {
        ...option,
        count: matching.length,
        selected: own !== undefined,
        pickerDisabled: own !== undefined,
        currentUserReactionId: own?.id,
      };
    }),
  );

  const actionClass =
    'inline-flex items-center gap-1 rounded-lg px-2 py-1 text-sm text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500';
</script>

<article class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="shoutout-entry">
  <header class="flex flex-wrap items-start justify-between gap-2">
    <div class="flex min-w-0 items-center gap-3">
      <UserAvatar
        class="rounded-full"
        width={40}
        warriorId={shoutout.author?.id ?? ''}
        userName={authorName}
        gravatarHash={shoutout.author?.gravatarHash ?? ''}
        avatar={shoutout.author?.avatar ?? ''}
        pictureUrl={shoutout.author?.pictureUrl ?? ''}
      />
      <div class="min-w-0">
        <p class="font-semibold text-gray-900 dark:text-white">
          {authorName}
          <span aria-hidden="true" class="inline-block rtl:rotate-180">→</span>
          {#if shoutout.recipients.length}
            {shoutout.recipients.map(recipient => recipient.name).join(', ')}
          {:else}
            <span class="font-normal italic text-gray-500 dark:text-gray-400">{$LL.shoutoutRecipientHidden()}</span>
          {/if}
        </p>
        <time class="text-xs text-gray-500 dark:text-gray-400" datetime={shoutout.createdDate}>
          {new Date(shoutout.createdDate).toLocaleDateString()}
        </time>
      </div>
    </div>
    <div class="flex flex-wrap gap-2 text-xs font-semibold">
      {#if shoutout.kind === 'kudo'}
        <span class="rounded-full bg-amber-100 px-2 py-1 text-amber-800 dark:bg-amber-900 dark:text-amber-300">
          {$LL.shoutoutKudo()}
        </span>
      {/if}
      <span class="rounded-full bg-indigo-100 px-2 py-1 text-indigo-800 dark:bg-indigo-900 dark:text-indigo-300">
        {shoutout.audience.name}
      </span>
    </div>
  </header>

  {#if shoutout.kind === 'kudo'}
    <RichText html={shoutout.message} class="mt-3 text-gray-800 dark:text-gray-200" />
  {:else}
    <p class="mt-3 whitespace-pre-wrap break-words text-gray-800 dark:text-gray-200">{shoutout.message}</p>
  {/if}

  {#if shoutout.values?.length}
    <ul class="mt-3 flex flex-wrap gap-2">
      {#each shoutout.values as value (value.id)}
        <li>
          <button
            type="button"
            class="rounded-full border border-indigo-300 px-3 py-1 text-xs font-semibold text-indigo-700 hover:bg-indigo-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-indigo-700 dark:text-indigo-300 dark:hover:bg-gray-700"
            aria-label={$LL.companyValueShow({ name: value.name })}
            onclick={() => onValue(value.id)}
          >
            {value.name}
          </button>
        </li>
      {/each}
    </ul>
  {/if}

  {#if shoutout.kind === 'shoutout'}
    <footer class="mt-3 flex flex-wrap items-center gap-2">
      <EmojiPicker
        options={reactions}
        disabled={!shoutout.canReact}
        onToggle={(option: EmojiPickerItem & { currentUserReactionId?: string }) =>
          onReact(option.value, option.currentUserReactionId)}
        toggleAriaLabel={$LL.shoutoutReactionPicker()}
        toggleTestId="shoutout-reaction-toggle"
        popoverTestId="shoutout-reaction-popover"
      />
      <div class="ms-auto flex flex-wrap items-center gap-2">
        {#if shoutout.isRecipient}
          {#if shoutout.hidden}
            <span class="text-sm italic text-gray-500 dark:text-gray-400">{$LL.shoutoutHiddenNote()}</span>
          {/if}
          <button type="button" class={actionClass} onclick={() => onHide(!shoutout.hidden)}>
            {#if shoutout.hidden}
              <Eye class="h-4 w-4" aria-hidden="true" />{$LL.shoutoutUnhide()}
            {:else}
              <EyeOff class="h-4 w-4" aria-hidden="true" />{$LL.shoutoutHide()}
            {/if}
          </button>
        {/if}
        {#if shoutout.canDelete}
          <button type="button" class={actionClass} onclick={() => (confirmDelete = true)} data-testid="shoutout-delete">
            <Trash2 class="h-4 w-4" aria-hidden="true" />{$LL.delete()}
          </button>
        {/if}
      </div>
    </footer>
  {/if}

  {#if confirmDelete}
    <DeleteConfirmation
      toggleDelete={() => (confirmDelete = false)}
      handleDelete={() => {
        confirmDelete = false;
        onDelete();
      }}
      confirmText={$LL.shoutoutDeleteConfirm()}
      confirmBtnText={$LL.delete()}
      permanent={true}
    />
  {/if}
</article>
