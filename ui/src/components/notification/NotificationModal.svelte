<script lang="ts">
  import { tick } from 'svelte';
  import { X } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { notificationTypes } from './notificationTypes';

  import type { UserNotification } from '../../types/userNotification';

  interface Props {
    items: UserNotification[];
    newIds: string[];
    closeModal: () => void;
    onDismiss: (id: string) => void;
  }

  let { items, newIds, closeModal, onDismiss }: Props = $props();

  let heading: HTMLElement | undefined = $state();
  let list: HTMLElement | undefined = $state();

  async function dismiss(id: string, index: number) {
    onDismiss(id);
    await tick();
    // the focused button is gone, so keep keyboard users in place
    const buttons = list?.querySelectorAll<HTMLElement>('button') ?? [];
    (buttons[Math.min(index, buttons.length - 1)] ?? heading)?.focus();
  }
</script>

<Modal {closeModal} ariaLabel={$LL.userNotifications()}>
  <h2
    class="mb-4 text-xl font-semibold text-gray-900 dark:text-white focus:outline-none"
    tabindex="-1"
    bind:this={heading}
  >{$LL.userNotifications()}</h2>

  {#if items.length === 0}
    <p class="text-gray-600 dark:text-gray-300">{$LL.userNotificationsEmpty()}</p>
  {:else}
    <ul class="space-y-2" bind:this={list}>
      {#each items as item, index (item.id)}
        <li class="flex items-start gap-1">
          <a
            href={notificationTypes[item.type].href(item.referenceId)}
            class="block grow min-w-0 rounded-lg border border-gray-200 dark:border-gray-700 p-3 hover:bg-gray-50 dark:hover:bg-gray-700/50 focus:outline-none focus:ring-2 focus:ring-indigo-600"
            data-testid="user-notification"
            onclick={closeModal}
          >
            <span class="flex items-start justify-between gap-2">
              <span class="text-sm text-gray-600 dark:text-gray-300">{notificationTypes[item.type].message($LL)}</span>
              {#if newIds.includes(item.id)}
                <span
                  class="shrink-0 rounded-full bg-indigo-100 px-2 text-xs font-semibold text-indigo-800 dark:bg-indigo-900 dark:text-indigo-200"
                >
                  {$LL.userNotificationsNew()}
                </span>
              {/if}
            </span>
            <span class="block font-semibold text-gray-900 dark:text-white break-words">{item.data.name}</span>
          </a>
          <button
            type="button"
            class="shrink-0 rounded-lg p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-900 dark:hover:bg-gray-700 dark:hover:text-white focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-600"
            aria-label="{$LL.userNotificationDismiss()}: {item.data.name}"
            title={$LL.userNotificationDismiss()}
            data-testid="user-notification-dismiss"
            onclick={() => dismiss(item.id, index)}
          >
            <X class="h-4 w-4" aria-hidden="true" />
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</Modal>
