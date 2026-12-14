<script lang="ts">
  import { untrack } from 'svelte';
  import { Eye, EyeOff } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when taking part in the item may have started the viewer watching */
    version?: string;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '' }: Props = $props();

  const url = $derived(`${projectPrefix}/items/${itemId}/watch`);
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
        notifications.danger($LL.workItemWatchError());
      });
  }

  $effect(() => {
    version;
    untrack(getWatch);
  });

  export function toggle() {
    // not until it is known which way it goes
    if (saving || watching === null) {
      return;
    }
    saving = true;
    const next = !watching;
    // an answer still on its way would undo this
    latest++;

    xfetch(url, { method: next ? 'PUT' : 'DELETE' })
      .then(() => (watching = next))
      .catch(() => {
        notifications.danger($LL.workItemWatchError());
        getWatch();
      })
      .finally(() => (saving = false));
  }
</script>

{#if watching !== null}
  <HollowButton color="blue" onClick={toggle} testid="item-watch">
    <span class="inline-flex items-center gap-1.5">
      {#if watching}
        <EyeOff class="h-4 w-4" aria-hidden="true" />
        {$LL.workItemUnwatch()}
      {:else}
        <Eye class="h-4 w-4" aria-hidden="true" />
        {$LL.workItemWatch()}
      {/if}
    </span>
  </HollowButton>
{/if}
