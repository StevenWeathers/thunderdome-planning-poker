<script lang="ts">
  import { untrack } from 'svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SessionLinkKind, SessionLinkUse } from '../../types/link';

  interface Props {
    kind: SessionLinkKind;
    targetId: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    class?: string;
  }

  let { kind, targetId, xfetch, notifications, class: classes = '' }: Props = $props();

  let uses = $state<SessionLinkUse[]>([]);
  // only the answer to the latest request is used
  let latest = 0;

  $effect(() => {
    const url = `/api/linkables/${kind}/${targetId}/sessions`;
    untrack(() => {
      const request = ++latest;
      uses = [];
      xfetch(url)
        .then(res => res.json())
        .then(result => {
          if (request === latest) {
            uses = Array.isArray(result.data) ? result.data : [];
          }
        })
        .catch(() => {
          notifications.danger($LL.sessionUsedInError());
        });
    });
  });
</script>

{#if uses.length > 0}
  <section class="text-sm dark:text-gray-300 {classes}" data-testid="used-in" aria-label={$LL.sessionUsedIn()}>
    <h3 class="mb-1 font-semibold dark:text-white">{$LL.sessionUsedIn()}</h3>
    <ul class="flex flex-wrap gap-x-4 gap-y-1">
      {#each uses as use (use.id + (use.storyId ?? ''))}
        <li>
          <a class="text-blue-600 hover:underline dark:text-sky-400" href="{AppConfig.PathPrefix}{use.path}">
            {use.storyName ? `${use.name} · ${use.storyName}` : use.name}
          </a>
        </li>
      {/each}
    </ul>
  </section>
{/if}
