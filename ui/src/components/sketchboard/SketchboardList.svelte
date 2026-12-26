<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, Trash2 } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SketchboardForm from './SketchboardForm.svelte';
  import SketchboardThumbnail from './SketchboardThumbnail.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { importBoard } from './sketchImport';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sketchboard } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    /** the API path of the owner of the sketchboards */
    apiPrefix: string;
    /** the page path of the owner's sketchboards, a sketchboard's page is under it */
    route: string;
    /** may not create or change sketchboards, as a project's viewers can't */
    readOnly?: boolean;
  }

  let { xfetch, router, notifications, apiPrefix, route, readOnly = false }: Props = $props();

  let sketchboards = $state<Sketchboard[]>([]);
  let ready = $state(false);
  let showCreate = $state(false);
  let editing = $state<Sketchboard | null>(null);
  let deleting = $state<Sketchboard | null>(null);

  function load() {
    xfetch(`${apiPrefix}/sketchboards`)
      .then(res => res.json())
      .then(result => {
        sketchboards = result.data;
        ready = true;
      })
      .catch(() => {
        notifications.danger($LL.sketchboardsError());
      });
  }

  let importer = $state<HTMLInputElement>();
  let importing = $state(false);

  async function handleImport(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const chosen = input.files?.[0];
    input.value = '';
    if (!chosen) return;
    importing = true;
    try {
      const { id, missing } = await importBoard(xfetch, notifications, apiPrefix, chosen);
      if (missing) notifications.danger($LL.sketchPicturesMissing());
      router.route(`${route}/${id}`);
    } catch (error) {
      notifications.danger(error instanceof Error ? $LL.sketchImportInvalid() : $LL.sketchboardSaveError());
      load();
    } finally {
      importing = false;
    }
  }

  function handleDelete() {
    const sketchboard = deleting;
    deleting = null;
    if (!sketchboard) return;

    xfetch(`${apiPrefix}/sketchboards/${sketchboard.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.sketchboardDeleted());
        load();
      })
      .catch(() => {
        notifications.danger($LL.sketchboardDeleteError());
      });
  }

  function saved(created?: Sketchboard) {
    showCreate = false;
    editing = null;
    // a new board is opened, to be drawn on
    if (created) router.route(`${route}/${created.id}`);
    else load();
  }

  onMount(load);
</script>

<div class="text-gray-800 dark:text-gray-200">
  {#if ready && !readOnly}
    <div class="mb-4 flex justify-end gap-2">
      <HollowButton onClick={() => importer?.click()} disabled={importing}>{$LL.sketchImport()}</HollowButton>
      <input
        bind:this={importer}
        type="file"
        accept="application/json,.json"
        class="hidden"
        aria-label={$LL.sketchImport()}
        onchange={handleImport}
      />
      <SolidButton onClick={() => (showCreate = true)} testid="sketchboard-create">{$LL.sketchboardCreate()}</SolidButton>
    </div>
  {/if}

  {#if ready && sketchboards.length === 0}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="sketchboards-none">
      {$LL.sketchboardsNone()}
    </p>
  {:else}
    <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each sketchboards as sketchboard (sketchboard.id)}
        <li class="overflow-hidden rounded-lg bg-white shadow dark:bg-gray-800" data-testid="sketchboard-card">
          <a href="{route}/{sketchboard.id}" tabindex="-1" aria-hidden="true">
            {#key sketchboard.updatedAt}
              <SketchboardThumbnail {xfetch} path="{apiPrefix}/sketchboards/{sketchboard.id}" background={sketchboard.background} />
            {/key}
          </a>
          <div class="border-t border-gray-200 p-3 dark:border-gray-700">
            <div class="flex items-start justify-between gap-2">
              <a
                class="min-w-0 break-words font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                href="{route}/{sketchboard.id}"
              >
                {sketchboard.name}
              </a>
              <span class="flex items-center gap-3 text-gray-600 dark:text-gray-400">
                {#if !readOnly}
                  <button
                    type="button"
                    class="hover:text-gray-900 dark:hover:text-white"
                    aria-label="{$LL.edit()} {sketchboard.name}"
                    onclick={() => (editing = sketchboard)}
                  >
                    <Pencil class="h-4 w-4" />
                  </button>
                {/if}
                {#if !readOnly && sketchboard.canDelete}
                  <button
                    type="button"
                    class="hover:text-red-600"
                    aria-label="{$LL.delete()} {sketchboard.name}"
                    onclick={() => (deleting = sketchboard)}
                  >
                    <Trash2 class="h-4 w-4" />
                  </button>
                {/if}
              </span>
            </div>
            {#if sketchboard.description}
              <p class="mt-1 line-clamp-2 break-words text-sm text-gray-600 dark:text-gray-400">
                {sketchboard.description}
              </p>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  {/if}

  {#if showCreate || editing}
    <SketchboardForm
      sketchboard={editing}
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
      confirmText={$LL.sketchboardDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
</div>
