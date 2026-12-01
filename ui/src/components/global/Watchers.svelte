<script lang="ts">
  import { Eye } from '@lucide/svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { Watcher } from '../../types/user';

  interface Props {
    /** the viewers with the session open, nothing is shown without any */
    watchers: Watcher[];
    class?: string;
  }

  let { watchers, class: klass = '' }: Props = $props();
</script>

{#if watchers.length}
  <section class="{klass} print:hidden" data-testid="watchers">
    <h3 class="mb-2 text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">
      <Eye class="me-1 inline-block h-4 w-4" aria-hidden="true" />
      {$LL.watchersTitle({ count: watchers.length })}
    </h3>
    <ul class="flex flex-wrap justify-center gap-x-4 gap-y-2">
      {#each watchers as watcher (watcher.id)}
        <li class="flex min-w-0 items-center gap-2 text-gray-700 dark:text-gray-300" data-testid="watcher">
          <UserAvatar
            warriorId={watcher.id}
            avatar={watcher.avatar}
            gravatarHash={watcher.gravatarHash}
            pictureUrl={watcher.pictureUrl}
            userName={watcher.name}
            width={24}
            class="h-6 w-6 rounded-full"
          />
          <span class="break-words">{watcher.name}</span>
        </li>
      {/each}
    </ul>
  </section>
{/if}
