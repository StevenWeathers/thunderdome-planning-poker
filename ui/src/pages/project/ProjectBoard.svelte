<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import ItemBoard, { type ItemMove } from '../../components/workitem/ItemBoard.svelte';
  import ItemFilters, { emptyItemFilters, type ItemFilterValues } from '../../components/workitem/ItemFilters.svelte';
  import { emptyLookups, loadProjectItemContext, needsSubscription } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { ItemAssignee, ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  // the most items the server returns at once
  const itemLimit = 1000;
  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let lookups = $state<ItemLookups>(emptyLookups());
  let users = $state<ItemAssignee[]>([]);
  let items = $state<WorkItem[]>([]);
  let itemCount = $state(0);
  let filters = $state<ItemFilterValues>(emptyItemFilters());
  let ready = $state(false);
  let subscriptionRequired = $state(false);

  // a slower, older response must not replace a newer one
  let request = 0;

  function getItems() {
    const current = ++request;
    const query = new URLSearchParams({ limit: String(itemLimit) });
    for (const [key, value] of Object.entries(filters)) {
      if (value !== '') {
        query.set(key, value);
      }
    }

    xfetch(`${projectPrefix}/items?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        items = result.data;
        itemCount = result.meta.count;
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  function handleFilter(values: ItemFilterValues) {
    filters = values;
    getItems();
  }

  // loading again afterwards shows what was saved, which also puts a card that couldn't move back
  function handleMove(itemId: string, move: ItemMove) {
    xfetch(`${projectPrefix}/items/${itemId}/move`, { method: 'PUT', body: move })
      .then(getItems)
      .catch(() => {
        notifications.danger($LL.workItemRankError());
        getItems();
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups, users } = context);
        getItems();
      })
      .catch(async error => {
        if (await needsSubscription(error)) {
          subscriptionRequired = true;
          return;
        }
        notifications.danger($LL.workItemsError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.workItemBoard()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="board" {projectId} canManage={meta.canManage}>
  <!-- fills the page so that the board's columns can reach the bottom of it -->
  <div class="flex h-full flex-col px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 text-3xl font-semibold font-rajdhani dark:text-white break-words">
      <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
      <span class="text-gray-500 dark:text-gray-400">{$LL.workItemBoard()}</span>
    </h1>

    {#if subscriptionRequired}
      <FeatureSubscribeBanner salesPitch={$LL.projectSubscriptionRequired()} />
    {:else}
      <div class="mb-4 rounded-lg bg-white shadow dark:bg-gray-800">
        <ItemFilters {filters} {lookups} {users} fields={['typeId', 'assigneeId']} onChange={handleFilter} />
      </div>
      {#if itemCount > items.length}
        <p class="mb-4 text-amber-700 dark:text-amber-300" role="status">
          {$LL.workItemBoardTruncated({ count: items.length })}
        </p>
      {/if}
      {#if ready}
        <ItemBoard {items} {lookups} {projectId} onMove={handleMove} />
      {/if}
    {/if}
  </div>
</ProjectPageLayout>
