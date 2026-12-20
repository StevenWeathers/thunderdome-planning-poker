<script lang="ts">
  import ActionItemMeta from './ActionItemMeta.svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RetroAction } from '../../types/retro';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    // keeps to one team's action items, all teams when empty
    teamId?: string;
  }

  let { xfetch, notifications, teamId = '' }: Props = $props();

  const pageLimit = 5;

  let actions = $state<RetroAction[]>([]);
  let count = $state(0);
  // a slower, older response must not replace a newer one
  let request = 0;

  $effect(() => {
    const current = ++request;
    // signing out clears the user; fetching then would 401, clear it again and loop
    const userId = $user?.id;
    if (!userId) {
      return;
    }
    const query = new URLSearchParams({ limit: String(pageLimit), offset: '0', completed: 'false' });
    if (teamId) {
      query.set('teamId', teamId);
    }

    xfetch(`/api/users/${userId}/retro-actions?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        actions = result.data ?? [];
        count = result.meta?.count ?? actions.length;
      })
      .catch(() => {
        notifications.danger($LL.retroActionsMineError());
      });
  });
</script>

{#if actions.length > 0}
  <section class="mb-8" data-testid="retro-actions-preview">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-4">
      <h2 class="text-2xl font-bold text-slate-900 dark:text-white">{$LL.retroActionsMine({ count })}</h2>
      <a class="font-semibold text-blue-600 dark:text-sky-400" href={appRoutes.myWork}>
        <!-- My Work lists all teams, so a team's count would not match what it opens -->
        {teamId ? $LL.myWork() : $LL.myWorkViewAll({ count })}
      </a>
    </div>

    <ul
      class="divide-y divide-slate-200 rounded-xl border border-slate-200 bg-white dark:divide-slate-700 dark:border-slate-700 dark:bg-slate-900/60"
    >
      {#each actions as action (action.id)}
        <li class="px-4 py-3">
          <p class="break-words font-semibold text-slate-900 dark:text-white">{action.content}</p>
          <p class="text-sm text-slate-600 dark:text-slate-400">{action.teamName || $LL.team()}</p>
          <ActionItemMeta {action} />
        </li>
      {/each}
    </ul>
  </section>
{/if}
