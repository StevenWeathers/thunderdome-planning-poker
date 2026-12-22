<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ItemForm from '../../components/workitem/ItemForm.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { loadItems } from '../../components/workitem/loadItems';
  import { emptyLookups, loadProjectItemContext } from '../../components/workitem/projectItems';
  import { itemPath, onItemsChanged } from '../../components/workitem/itemModal';
  import { pitchAppetiteName, pitchesByState, pitchStateName } from '../../components/pitch/pitch';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../../components/project/projectWords';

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

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let lookups = $state<ItemLookups>(emptyLookups());
  let users = $state<ItemAssignee[]>([]);
  let pitches = $state<WorkItem[] | null>(null);
  let creating = $state(false);

  const pitchType = $derived(lookups.types.find(type => type.isPitch));
  const groups = $derived(pitchesByState(pitches ?? []));
  const canEdit = $derived(!meta.archivedAt && meta.role !== 'VIEWER');

  function load() {
    if (!pitchType) {
      return;
    }
    loadItems(xfetch, projectPrefix, `typeId=${pitchType.id}`, Infinity)
      .then(list => (pitches = list.items))
      .catch(() => notifications.danger($LL.pitchesLoadError()));
  }

  function backToShaping(item: WorkItem) {
    xfetch(`${projectPrefix}/items/${item.id}/pitch`, { method: 'PUT', body: { state: 'shaping' } })
      .then(load)
      .catch(() => notifications.danger($LL.pitchSaveError()));
  }

  // work items changed in the dialog over this page, or by others
  onItemsChanged(load);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadProjectItemContext(xfetch, projectPrefix)
      .then(context => {
        ({ projectName, meta, lookups, users } = context);
        load();
      })
      .catch(() => notifications.danger($LL.pitchesLoadError()));
  });
</script>

<svelte:head>
  <title>{$LL.pitches()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="pitches"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
  feature="pitches"
>
  <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
    <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">
      {projectName}
      <span class="text-gray-500 dark:text-gray-400">{$LL.pitches()}</span>
    </h1>
    <div class="flex flex-wrap items-center gap-4">
      <a
        class="text-blue-600 hover:underline dark:text-sky-400"
        href="{appRoutes.projects}/{projectId}/pitches/betting"
        data-testid="betting-link"
      >
        {$LL.bettingTable()}
      </a>
      {#if canEdit && pitchType}
        <SolidButton onClick={() => (creating = true)} testid="pitch-create">{$LL.pitchCreate()}</SolidButton>
      {/if}
    </div>
  </div>

  {#if pitches && !pitches.length}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.pitchesNone()}</p>
  {:else}
    {#each groups as group (group.state)}
      {#if group.pitches.length}
        <section class="mb-6" aria-labelledby="pitches-{group.state}" data-testid="pitches-{group.state}">
          <h2 id="pitches-{group.state}" class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
            {pitchStateName($LL, group.state)}
            <span class="text-gray-500 dark:text-gray-400">{group.pitches.length}</span>
          </h2>
          <ul class="divide-y divide-gray-200 rounded-lg bg-white shadow dark:divide-gray-700 dark:bg-gray-800">
            {#each group.pitches as item (item.id)}
              <li class="flex flex-wrap items-center gap-3 px-4 py-3" data-testid="pitch-row">
                <a
                  class="min-w-0 flex-1 break-words text-blue-600 hover:underline dark:text-sky-400"
                  href={itemPath({ projectId, itemId: item.id })}
                >
                  <span class="font-semibold">{item.itemKey}</span>
                  <bdi dir="auto">{item.title}</bdi>
                </a>
                <span class="text-sm text-gray-600 dark:text-gray-400">
                  {pitchAppetiteName($LL, item.pitch?.appetite ?? '')}
                </span>
                {#if item.sprintName}
                  <span class="text-sm text-gray-600 dark:text-gray-400">
                    {$PL.workItemSprint()}: {item.sprintName}
                  </span>
                {/if}
                {#if canEdit && group.state === 'notBet'}
                  <HollowButton onClick={() => backToShaping(item)} testid="pitch-row-shaping">
                    {$LL.pitchBackToShaping()}
                  </HollowButton>
                {/if}
              </li>
            {/each}
          </ul>
        </section>
      {/if}
    {/each}
  {/if}

  {#if creating}
    <ItemForm
      {lookups}
      {users}
      initialTypeId={pitchType?.id}
      {projectPrefix}
      toggleClose={() => (creating = false)}
      handleSaved={() => {
        creating = false;
        load();
      }}
      {xfetch}
      {notifications}
    />
  {/if}
</ProjectPageLayout>
