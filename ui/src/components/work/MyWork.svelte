<script lang="ts">
  import { onMount } from 'svelte';
  import FoundItemRow from '../workitem/FoundItemRow.svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import { onItemsChanged } from '../workitem/itemModal';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { FoundItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  const pageLimit = 5;
  // the first of the built-in views of My work, which the page lists in full
  const assigned = 'assignee = me() AND statusCategory != done ORDER BY priority ASC, updated DESC';

  let items = $state<FoundItem[]>([]);
  let count = $state(0);
  let loaded = $state(false);
  // a slower, older response must not replace a newer one
  let request = 0;

  function getItems(offset: number) {
    const current = ++request;
    const query = new URLSearchParams({
      query: assigned,
      limit: String(pageLimit),
      offset: String(offset),
      tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
    });

    xfetch(`/api/users/${$user.id}/item-query?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        items = result.data ?? [];
        count = result.meta?.count ?? items.length;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.myWorkError());
      });
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => getItems(0));

  onMount(() => getItems(0));
</script>

{#if items.length > 0}
  <section class="mb-8" data-testid="my-work">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-4">
      <h2 class="text-2xl font-bold text-slate-900 dark:text-white">{$LL.myWork()}</h2>
      <a class="font-semibold text-blue-600 dark:text-sky-400" href={appRoutes.myWork}>
        {$LL.myWorkViewAll({ count })}
      </a>
    </div>

    <ul
      class="divide-y divide-slate-200 rounded-xl border border-slate-200 bg-white dark:divide-slate-700 dark:border-slate-700 dark:bg-slate-900/60"
    >
      {#each items as item (item.id)}
        <li class="px-4 py-3"><FoundItemRow {item} /></li>
      {/each}
    </ul>
  </section>
{/if}
