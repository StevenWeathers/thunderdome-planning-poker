<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { X } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { formatAge, formatTimestamp } from '../../dateUtils';
  import { notificationTypes } from './notificationTypes';

  import type { NotificationAction, UserNotification } from '../../types/userNotification';

  interface Props {
    items: UserNotification[];
    closeModal: () => void;
    onUpdate: (action: NotificationAction, ids: string[]) => void;
  }

  let { items, closeModal, onUpdate }: Props = $props();

  const checkboxClasses =
    'h-4 w-4 shrink-0 cursor-pointer rounded border-gray-300 accent-indigo-600 focus-visible:ring-2 focus-visible:ring-indigo-600';

  let heading: HTMLElement | undefined = $state();
  let list: HTMLElement | undefined = $state();
  let selectAll: HTMLInputElement | undefined = $state();
  let selected: string[] = $state([]);
  let now = $state(Date.now());

  // keeps the ages current while open
  onMount(() => {
    const timer = setInterval(() => (now = Date.now()), 60000);

    return () => clearInterval(timer);
  });

  // the list can change while open, so only what is still listed counts as selected
  let selectedItems = $derived(items.filter(item => selected.includes(item.id)));
  let allSelected = $derived(items.length > 0 && selectedItems.length === items.length);

  function toggleAll() {
    selected = allSelected ? [] : items.map(item => item.id);
  }

  async function updateSelected(action: NotificationAction) {
    onUpdate(
      action,
      selectedItems.map(item => item.id),
    );
    selected = [];
    await tick();
    // the button used is now disabled or gone, so keep keyboard users in place
    (selectAll ?? heading)?.focus();
  }

  async function dismiss(id: string, index: number) {
    onUpdate('dismiss', [id]);
    await tick();
    const buttons = list?.querySelectorAll<HTMLElement>('button') ?? [];
    (buttons[Math.min(index, buttons.length - 1)] ?? heading)?.focus();
  }

  function openItem(item: UserNotification) {
    if (!item.read) onUpdate('read', [item.id]);
    closeModal();
  }
</script>

{#snippet details(item: UserNotification)}
  {@const type = notificationTypes[item.type]}
  {@const emphasis = item.read ? 'font-normal' : 'font-semibold'}
  <span class="flex items-start justify-between gap-2">
    <span
      class="min-w-0 break-words {type.namesSubject
        ? `text-gray-900 dark:text-white ${emphasis}`
        : 'text-sm text-gray-600 dark:text-gray-300'}"
    >
      {type.message($LL, item.data.name, item.data)}
    </span>
    {#if !item.read}
      <span
        class="shrink-0 rounded-full bg-indigo-100 px-2 text-xs font-semibold text-indigo-800 dark:bg-indigo-900 dark:text-indigo-200"
      >
        {$LL.userNotificationUnread()}
      </span>
    {/if}
  </span>
  {#if !type.namesSubject}
    <span class="block break-words text-gray-900 dark:text-white {emphasis}">{item.data.name}</span>
  {/if}
    <time
      class="mt-1 block text-xs text-gray-500 dark:text-gray-400"
      datetime={item.createdDate}
      title={formatTimestamp(item.createdDate)}
    >
      {formatAge(item.createdDate, $locale, now)}
    </time>
{/snippet}

<Modal {closeModal} ariaLabel={$LL.userNotifications()}>
  <h2
    class="mb-4 text-xl font-semibold text-gray-900 dark:text-white focus:outline-none"
    tabindex="-1"
    bind:this={heading}
  >
    {$LL.userNotifications()}
  </h2>

  {#if items.length === 0}
    <p class="text-gray-600 dark:text-gray-300">{$LL.userNotificationsEmpty()}</p>
  {:else}
    <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
      <label class="flex cursor-pointer select-none items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
        <input
          type="checkbox"
          class={checkboxClasses}
          checked={allSelected}
          indeterminate={!allSelected && selectedItems.length > 0}
          onchange={toggleAll}
          bind:this={selectAll}
        />
        {$LL.userNotificationsSelectAll()}
      </label>
      <div class="flex flex-wrap gap-2">
        <HollowButton
          color="blue"
          size="small"
          disabled={selectedItems.every(item => item.read)}
          onClick={() => updateSelected('read')}
        >
          {$LL.userNotificationsMarkRead()}
        </HollowButton>
        <HollowButton
          color="blue"
          size="small"
          disabled={selectedItems.every(item => !item.read)}
          onClick={() => updateSelected('unread')}
        >
          {$LL.userNotificationsMarkUnread()}
        </HollowButton>
        <HollowButton
          color="red"
          size="small"
          disabled={selectedItems.length === 0}
          onClick={() => updateSelected('dismiss')}
        >
          {$LL.userNotificationDismiss()}
        </HollowButton>
      </div>
    </div>

    <ul class="max-h-[60vh] space-y-2 overflow-y-auto p-0.5" bind:this={list}>
      {#each items as item, index (item.id)}
        {@const type = notificationTypes[item.type]}
        <li class="flex items-center gap-2">
          <input
            type="checkbox"
            class={checkboxClasses}
            aria-label="{$LL.userNotificationSelect()}: {item.data.name}"
            value={item.id}
            bind:group={selected}
          />
          {#if type.action}
            <div class="grow min-w-0 rounded-lg border p-3 {item.read
              ? 'border-gray-200 dark:border-gray-700'
              : 'border-indigo-300 bg-indigo-50/50 dark:border-indigo-700 dark:bg-indigo-900/20'}" data-testid="user-notification">
              {@render details(item)}
              <HollowButton
                color="blue"
                size="small"
                href={type.href(item)}
                class="mt-2"
                options={{ 'aria-label': `${type.action($LL)}: ${item.data.name}`, onclick: () => openItem(item) }}
              >
                {type.action($LL)}
              </HollowButton>
            </div>
          {:else}
            <a
              href={type.href(item)}
              class="block grow min-w-0 rounded-lg border p-3 hover:bg-gray-50 dark:hover:bg-gray-700/50 focus:outline-none focus:ring-2 focus:ring-indigo-600 {item.read
              ? 'border-gray-200 dark:border-gray-700'
              : 'border-indigo-300 bg-indigo-50/50 dark:border-indigo-700 dark:bg-indigo-900/20'}"
              data-testid="user-notification"
              onclick={() => openItem(item)}
            >
              {@render details(item)}
            </a>
          {/if}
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
