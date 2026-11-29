<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { Bell } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { user, userNotificationsChanged } from '../../stores';
  import { notificationTypes } from './notificationTypes';

  import type { ApiClient } from '../../types/apiclient';
  import type { UserNotification } from '../../types/userNotification';

  interface Props {
    xfetch: ApiClient;
    currentPage: string;
    items: UserNotification[];
    onOpen: (newIds: string[]) => void;
  }

  let { xfetch, currentPage, items = $bindable(), onOpen }: Props = $props();

  const refreshInterval = 60000;
  let latestRequest = 0;
  // so that a check already on its way when something is dismissed does not list it again
  const dismissedIds = new Set<string>();
  let hasUnread = $derived(items.some(item => !item.read));

  // A background check, so failures are silent and never move the user off their page
  function refresh() {
    const request = ++latestRequest;
    xfetch(`/api/users/${$user.id}/notifications`, { skip401Redirect: true })
      .then(res => res.json())
      .then(result => {
        if (request === latestRequest) {
          items = (result.data as UserNotification[]).filter(
            item => item.type in notificationTypes && !dismissedIds.has(item.id),
          );
        }
      })
      .catch(() => {});
  }

  function open() {
    const newIds = items.filter(item => !item.read).map(item => item.id);
    onOpen(newIds);

    if (newIds.length === 0) return;
    // a response still on its way would bring the dot back
    latestRequest++;
    items = items.map(item => ({ ...item, read: true }));
    xfetch(`/api/users/${$user.id}/notifications/read`, { method: 'PUT', body: { ids: newIds } }).catch(() => {});
  }

  export function dismiss(id: string): Promise<void> {
    dismissedIds.add(id);
    items = items.filter(item => item.id !== id);

    return xfetch(`/api/users/${$user.id}/notifications/${id}`, { method: 'DELETE' }).then(
      () => {},
      error => {
        dismissedIds.delete(id);
        refresh();
        throw error;
      },
    );
  }

  $effect(() => {
    // check again on page changes and after invites are answered
    void currentPage;
    void $userNotificationsChanged;
    untrack(refresh);
  });

  onMount(() => {
    // the list outlives this component, so don't show a previous user's
    items = [];

    const refreshIfVisible = () => {
      if (document.visibilityState === 'visible') refresh();
    };
    const timer = setInterval(refreshIfVisible, refreshInterval);
    document.addEventListener('visibilitychange', refreshIfVisible);

    return () => {
      latestRequest++;
      clearInterval(timer);
      document.removeEventListener('visibilitychange', refreshIfVisible);
    };
  });
</script>

<button
  type="button"
  class="relative p-2 rounded-lg text-gray-500 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-600"
  aria-label={hasUnread ? $LL.userNotificationsUnread() : $LL.userNotifications()}
  aria-haspopup="dialog"
  data-testid="user-notifications"
  onclick={open}
>
  <Bell class="h-6 w-6" aria-hidden="true" />
  {#if hasUnread}
    <span
      class="absolute top-1.5 end-1.5 h-2.5 w-2.5 rounded-full bg-red-500 ring-2 ring-white dark:ring-gray-900"
      data-testid="user-notifications-dot"
    ></span>
  {/if}
</button>
