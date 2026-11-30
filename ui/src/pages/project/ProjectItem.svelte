<script lang="ts">
  import { untrack } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import ItemBadge from '../../components/workitem/ItemBadge.svelte';
  import ItemAssignees from '../../components/workitem/ItemAssignees.svelte';
  import SubItems from '../../components/workitem/SubItems.svelte';
  import ItemLabels from '../../components/workitem/ItemLabels.svelte';
  import ItemForm from '../../components/workitem/ItemForm.svelte';
  import ItemComments from '../../components/workitem/ItemComments.svelte';
  import ItemHistory from '../../components/workitem/ItemHistory.svelte';
  import ItemLinks from '../../components/workitem/ItemLinks.svelte';
  import WatchButton from '../../components/workitem/WatchButton.svelte';
  import ChildrenOffer from '../../components/workitem/ChildrenOffer.svelte';
  import { childrenToMove } from '../../components/workitem/childrenToMove';
  import RichText from '../../components/workitem/RichText.svelte';
  import { emptyLookups, loadProjectItemContext, needsSubscription } from '../../components/workitem/projectItems';
  import { apiErrorCode } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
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
    itemId: string;
  }

  let { xfetch, router, notifications, projectId, itemId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let lookups = $state<ItemLookups>(emptyLookups());
  let users = $state<ItemAssignee[]>([]);
  let releases = $state<Release[]>([]);
  let sprints = $state<Sprint[]>([]);
  type Offer = { field: 'releaseId' | 'sprintId'; itemIds: string[]; groupId: string; name: string };
  // the items under this one that could follow it into its new release or sprint, asked about one at a time
  let offers = $state<Offer[]>([]);
  const offer = $derived(offers[0]);
  let item = $state<WorkItem | null>(null);
  let children = $state<WorkItem[]>([]);
  let subscriptionRequired = $state(false);
  let showEdit = $state(false);
  let showDelete = $state(false);
  let showAddChild = $state(false);
  let showArchive = $state(false);
  let changingArchive = $state(false);
  // commenting can start the viewer watching
  let commented = $state(0);

  const find = (kind: keyof ItemLookups, id: string | null) => lookups[kind].find(entry => entry.id === id);
  const canDelete = $derived(
    item !== null && (item.createdBy === $user.id || meta.role === 'ADMIN' || validateUserIsAdmin($user)),
  );
  const archived = $derived(Boolean(item?.archivedAt));
  // only a web address is made into a link
  const referenceLink = $derived(/^https?:\/\//i.test(item?.externalReferenceLink ?? ''));
  const formatDate = (date: string) => new Date(date).toLocaleDateString(undefined, { timeZone: 'UTC' });

  function getItem(id: string) {
    xfetch(`${projectPrefix}/items/${id}`)
      .then(res => res.json())
      .then(async result => {
        // an archived item's children are archived too
        const state = result.data.archivedAt ? '&archived=true' : '';
        const childResult = await xfetch(`${projectPrefix}/items?parentId=${id}&limit=1000${state}`).then(res =>
          res.json(),
        );
        // the page may have moved to another item meanwhile
        if (id !== itemId) {
          return;
        }
        item = result.data;
        children = childResult.data;
      })
      .catch(async error => {
        if (await needsSubscription(error)) {
          subscriptionRequired = true;
          return;
        }
        notifications.danger($LL.workItemError());
      });
  }

  function load(id: string) {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    item = null;
    children = [];
    showEdit = false;
    showDelete = false;
    showAddChild = false;
    showArchive = false;
    offers = [];

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups, users, releases, sprints } = context);
        getItem(id);
      })
      .catch(async error => {
        if (await needsSubscription(error)) {
          subscriptionRequired = true;
          return;
        }
        notifications.danger($LL.workItemError());
      });
  }

  // following a link to a parent or child keeps this page and changes its item
  $effect(() => {
    const id = itemId;
    untrack(() => load(id));
  });

  function handleSaved(saved: WorkItem) {
    showEdit = false;
    offers = (['releaseId', 'sprintId'] as const).flatMap(field => {
      const from = item?.[field] ?? null;
      const to = saved?.[field] ?? null;
      const following = from === to ? [] : childrenToMove(children, from, to, field);
      const name = (field === 'releaseId' ? saved?.releaseName : saved?.sprintName) ?? '';

      return following.length ? [{ field, itemIds: following.map(child => child.id), groupId: to ?? '', name }] : [];
    });
    getItem(itemId);
  }

  function moveChildren() {
    if (!offer) {
      return;
    }
    const { field, itemIds, groupId } = offer;
    offers = offers.slice(1);
    const release = field === 'releaseId';

    xfetch(`${projectPrefix}/${release ? 'item-release' : 'item-sprint'}`, {
      method: 'PUT',
      body: { itemIds, [field]: groupId, includeChildren: true },
    })
      .then(() => {
        notifications.success(release ? $LL.releaseItemsUpdated() : $LL.sprintItemsUpdated());
        getItem(itemId);
      })
      .catch(() => {
        notifications.danger(release ? $LL.releaseItemsError() : $LL.sprintItemsError());
      });
  }

  function offerQuestion(asked: Offer) {
    if (asked.field === 'releaseId') {
      return asked.groupId ? $LL.releaseChildrenMove({ name: asked.name }) : $LL.releaseChildrenRemove();
    }

    return asked.groupId ? $LL.sprintChildrenMove({ name: asked.name }) : $LL.sprintChildrenRemove();
  }

  function handleChildAdded() {
    showAddChild = false;
    getItem(itemId);
  }

  function changeArchive(action: 'archive' | 'restore') {
    showArchive = false;
    if (changingArchive || !item) {
      return;
    }
    changingArchive = true;
    const { id, parentKey } = item;

    xfetch(`${projectPrefix}/items/${id}/${action}`, { method: 'PUT' })
      .then(() => {
        notifications.success(action === 'archive' ? $LL.workItemArchived() : $LL.workItemRestored());
        getItem(id);
      })
      .catch(async error => {
        if ((await apiErrorCode(error)) === 'ITEM_PARENT_ARCHIVED') {
          notifications.danger($LL.workItemRestoreParentFirst({ key: parentKey }));
          return;
        }
        notifications.danger(action === 'archive' ? $LL.workItemArchiveError() : $LL.workItemRestoreError());
      })
      .finally(() => (changingArchive = false));
  }

  function handleDelete() {
    showDelete = false;
    xfetch(`${projectPrefix}/items/${itemId}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.workItemDeleted());
        router.route(`${appRoutes.projects}/${projectId}/items`);
      })
      .catch(() => {
        notifications.danger($LL.workItemDeleteError());
      });
  }

  const termClass = 'text-sm font-semibold uppercase text-gray-500 dark:text-gray-400';
  const linkClass = 'text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';
</script>

<svelte:head>
  <title>{item ? `${item.itemKey} ${item.title}` : $LL.workItems()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="items" {projectId} canManage={meta.canManage}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <nav class="mb-4 text-sm">
      <a class={linkClass} href="{appRoutes.projects}/{projectId}">{projectName}</a>
      <span class="mx-1" aria-hidden="true">/</span>
      <a class={linkClass} href="{appRoutes.projects}/{projectId}/items">{$LL.workItems()}</a>
      {#if item?.parentId}
        <span class="mx-1" aria-hidden="true">/</span>
        <a class={linkClass} href="{appRoutes.projects}/{projectId}/items/{item.parentId}" dir="ltr">
          {item.parentKey}
        </a>
      {/if}
    </nav>

    {#if subscriptionRequired}
      <FeatureSubscribeBanner salesPitch={$LL.projectSubscriptionRequired()} />
    {:else if item}
      <div class="mb-6 flex flex-wrap items-start justify-between gap-4">
        <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white" data-testid="item-title">
          <span class="me-1 text-gray-500 dark:text-gray-400" dir="ltr">{item.itemKey}</span>
          {item.title}
        </h1>
        <div class="flex flex-wrap gap-2">
          {#key item.id}
            <WatchButton
              {xfetch}
              {notifications}
              {projectPrefix}
              itemId={item.id}
              version="{item.updatedAt}:{commented}"
            />
          {/key}
          {#if archived}
            <HollowButton onClick={() => changeArchive('restore')} testid="item-restore">
              {$LL.workItemRestore()}
            </HollowButton>
          {:else}
            <HollowButton onClick={() => (showEdit = true)} testid="item-edit">{$LL.edit()}</HollowButton>
            <!-- others go with it, so that is worth confirming -->
            <HollowButton
              color="blue"
              onClick={() => (children.length ? (showArchive = true) : changeArchive('archive'))}
              testid="item-archive"
            >
              {$LL.workItemArchive()}
            </HollowButton>
          {/if}
          {#if canDelete}
            <HollowButton color="red" onClick={() => (showDelete = true)} testid="item-delete">
              {$LL.delete()}
            </HollowButton>
          {/if}
        </div>
      </div>

      {#if archived}
        <p
          class="mb-6 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-200"
          data-testid="item-archived"
        >
          {$LL.workItemArchivedNotice()}
        </p>
      {/if}

      <dl class="mb-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div>
          <dt class={termClass}>{$LL.workItemType()}</dt>
          <dd><ItemBadge entry={find('types', item.typeId)} kind="types" /></dd>
        </div>
        <div>
          <dt class={termClass}>{$LL.workItemStatus()}</dt>
          <dd><ItemBadge entry={find('statuses', item.statusId)} kind="statuses" /></dd>
        </div>
        <div>
          <dt class={termClass}>{$LL.workItemPriority()}</dt>
          <dd>
            {#if item.priorityId}
              <ItemBadge entry={find('priorities', item.priorityId)} kind="priorities" />
            {:else}
              {$LL.workItemNone()}
            {/if}
          </dd>
        </div>
        <div>
          <dt class={termClass}>{$LL.workItemStoryPoints()}</dt>
          <dd>{item.storyPoints || $LL.workItemNone()}</dd>
        </div>
        {#if item.startDate}
          <div>
            <dt class={termClass}>{$LL.workItemStartDate()}</dt>
            <dd>{formatDate(item.startDate)}</dd>
          </div>
        {/if}
        {#if item.endDate}
          <div>
            <dt class={termClass}>{$LL.workItemEndDate()}</dt>
            <dd>{formatDate(item.endDate)}</dd>
          </div>
        {/if}
        {#if item.externalReferenceId || referenceLink}
          <div class="break-all">
            <dt class={termClass}>{$LL.workItemReferenceId()}</dt>
            <dd>
              {#if referenceLink}
                <a class={linkClass} href={item.externalReferenceLink} target="_blank" rel="noopener noreferrer">
                  {item.externalReferenceId || item.externalReferenceLink}
                </a>
              {:else}
                {item.externalReferenceId}
              {/if}
            </dd>
          </div>
        {/if}
        <div>
          <dt class={termClass}>{$LL.workItemRelease()}</dt>
          <dd>
            {#if item.releaseId}
              <a class={linkClass} href="{appRoutes.projects}/{projectId}/releases/{item.releaseId}">
                {item.releaseName}
              </a>
            {:else}
              {$LL.workItemNone()}
            {/if}
          </dd>
        </div>
        <div>
          <dt class={termClass}>{$LL.workItemSprint()}</dt>
          <dd>
            {#if item.sprintId}
              <a class={linkClass} href="{appRoutes.projects}/{projectId}/sprints/{item.sprintId}">{item.sprintName}</a>
            {:else}
              {$LL.workItemNone()}
            {/if}
          </dd>
        </div>
        <div>
          <dt class={termClass}>{$LL.workItemReporter()}</dt>
          <dd>
            {#if item.reporter}
              <ItemAssignees assignees={[item.reporter]} showNames={true} />
            {:else}
              {$LL.workItemNone()}
            {/if}
          </dd>
        </div>
        {#if item.labels?.length}
          <div>
            <dt class={termClass}>{$LL.workItemLabels()}</dt>
            <dd><ItemLabels labels={item.labels} /></dd>
          </div>
        {/if}
        <div class="sm:col-span-2">
          <dt class={termClass}>{$LL.workItemAssignees()}</dt>
          <dd>
            {#if item.assignees.length}
              <ItemAssignees assignees={item.assignees} showNames={true} />
            {:else}
              {$LL.workItemNone()}
            {/if}
          </dd>
        </div>
      </dl>

      {#if item.description}
        <RichText html={item.description} class="mb-6" testid="item-description" />
      {/if}

      <!-- another item starts over, with nothing half typed -->
      {#key item.id}
        <SubItems
          parent={item}
          {children}
          {lookups}
          {projectId}
          {projectPrefix}
          onAdded={() => getItem(itemId)}
          onAddDetailed={() => (showAddChild = true)}
          {xfetch}
          {notifications}
          readOnly={archived}
        />
      {/key}

      {#key item.id}
        <ItemLinks
          {xfetch}
          {notifications}
          {projectPrefix}
          {projectId}
          itemId={item.id}
          version={item.updatedAt}
          readOnly={archived}
          onChange={() => getItem(itemId)}
        />
      {/key}

      {#key item.id}
        <ItemHistory {xfetch} {notifications} {projectPrefix} itemId={item.id} version={item.updatedAt} />
      {/key}

      <!-- another item starts over, with its own comments and nothing half typed -->
      {#key item.id}
        <ItemComments
          {xfetch}
          {notifications}
          {projectPrefix}
          itemId={item.id}
          isAdmin={meta.role === 'ADMIN' || validateUserIsAdmin($user)}
          readOnly={archived}
          people={users}
          onSaved={() => (commented += 1)}
        />
      {/key}
    {/if}

    {#if showEdit && item}
      <ItemForm
        {releases}
        {sprints}
        {item}
        {lookups}
        {users}
        {projectPrefix}
        toggleClose={() => (showEdit = false)}
        {handleSaved}
        {xfetch}
        {notifications}
      />
    {/if}

    {#if showAddChild && item}
      <ItemForm
        {releases}
        {sprints}
        initialParent={item}
        {lookups}
        {users}
        {projectPrefix}
        toggleClose={() => (showAddChild = false)}
        handleSaved={handleChildAdded}
        {xfetch}
        {notifications}
      />
    {/if}

    {#if offer}
      <!-- the next question gets a dialog of its own -->
      {#key offer.field}
        <ChildrenOffer
          question={offerQuestion(offer)}
          onOnly={() => (offers = offers.slice(1))}
          onInclude={moveChildren}
          toggleClose={() => (offers = offers.slice(1))}
        />
      {/key}
    {/if}

    {#if showArchive}
      <DeleteConfirmation
        toggleDelete={() => (showArchive = false)}
        handleDelete={() => changeArchive('archive')}
        confirmText={$LL.workItemArchiveConfirm()}
        confirmBtnText={$LL.workItemArchive()}
        ariaLabel={$LL.workItemArchive()}
        permanent={false}
      />
    {/if}

    {#if showDelete}
      <DeleteConfirmation
        toggleDelete={() => (showDelete = false)}
        {handleDelete}
        confirmText={$LL.workItemDeleteConfirm()}
        confirmBtnText={$LL.delete()}
      />
    {/if}
  </div>
</ProjectPageLayout>
