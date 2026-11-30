<script lang="ts">
  import { onMount } from 'svelte';
  import FoundItemRow from '../workitem/FoundItemRow.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import { onItemsChanged } from '../workitem/itemModal';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { FoundItem, WorkView } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the full page has every view and says when there is nothing, the dashboard shows a few assigned items */
    fullPage?: boolean;
  }

  let { xfetch, notifications, fullPage = false }: Props = $props();

  const pageLimit = $derived(fullPage ? 50 : 5);
  const views: WorkView[] = ['assigned', 'reported', 'watching'];

  let view = $state<WorkView>('assigned');
  let includeDone = $state(false);
  let items = $state<FoundItem[]>([]);
  let count = $state(0);
  let loaded = $state(false);
  // a slower, older response must not replace a newer one
  let request = 0;

  const viewName = (name: WorkView) =>
    ({ assigned: $LL.myWorkAssigned(), reported: $LL.myWorkReported(), watching: $LL.myWorkWatching() })[name];

  function getItems(offset: number) {
    const current = ++request;
    const query = new URLSearchParams({ view, limit: String(pageLimit), offset: String(offset) });
    if (includeDone) {
      query.set('done', 'true');
    }

    xfetch(`/api/users/${$user.id}/work-items?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        const page: FoundItem[] = result.data ?? [];
        // changes made since the first page was read can repeat an item on the next
        items = offset ? [...items, ...page.filter(item => !items.some(have => have.id === item.id))] : page;
        count = result.meta?.count ?? items.length;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.myWorkError());
      });
  }

  function show(next: WorkView) {
    view = next;
    loaded = false;
    items = [];
    getItems(0);
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => getItems(0));

  onMount(() => getItems(0));
</script>

{#if fullPage || items.length > 0}
  <section class="mb-8" data-testid="my-work">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-4">
      <svelte:element
        this={fullPage ? 'h1' : 'h2'}
        class="{fullPage ? 'text-3xl' : 'text-2xl'} font-bold text-slate-900 dark:text-white"
      >
        {$LL.myWork()}
      </svelte:element>
      {#if !fullPage}
        <a class="font-semibold text-blue-600 dark:text-sky-400" href={appRoutes.myWork}>
          {$LL.myWorkViewAll({ count })}
        </a>
      {/if}
    </div>

    {#if fullPage}
      <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap gap-2" role="group" aria-label={$LL.myWork()}>
          {#each views as name (name)}
            <button
              type="button"
              class="rounded-lg px-3 py-1.5 text-sm font-semibold {view === name
                ? 'bg-indigo-600 text-white'
                : 'bg-white text-gray-700 hover:bg-gray-100 dark:bg-gray-800 dark:text-gray-300 dark:hover:bg-gray-700'}"
              aria-pressed={view === name}
              onclick={() => show(name)}
            >
              {viewName(name)}
            </button>
          {/each}
        </div>
        <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
          <input type="checkbox" bind:checked={includeDone} onchange={() => show(view)} />
          {$LL.myWorkIncludeDone()}
        </label>
      </div>
    {/if}

    {#if loaded && items.length === 0}
      <p class="py-6 text-center text-slate-600 dark:text-slate-400">{$LL.myWorkEmpty()}</p>
    {:else if items.length}
      <ul
        class="divide-y divide-slate-200 rounded-xl border border-slate-200 bg-white dark:divide-slate-700 dark:border-slate-700 dark:bg-slate-900/60"
      >
        {#each items as item (item.id)}
          <li class="px-4 py-3"><FoundItemRow {item} /></li>
        {/each}
      </ul>
    {/if}

    {#if fullPage && items.length < count}
      <div class="mt-4 text-center">
        <HollowButton onClick={() => getItems(items.length)}>{$LL.projectLoadMore()}</HollowButton>
      </div>
    {/if}
  </section>
{/if}
