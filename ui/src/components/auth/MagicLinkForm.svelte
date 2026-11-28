<script lang="ts">
  import { Mail } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { saveTargetPage } from './magicLinkTarget';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    targetPage: string;
    initialEmail?: string;
    /** Shows a way back to password login, omit when magic links are required */
    onReturn?: () => void;
  }

  let { xfetch, notifications, targetPage, initialEmail = '', onReturn }: Props = $props();

  // svelte-ignore state_referenced_locally
  let email = $state(initialEmail);
  let sending = $state(false);
  let sent = $state(false);

  function handleSubmit(e: Event) {
    e.preventDefault();
    sending = true;

    xfetch('/api/auth/magic-link', { body: { email }, skip401Redirect: true })
      .then(function () {
        saveTargetPage(targetPage);
        sent = true;
      })
      .catch(function () {
        notifications.danger($LL.magicLinkSendError());
      })
      .finally(function () {
        sending = false;
      });
  }
</script>

<div class="space-y-6 max-w-md">
  {#if sent}
    <p class="text-gray-700 dark:text-gray-300" role="status">{$LL.magicLinkSent()}</p>
  {:else}
    <form onsubmit={handleSubmit} class="space-y-6" name="magicLink">
      <TextInput
        id="magicLinkEmail"
        name="magicLinkEmail"
        data-testid="magic-link-email"
        type="email"
        autocomplete="email"
        placeholder={$LL.enterYourEmail()}
        aria-label={$LL.enterYourEmail()}
        required
        bind:value={email}
        icon={Mail}
      />
      <button
        type="submit"
        disabled={sending}
        class="w-full flex justify-center py-3 px-4 border border-transparent text-lg font-medium rounded-lg text-white transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500 bg-gradient-to-r from-purple-500 to-indigo-500 hover:from-purple-600 hover:to-indigo-600 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {$LL.magicLinkSend()}
      </button>
    </form>
  {/if}

  {#if onReturn}
    <button
      type="button"
      class="font-medium text-purple-600 dark:text-purple-400 hover:text-purple-500 dark:hover:text-purple-300 transition-all duration-300"
      onclick={onReturn}
    >
      {$LL.returnToLogin()}
    </button>
  {/if}
</div>
