<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import DiscardConfirmation from '../../components/workitem/DiscardConfirmation.svelte';
  import ItemDetail from '../../components/workitem/ItemDetail.svelte';
  import { itemPath, onItemsChanged, parseItemPath } from '../../components/workitem/itemModal';
  import { guardLeaving } from '../../leaveGuard';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    itemId: string;
  }

  let { xfetch, router, notifications, projectId, itemId }: Props = $props();

  let meta = $state<Partial<ProjectMeta>>({});
  let item = $state<WorkItem | null>(null);
  // counts up to read everything again after changes made in a dialog over the page
  let reloads = $state(0);
  let signedIn = $state(false);
  let dirty = false;
  // what to do once the unsaved text is given up
  let leaving = $state<(() => void) | null>(null);

  function discard() {
    const proceed = leaving;
    leaving = null;
    dirty = false;
    proceed?.();
  }

  // other people's changes are read by the item itself, which starts over for these and would lose what is typed
  onItemsChanged(() => (reloads += 1), { remote: false });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    signedIn = true;

    return guardLeaving({
      // a dialog opened over the page leaves it where it is
      holds: to => dirty && (!to || parseItemPath(to.pathname)?.itemId !== itemId),
      ask: proceed => (leaving = proceed),
    });
  });
</script>

<svelte:head>
  <title>{item ? `${item.itemKey} ${item.title}` : $LL.workItems()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="items" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    {#if signedIn}
      <!-- following a link to a parent or child keeps this page and changes its item, which starts over -->
      {#key `${itemId}:${reloads}`}
        <ItemDetail
          {projectId}
          {itemId}
          onLoaded={context => (meta = context.meta)}
          onItem={loaded => (item = loaded)}
          onDirty={value => (dirty = value)}
          onCloned={clone => router.route(itemPath({ projectId, itemId: clone.id }))}
          onStep={ref => router.route(itemPath(ref))}
          onMoved={where => {
            dirty = false;
            router.route(itemPath(where));
          }}
          onDeleted={() => {
            // there is nothing left to save it to
            dirty = false;
            router.route(`${appRoutes.projects}/${projectId}/items`);
          }}
          {xfetch}
          {notifications}
        />
      {/key}
    {/if}
  </div>
</ProjectPageLayout>

{#if leaving}
  <DiscardConfirmation onKeep={() => (leaving = null)} onDiscard={discard} />
{/if}
