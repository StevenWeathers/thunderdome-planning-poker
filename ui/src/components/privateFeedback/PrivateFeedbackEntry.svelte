<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import UserAvatar from '../user/UserAvatar.svelte';

  import type { PrivateFeedback } from '../../types/privateFeedback';

  interface Props {
    feedback: PrivateFeedback;
    box: 'received' | 'sent' | 'shared';
    onOpen: () => void;
    onWithdraw: () => void;
  }

  let { feedback, box, onOpen, onWithdraw }: Props = $props();

  let confirmWithdraw = $state(false);

  const other = $derived(box === 'sent' ? feedback.recipient : feedback.author);
  const name = $derived(other?.name ?? $LL.privateFeedbackFormerUser());
  const unopened = $derived(box !== 'sent' && !feedback.read);
</script>

<article class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="private-feedback-entry">
  <header class="flex flex-wrap items-start justify-between gap-2">
    <div class="flex min-w-0 items-center gap-3">
      <UserAvatar
        class="rounded-full"
        width={40}
        warriorId={other?.id ?? ''}
        userName={name}
        gravatarHash={other?.gravatarHash ?? ''}
        avatar={other?.avatar ?? ''}
        pictureUrl={other?.pictureUrl ?? ''}
      />
      <div class="min-w-0">
        <p class="font-semibold text-gray-900 dark:text-white">
          {#if box === 'sent'}
            {$LL.privateFeedbackToName({ name })}
          {:else if box === 'shared'}
            {$LL.privateFeedbackFromAbout({ name, about: feedback.recipient.name })}
          {:else}
            {$LL.privateFeedbackFromName({ name })}
          {/if}
        </p>
        <time class="text-xs text-gray-500 dark:text-gray-400" datetime={feedback.createdDate}>
          {new Date(feedback.createdDate).toLocaleDateString()}
        </time>
      </div>
    </div>
    <div class="flex flex-wrap gap-2 text-xs font-semibold">
      {#if feedback.requested}
        <span class="rounded-full bg-indigo-100 px-2 py-1 text-indigo-800 dark:bg-indigo-900 dark:text-indigo-300">
          {$LL.privateFeedbackRequested()}
        </span>
      {/if}
      {#if !feedback.read}
        <span class="rounded-full bg-amber-100 px-2 py-1 text-amber-800 dark:bg-amber-900 dark:text-amber-300">
          {$LL.privateFeedbackUnread()}
        </span>
      {:else if box === 'sent'}
        <span class="rounded-full bg-gray-100 px-2 py-1 text-gray-700 dark:bg-gray-700 dark:text-gray-300">
          {$LL.privateFeedbackRead()}
        </span>
      {/if}
    </div>
  </header>

  {#if feedback.about}
    <p class="mt-3 text-sm font-semibold text-gray-700 dark:text-gray-300">
      {$LL.privateFeedbackAboutName({ name: feedback.about.name })}
    </p>
  {/if}
  {#if feedback.sharedWith?.length}
    <p class="mt-3 text-sm text-gray-600 dark:text-gray-300">
      {$LL.privateFeedbackSharedWith({ names: feedback.sharedWith.map(lead => lead.name).join(', ') })}
    </p>
  {/if}
  {#if feedback.prompt}
    <p class="mt-3 whitespace-pre-wrap break-words text-sm italic text-gray-500 dark:text-gray-400">{feedback.prompt}</p>
  {/if}

  {#if unopened}
    <div class="mt-3">
      <HollowButton onClick={onOpen} testid="private-feedback-open">{$LL.privateFeedbackOpen()}</HollowButton>
    </div>
  {:else}
    <p class="mt-3 whitespace-pre-wrap break-words text-gray-800 dark:text-gray-200">{feedback.message}</p>
  {/if}

  {#if box === 'sent' && !feedback.read}
    <div class="mt-3 text-end">
      <HollowButton onClick={() => (confirmWithdraw = true)} testid="private-feedback-withdraw">
        {$LL.privateFeedbackWithdraw()}
      </HollowButton>
    </div>
  {/if}

  {#if confirmWithdraw}
    <DeleteConfirmation
      toggleDelete={() => (confirmWithdraw = false)}
      handleDelete={() => {
        confirmWithdraw = false;
        onWithdraw();
      }}
      confirmText={$LL.privateFeedbackWithdrawConfirm()}
      confirmBtnText={$LL.privateFeedbackWithdraw()}
      permanent={true}
    />
  {/if}
</article>
