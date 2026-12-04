<script lang="ts">
  import { untrack } from 'svelte';
  import { Bell, BellOff } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    roadmapPrefix: string;
  }

  let { xfetch, notifications, roadmapPrefix }: Props = $props();

  const url = $derived(`${roadmapPrefix}/watch`);
  // null until known
  let watching = $state<boolean | null>(null);
  let saving = $state(false);
  // only the answer to the latest request is used
  let latest = 0;

  function getWatch() {
    const request = ++latest;

    xfetch(url)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          watching = result.data.watching;
        }
      })
      .catch(() => {
        notifications.danger($LL.roadmapWatchError());
      });
  }

  $effect(() => {
    url;
    untrack(getWatch);
  });

  function toggle() {
    if (saving) {
      return;
    }
    saving = true;
    const next = !watching;
    // an answer still on its way would undo this
    latest++;

    xfetch(url, { method: next ? 'PUT' : 'DELETE' })
      .then(() => {
        watching = next;
        notifications.success(next ? $LL.roadmapWatchOn() : $LL.roadmapWatchOff());
      })
      .catch(() => {
        notifications.danger($LL.roadmapWatchError());
        getWatch();
      })
      .finally(() => (saving = false));
  }
</script>

{#if watching !== null}
  <HollowButton color="blue" onClick={toggle} testid="roadmap-watch">
    <span class="inline-flex items-center gap-1">
      {#if watching}
        <BellOff class="h-4 w-4" aria-hidden="true" />
        {$LL.roadmapUnwatch()}
      {:else}
        <Bell class="h-4 w-4" aria-hidden="true" />
        {$LL.roadmapWatch()}
      {/if}
    </span>
  </HollowButton>
{/if}
