<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import ItemList from '../../components/workitem/ItemList.svelte';
  import ReleaseForm from '../../components/release/ReleaseForm.svelte';
  import ProgressBar from '../../components/workitem/ProgressBar.svelte';
  import SkillGaps from '../../components/workitem/SkillGaps.svelte';
  import ReleaseState from '../../components/release/ReleaseState.svelte';
  import ReleaseNotes from '../../components/release/ReleaseNotes.svelte';
  import TestSummary from '../../components/testing/TestSummary.svelte';
  import { featureEnabled } from '../../components/project/projectFeatures';
  import ShipRelease, { type Unfinished } from '../../components/release/ShipRelease.svelte';
  import AddReleaseItems from '../../components/release/AddReleaseItems.svelte';
  import ChildrenOffer from '../../components/workitem/ChildrenOffer.svelte';
  import { itemPageSize, loadItems } from '../../components/workitem/loadItems';
  import { emptyLookups, loadProjectItemContext } from '../../components/workitem/projectItems';
  import { apiErrorCode, categoryCount, itemCategories, itemCategoryName } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import { onItemsChanged } from '../../components/workitem/itemModal';
  import LL from '../../i18n/i18n-svelte';
  import { provideViewOnly } from '../../components/global/viewOnly';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';
  import type { ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    releaseId: string;
  }

  let { xfetch, router, notifications, projectId, releaseId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  const viewOnly = $derived(meta.role === 'VIEWER');
  provideViewOnly(() => viewOnly);
  let lookups = $state<ItemLookups>(emptyLookups());
  let releases = $state<Release[]>([]);
  let items = $state<WorkItem[]>([]);
  let itemCount = $state(0);
  // how many items have been asked for, so that a reload keeps what was shown
  let wanted = itemPageSize;
  let ready = $state(false);
  let showEdit = $state(false);
  let showDelete = $state(false);
  let showShip = $state(false);
  let showAdd = $state(false);
  // whether release notes are written, which deleting the release takes with it
  let hasNotes = $state(false);
  // whether those are a draft a feedback portal can show, which releasing offers to publish
  let publishable = $state(false);
  // the item whose removal waits on what happens to those under it
  let removing = $state<WorkItem | null>(null);

  const release = $derived(releases.find(entry => entry.id === releaseId));
  const targets = $derived(releases.filter(entry => entry.id !== releaseId && !entry.releasedAt));
  const isAdmin = $derived(meta.role === 'ADMIN' || validateUserIsAdmin($user));
  // only admins take items out of a released release
  const canRemove = $derived(!viewOnly && (!release?.releasedAt || isAdmin));
  const categoryOf = (item: WorkItem) =>
    lookups.statuses.find(status => status.id === item.statusId)?.category || 'todo';
  const groups = $derived(
    itemCategories
      .map(category => ({ category, items: items.filter(item => categoryOf(item) === category) }))
      .filter(group => group.items.length),
  );

  // a slower, older response must not replace a newer one
  let request = 0;

  function refresh() {
    const current = ++request;
    const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

    Promise.all([data('/releases'), loadItems(xfetch, projectPrefix, `releaseId=${releaseId}`, wanted)])
      .then(([releaseResult, list]) => {
        if (current !== request) {
          return;
        }
        releases = releaseResult.data;
        ({ items, count: itemCount } = list);
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.releaseError());
      });
  }

  function loadMore() {
    wanted += itemPageSize;
    refresh();
  }

  const releaseErrors: Record<string, () => string> = {
    RELEASE_RELEASED: () => $LL.releaseReleasedError(),
    RELEASE_REMOVE_FORBIDDEN: () => $LL.releaseRemoveForbidden(),
    RELEASE_NOTES_PORTAL_OFF: () => $LL.releaseNotesPublishNeedsPortal(),
  };

  /** runs a change to the release, then shows what it left */
  function change(path: string, method: string, body: object | undefined, done: string, failed: () => string) {
    return xfetch(`${projectPrefix}${path}`, { method, body })
      .then(() => {
        notifications.success(done);
        refresh();
      })
      .catch(async error => {
        const message = releaseErrors[await apiErrorCode(error)] ?? failed;
        notifications.danger(message());
        refresh();
      });
  }

  function ship(unfinished: Unfinished, targetReleaseId: string, publishReleaseNotes: boolean) {
    showShip = false;
    change(
      `/releases/${releaseId}/release`,
      'POST',
      { unfinished, targetReleaseId, publishReleaseNotes },
      $LL.releaseShipped(),
      $LL.releaseSaveError,
    );
  }

  function reopen() {
    change(`/releases/${releaseId}/reopen`, 'POST', undefined, $LL.releaseReopened(), $LL.releaseSaveError);
  }

  function takeOut(item: WorkItem, includeChildren: boolean) {
    removing = null;
    change(
      '/item-release',
      'PUT',
      { itemIds: [item.id], releaseId: '', includeChildren },
      $LL.releaseItemsUpdated(),
      $LL.releaseItemsError,
    );
  }

  async function handleRemove(item: WorkItem) {
    let hasChildren = items.some(other => other.parentId === item.id);
    // those under it may be among the items not loaded
    if (!hasChildren && itemCount > items.length) {
      try {
        const query = `releaseId=${releaseId}&parentId=${item.id}&limit=1`;
        const result = await (await xfetch(`${projectPrefix}/items?${query}`)).json();
        hasChildren = result.meta.count > 0;
      } catch {
        notifications.danger($LL.releaseItemsError());
        return;
      }
    }
    if (hasChildren) {
      removing = item;
    } else {
      takeOut(item, false);
    }
  }

  function handleDelete() {
    showDelete = false;
    xfetch(`${projectPrefix}/releases/${releaseId}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.releaseDeleted());
        router.route(`${appRoutes.projects}/${projectId}/releases`);
      })
      .catch(() => {
        notifications.danger($LL.releaseSaveError());
      });
  }

  // work items changed in the dialog over this page
  onItemsChanged(() => {
    if (ready) {
      refresh();
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups } = context);
        refresh();
      })
      .catch(function () {
        notifications.danger($LL.releaseError());
      });
  });

  const linkClass = 'text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600';
</script>

<svelte:head>
  <title>{release?.name ?? $LL.releases()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="releases" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <nav class="mb-4 text-sm">
      <a class={linkClass} href="{appRoutes.projects}/{projectId}">{projectName}</a>
      <span class="mx-1" aria-hidden="true">/</span>
      <a class={linkClass} href="{appRoutes.projects}/{projectId}/releases">{$LL.releases()}</a>
    </nav>

    {#if ready && !release}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.releaseNotFound()}</p>
    {:else if release}
      <div class="mb-4 flex flex-wrap items-start justify-between gap-4">
        <h1
          class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white"
          data-testid="release-title"
        >
          {release.name}
        </h1>
        {#if isAdmin}
          <div class="flex flex-wrap gap-2">
            {#if release.releasedAt}
              <HollowButton color="blue" onClick={reopen} testid="release-reopen">{$LL.releaseReopen()}</HollowButton>
            {:else}
              <SolidButton onClick={() => (showShip = true)} testid="release-ship">{$LL.releaseShip()}</SolidButton>
            {/if}
            <HollowButton onClick={() => (showEdit = true)} testid="release-edit">{$LL.edit()}</HollowButton>
            <HollowButton color="red" onClick={() => (showDelete = true)} testid="release-delete">
              {$LL.delete()}
            </HollowButton>
          </div>
        {/if}
      </div>

      <div class="mb-3"><ReleaseState {release} /></div>
      {#if release.description}
        <p class="mb-4 whitespace-pre-wrap break-words">{release.description}</p>
      {/if}
      <div class="mb-6"><ProgressBar progress={release.progress} /></div>

      {#key releaseId}
        <ReleaseNotes
          {xfetch}
          {notifications}
          {projectPrefix}
          {releaseId}
          isAdmin={isAdmin && !meta.archivedAt}
          released={!!release.releasedAt}
          onLoaded={notes => {
            hasNotes = notes.version > 0;
            publishable = hasNotes && !notes.publishedAt && !!notes.portalSlug;
          }}
        />
      {/key}

      {#if !release.releasedAt}
        <SkillGaps {xfetch} {notifications} {projectId} path="{projectPrefix}/releases/{releaseId}" revision={items} />
      {/if}

      {#if featureEnabled(meta.disabledFeatures, 'tests')}
        {#key releaseId}
          <TestSummary {xfetch} {notifications} {projectId} {releaseId} />
        {/key}
      {/if}

      {#if release.releasedAt && isAdmin}
        <p class="mb-4">
          <a
            class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
            href="{appRoutes.projects}/{projectId}/peer-reviews?release={encodeURIComponent(release.name)}"
          >
            {$LL.projectReviewStart()}
          </a>
        </p>
      {/if}
      {#if !release.releasedAt && !viewOnly}
        <div class="mb-4 flex justify-end">
          <HollowButton onClick={() => (showAdd = true)} testid="release-add">{$LL.releaseAddItems()}</HollowButton>
        </div>
      {/if}

      {#if items.length === 0}
        <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.releaseEmpty()}</p>
      {/if}
      {#each groups as group (group.category)}
        <section class="mb-4" aria-labelledby="release-{group.category}" data-testid="release-items-{group.category}">
          <h2 id="release-{group.category}" class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">
            {itemCategoryName(group.category, $LL)}
            <span class="text-gray-500 dark:text-gray-400">{categoryCount(release.progress, group.category)}</span>
          </h2>
          <div class="rounded-lg bg-white shadow dark:bg-gray-800">
            <ItemList items={group.items} {lookups} {projectId} showRelease={false}>
              {#snippet action(item: WorkItem)}
                {#if canRemove}
                  {@const label = $LL.releaseRemoveItem({ key: item.itemKey })}
                  <button
                    type="button"
                    class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700 dark:hover:text-red-300"
                    aria-label={label}
                    title={label}
                    onclick={() => handleRemove(item)}
                  >
                    <X class="h-4 w-4" aria-hidden="true" />
                  </button>
                {/if}
              {/snippet}
            </ItemList>
          </div>
        </section>
      {/each}
      {#if itemCount > items.length}
        <div class="flex flex-wrap items-center gap-3">
          <p class="text-amber-700 dark:text-amber-300" role="status">
            {$LL.backlogTruncated({ count: items.length })}
          </p>
          <HollowButton color="blue" onClick={loadMore} testid="load-more">{$LL.projectLoadMore()}</HollowButton>
        </div>
      {/if}
    {/if}

    {#if showEdit && release}
      <ReleaseForm
        {release}
        {projectPrefix}
        toggleClose={() => (showEdit = false)}
        handleSaved={() => {
          showEdit = false;
          refresh();
        }}
        {xfetch}
        {notifications}
      />
    {/if}
    {#if showShip && release}
      <ShipRelease
        {release}
        {targets}
        hasDraft={publishable}
        toggleClose={() => (showShip = false)}
        onShip={ship}
      />
    {/if}
    {#if showAdd}
      <AddReleaseItems
        {releaseId}
        {projectPrefix}
        toggleClose={() => (showAdd = false)}
        handleAdded={() => {
          showAdd = false;
          refresh();
        }}
        {xfetch}
        {notifications}
      />
    {/if}
    {#if removing}
      {@const item = removing}
      <ChildrenOffer
        question={$LL.releaseChildrenRemove()}
        onOnly={() => takeOut(item, false)}
        onInclude={() => takeOut(item, true)}
        toggleClose={() => (removing = null)}
      />
    {/if}
    {#if showDelete}
      <DeleteConfirmation
        toggleDelete={() => (showDelete = false)}
        {handleDelete}
        confirmText={hasNotes ? $LL.releaseDeleteNotesConfirm() : $LL.releaseDeleteConfirm()}
        confirmBtnText={$LL.delete()}
      />
    {/if}
  </div>
</ProjectPageLayout>
