<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ItemDetail from '../../components/workitem/ItemDetail.svelte';
  import { onItemsChanged } from '../../components/workitem/itemModal';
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

  onItemsChanged(() => (reloads += 1));

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    signedIn = true;
  });
</script>

<svelte:head>
  <title>{item ? `${item.itemKey} ${item.title}` : $LL.workItems()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="items" {projectId} canManage={meta.canManage}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8">
    {#if signedIn}
      <!-- following a link to a parent or child keeps this page and changes its item, which starts over -->
      {#key `${itemId}:${reloads}`}
        <ItemDetail
          {projectId}
          {itemId}
          onLoaded={context => (meta = context.meta)}
          onItem={loaded => (item = loaded)}
          onDeleted={() => router.route(`${appRoutes.projects}/${projectId}/items`)}
          {xfetch}
          {notifications}
        />
      {/key}
    {/if}
  </div>
</ProjectPageLayout>
