<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import TableContainer from '../../components/table/TableContainer.svelte';
  import TableNav from '../../components/table/TableNav.svelte';
  import TableFooter from '../../components/table/TableFooter.svelte';
  import ItemList from '../../components/workitem/ItemList.svelte';
  import ItemFilters, { emptyItemFilters, type ItemFilterValues } from '../../components/workitem/ItemFilters.svelte';
  import ItemForm from '../../components/workitem/ItemForm.svelte';
  import CreateGameFromItems from '../../components/workitem/CreateGameFromItems.svelte';
  import { gameMaxItems } from '../../components/workitem/gameItems';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import {
    emptyLookups,
    loadBlockedItems,
    loadProjectItemContext,
    needsSubscription,
  } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';
  import type { Sprint } from '../../types/sprint';
  import type { ItemAssignee, ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const pageLimit = 50;
  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let lookups = $state<ItemLookups>(emptyLookups());
  let users = $state<ItemAssignee[]>([]);
  let labels = $state<string[]>([]);
  let releases = $state<Release[]>([]);
  let sprints = $state<Sprint[]>([]);
  let items = $state<WorkItem[]>([]);
  let itemCount = $state(0);
  let currentPage = $state(1);
  let filters = $state<ItemFilterValues>(emptyItemFilters());
  let blocked = $state(new Set<string>());
  let ready = $state(false);
  let subscriptionRequired = $state(false);
  let showCreate = $state(false);
  // kept as items rather than IDs, so that they stay chosen across pages and filters
  let chosen = $state<WorkItem[]>([]);
  let showCreateGame = $state(false);

  const filtered = $derived(Object.values(filters).some(value => value !== ''));

  // a slower, older response must not replace a newer one
  let request = 0;
  let blockedRequest = 0;

  // asked for along with the items, as moving one can unblock others
  function getBlocked() {
    const current = ++blockedRequest;
    loadBlockedItems(xfetch, projectPrefix)
      .then(ids => {
        if (current === blockedRequest) {
          blocked = ids;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemLinkError());
      });
  }

  function getItems() {
    const current = ++request;
    getBlocked();
    const query = new URLSearchParams({
      limit: String(pageLimit),
      offset: String((currentPage - 1) * pageLimit),
    });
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

  // saving an item can bring in a new label to filter by
  function getLabels() {
    xfetch(`${projectPrefix}/item-labels`)
      .then(res => res.json())
      .then(result => {
        labels = result.data;
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  function handleFilter(values: ItemFilterValues) {
    filters = values;
    currentPage = 1;
    getItems();
  }

  function handleReorder(itemId: string, afterId: string, beforeId: string) {
    xfetch(`${projectPrefix}/items/${itemId}/rank`, { method: 'PUT', body: { afterId, beforeId } })
      .then(getItems)
      .catch(() => {
        notifications.danger($LL.workItemRankError());
        getItems();
      });
  }

  function handleSelect(item: WorkItem, checked: boolean) {
    chosen = checked ? [...chosen, item] : chosen.filter(other => other.id !== item.id);
  }

  function handleCreated() {
    showCreate = false;
    getItems();
    getLabels();
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => {
    if (ready) {
      getItems();
      getLabels();
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups, users, labels, releases, sprints } = context);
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
  <title>{$LL.workItems()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="items" {projectId} canManage={meta.canManage}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    <h1 class="mb-4 text-3xl font-semibold font-rajdhani dark:text-white break-words">
      <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
    </h1>

    {#if subscriptionRequired}
      <FeatureSubscribeBanner salesPitch={$LL.projectSubscriptionRequired()} />
    {:else}
      <TableContainer>
        <TableNav
          title={$LL.workItems()}
          createBtnEnabled={ready}
          createBtnText={$LL.workItemCreate()}
          createButtonHandler={() => (showCreate = true)}
          createBtnTestId="item-create"
        />
        <ItemFilters {releases} {sprints} {filters} {lookups} {users} {labels} onChange={handleFilter} />

        {#if chosen.length}
          <div class="flex flex-wrap items-center gap-3 px-4 py-2 text-gray-800 dark:text-gray-200">
            <span role="status">{$LL.workItemsSelected({ count: chosen.length })}</span>
            <SolidButton onClick={() => (showCreateGame = true)} testid="game-from-items">
              {$LL.gameFromItemsCreate()}
            </SolidButton>
            <HollowButton onClick={() => (chosen = [])}>{$LL.workItemsSelectNone()}</HollowButton>
          </div>
        {/if}

        {#if ready && items.length === 0}
          <p class="px-4 py-8 text-center text-gray-600 dark:text-gray-400">
            {filtered ? $LL.workItemsNoneMatch() : $LL.workItemsNone()}
          </p>
        {:else}
          <!-- a filtered list has gaps, so it can't say where an item should go -->
          <ItemList
            {items}
            {lookups}
            {projectId}
            {blocked}
            sortable={!filtered}
            onReorder={handleReorder}
            selected={AppConfig.FeaturePoker ? chosen.map(item => item.id) : undefined}
            maxSelected={gameMaxItems}
            onSelect={handleSelect}
          />
        {/if}

        {#if itemCount > pageLimit}
          <TableFooter bind:current={currentPage} num_items={itemCount} per_page={pageLimit} on:navigate={getItems} />
        {/if}
      </TableContainer>
    {/if}

    {#if showCreateGame}
      <CreateGameFromItems
        items={chosen}
        initial={chosen.map(item => item.id)}
        gameName={projectName}
        {projectId}
        toggleClose={() => (showCreateGame = false)}
        {router}
        {xfetch}
        {notifications}
      />
    {/if}

    {#if showCreate}
      <ItemForm
        {releases}
        {sprints}
        {lookups}
        {users}
        {projectPrefix}
        toggleClose={() => (showCreate = false)}
        handleSaved={handleCreated}
        {xfetch}
        {notifications}
      />
    {/if}
  </div>
</ProjectPageLayout>
