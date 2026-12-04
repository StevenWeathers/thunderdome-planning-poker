<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, Trash2 } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import RoadmapForm from './RoadmapForm.svelte';
  import RoadmapHealthBadge from './RoadmapHealthBadge.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Roadmap } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the roadmaps */
    apiPrefix: string;
    /** the page path of the owner's roadmaps, a roadmap's page is under it */
    route: string;
    /** may create, change and delete roadmaps */
    canManage: boolean;
  }

  let { xfetch, notifications, apiPrefix, route, canManage }: Props = $props();

  let roadmaps = $state<Roadmap[]>([]);
  let ready = $state(false);
  let showCreate = $state(false);
  let editing = $state<Roadmap | null>(null);
  let deleting = $state<Roadmap | null>(null);

  function load() {
    xfetch(`${apiPrefix}/roadmaps`)
      .then(res => res.json())
      .then(result => {
        roadmaps = result.data;
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.roadmapsError());
      });
  }

  function handleDelete() {
    const roadmap = deleting;
    deleting = null;
    if (!roadmap) {
      return;
    }

    xfetch(`${apiPrefix}/roadmaps/${roadmap.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.roadmapDeleted());
        load();
      })
      .catch(() => {
        notifications.danger($LL.roadmapDeleteError());
      });
  }

  function saved() {
    showCreate = false;
    editing = null;
    load();
  }

  onMount(load);
</script>

<div class="text-gray-800 dark:text-gray-200">
  {#if ready && canManage}
    <div class="mb-4 text-right">
      <SolidButton onClick={() => (showCreate = true)} testid="roadmap-create">{$LL.roadmapCreate()}</SolidButton>
    </div>
  {/if}

  {#if ready && roadmaps.length === 0}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="roadmaps-none">{$LL.roadmapsNone()}</p>
  {:else}
    <ul class="space-y-3">
      {#each roadmaps as roadmap (roadmap.id)}
        <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="roadmap-row">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <a
              class="break-words text-lg font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href="{route}/{roadmap.id}"
            >
              {roadmap.name}
            </a>
            <span class="flex items-center gap-3 text-sm text-gray-600 dark:text-gray-400">
              {#if roadmap.health}
                <RoadmapHealthBadge health={roadmap.health} />
              {/if}
              {$LL.roadmapItemCount({ count: roadmap.itemCount })}
              {#if canManage}
                <button
                  type="button"
                  class="hover:text-gray-900 dark:hover:text-white"
                  aria-label="{$LL.edit()} {roadmap.name}"
                  onclick={() => (editing = roadmap)}
                  data-testid="roadmap-edit"
                >
                  <Pencil class="h-4 w-4" />
                </button>
                <button
                  type="button"
                  class="hover:text-red-600"
                  aria-label="{$LL.delete()} {roadmap.name}"
                  onclick={() => (deleting = roadmap)}
                  data-testid="roadmap-delete"
                >
                  <Trash2 class="h-4 w-4" />
                </button>
              {/if}
            </span>
          </div>
          {#if roadmap.description}
            <p class="mt-1 whitespace-pre-line break-words text-sm text-gray-600 dark:text-gray-400">
              {roadmap.description}
            </p>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  {#if showCreate || editing}
    <RoadmapForm
      roadmap={editing}
      {apiPrefix}
      toggleClose={() => {
        showCreate = false;
        editing = null;
      }}
      handleSaved={saved}
      {xfetch}
      {notifications}
    />
  {/if}
  {#if deleting}
    <DeleteConfirmation
      toggleDelete={() => (deleting = null)}
      {handleDelete}
      confirmText={$LL.roadmapDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
</div>
