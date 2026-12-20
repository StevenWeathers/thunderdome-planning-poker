<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { formatTimestamp } from '../../dateUtils';
  import type { SupportTicketMessage } from '../../types/support';

  interface Props {
    messages: SupportTicketMessage[];
    // whether an admin is reading, else the submitter
    isAdmin?: boolean;
    submitterName?: string;
    // shown above the reply box
    hint?: string;
    // why nothing can be replied, in place of the reply box
    closedReason?: string;
    // resolves to whether the reply was saved, so that it is kept to retry when not
    onReply: (body: string) => Promise<boolean>;
  }

  let { messages, isAdmin = false, submitterName = '', hint = '', closedReason = '', onReply }: Props = $props();

  let body: string = $state('');
  let sending: boolean = $state(false);

  function authorName(message: SupportTicketMessage): string {
    if (message.fromAdmin) {
      return (isAdmin && message.authorName) || $LL.supportTicketFromSupport();
    }
    return isAdmin ? submitterName : $LL.supportTicketYou();
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (!body.trim() || sending) return;
    sending = true;
    if (await onReply(body)) body = '';
    sending = false;
  }
</script>

<section class="bg-white dark:bg-gray-800 shadow-md rounded-lg p-6 text-gray-900 dark:text-gray-100">
  <h2 class="text-lg font-semibold mb-3">{$LL.supportTicketReplies()}</h2>

  <ul class="space-y-3 mb-4">
    {#each messages as message (message.id)}
      <li
        class="rounded-lg border p-4 {message.fromAdmin
          ? 'border-blue-200 bg-blue-50 dark:border-blue-800 dark:bg-blue-900/20'
          : 'border-gray-200 bg-gray-50 dark:border-gray-700 dark:bg-gray-900/40'}"
      >
        <p class="text-sm text-gray-500 dark:text-gray-400 mb-1">
          <span class="font-semibold text-gray-700 dark:text-gray-200">{authorName(message)}</span>
          · {formatTimestamp(message.createdAt)}
          {#if message.isResolution}
            · <span class="font-semibold text-emerald-700 dark:text-emerald-300">{$LL.supportTicketResolution()}</span>
          {/if}
        </p>
        <p class="whitespace-pre-line break-words">{message.body}</p>
      </li>
    {/each}
  </ul>

  {#if closedReason}
    <p class="text-gray-600 dark:text-gray-400">{closedReason}</p>
  {:else}
    <form onsubmit={submit}>
      <label class="block font-medium mb-1" for="supportReply">{$LL.supportTicketReplyLabel()}</label>
      {#if hint}
        <p id="supportReplyHint" class="text-sm text-gray-500 dark:text-gray-400 mb-2">{hint}</p>
      {/if}
      <textarea
        id="supportReply"
        class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 dark:bg-gray-700 dark:text-gray-200"
        rows="4"
        maxlength="2500"
        required
        aria-describedby={hint ? 'supportReplyHint' : undefined}
        bind:value={body}
      ></textarea>
      <div class="flex justify-end mt-2">
        <SolidButton type="submit" disabled={sending}>{$LL.supportTicketReplySend()}</SolidButton>
      </div>
    </form>
  {/if}
</section>
