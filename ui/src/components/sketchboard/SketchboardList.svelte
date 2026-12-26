<script lang="ts">
  import { onMount } from 'svelte';
  import { Copy, FolderInput, Pencil, Star, Trash2 } from '@lucide/svelte';
  import DiagramLabelChip from '../diagram/DiagramLabelChip.svelte';
  import SketchboardLabels from './SketchboardLabels.svelte';
  import SketchboardTemplates from './SketchboardTemplates.svelte';
  import SketchboardTransfer from './SketchboardTransfer.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SketchboardForm from './SketchboardForm.svelte';
  import SketchboardThumbnail from './SketchboardThumbnail.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { importBoard } from './sketchImport';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sketchboard, SketchboardLabel } from '../../types/sketchboard';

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
    /** admins the owner, and so keeps its templates */
    canManage?: boolean;
  }

  let { xfetch, router, notifications, apiPrefix, route, readOnly = false, canManage = false }: Props = $props();

  let labels = $state.raw<SketchboardLabel[]>([]);
  let search = $state('');
  let labelled = $state('');
  let favorites = $state(false);
  let managing = $state<'labels' | 'templates'>();
  let transferring = $state.raw<{ sketchboard: Sketchboard; move: boolean }>();
  let typing: ReturnType<typeof setTimeout>;
  // only the latest of the lists asked for is shown
  let asked = 0;

  const shown = $derived(
    sketchboards.filter(
      board => (!favorites || board.favorite) && (!labelled || (board.labels ?? []).includes(labelled)),
    ),
  );
  const labelsOf = (board: Sketchboard) => labels.filter(label => (board.labels ?? []).includes(label.id));

  function loadLabels() {
    xfetch(`${apiPrefix}/sketchboard-labels`)
      .then(res => res.json())
      .then(result => (labels = result.data))
      // the boards are listed all the same
      .catch(() => {});
  }

  function searching() {
    clearTimeout(typing);
    typing = setTimeout(load, 300);
  }

  function toggleFavorite(board: Sketchboard) {
    const favorite = !board.favorite;
    const set = (value: boolean) =>
      (sketchboards = sketchboards.map(other => (other.id === board.id ? { ...other, favorite: value } : other)));
    set(favorite);
    xfetch(`${apiPrefix}/sketchboards/${board.id}/favorite`, { method: favorite ? 'PUT' : 'DELETE' }).catch(() => {
      set(!favorite);
      notifications.danger($LL.sketchboardSaveError());
    });
  }

  let sketchboards = $state<Sketchboard[]>([]);
  let ready = $state(false);
  let showCreate = $state(false);
  let editing = $state<Sketchboard | null>(null);
  let deleting = $state<Sketchboard | null>(null);

  function load() {
    const ticket = ++asked;
    const query = search.trim() ? `?search=${encodeURIComponent(search.trim())}` : '';
    xfetch(`${apiPrefix}/sketchboards${query}`)
      .then(res => res.json())
      .then(result => {
        if (ticket !== asked) return;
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

  onMount(() => {
    load();
    loadLabels();
    return () => clearTimeout(typing);
  });
</script>

<div class="text-gray-800 dark:text-gray-200">
  <div class="mb-4 flex flex-wrap items-center gap-3">
    <input
      type="search"
      class="min-w-0 flex-1 rounded border border-gray-300 bg-white px-3 py-2 text-gray-900 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-100"
      maxlength="100"
      aria-label={$LL.sketchSearch()}
      placeholder={$LL.sketchSearch()}
      bind:value={search}
      oninput={searching}
    />
    {#if labels.length}
      <select
        class="rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-100"
        aria-label={$LL.sketchLabels()}
        bind:value={labelled}
      >
        <option value="">{$LL.sketchLabelAll()}</option>
        {#each labels as label (label.id)}
          <option value={label.id}>{label.name}</option>
        {/each}
      </select>
    {/if}
    <label class="flex items-center gap-1">
      <input type="checkbox" bind:checked={favorites} />
      {$LL.sketchFavoritesOnly()}
    </label>
    {#if !readOnly}
      <HollowButton onClick={() => (managing = 'labels')} testid="sketchboard-labels">{$LL.sketchLabels()}</HollowButton>
    {/if}
    {#if !readOnly && canManage}
      <HollowButton onClick={() => (managing = 'templates')} testid="sketchboard-templates">
        {$LL.sketchTemplates()}
      </HollowButton>
    {/if}
  </div>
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

  {#if ready && shown.length === 0}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="sketchboards-none">
      {search.trim() || sketchboards.length ? $LL.sketchNoMatch() : $LL.sketchboardsNone()}
    </p>
  {:else}
    <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each shown as sketchboard (sketchboard.id)}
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
                <button
                  type="button"
                  class={sketchboard.favorite ? 'text-amber-500' : 'hover:text-amber-500'}
                  aria-label="{$LL.sketchFavorite()} {sketchboard.name}"
                  aria-pressed={!!sketchboard.favorite}
                  title={$LL.sketchFavorite()}
                  onclick={() => toggleFavorite(sketchboard)}
                >
                  <Star class="h-4 w-4" fill={sketchboard.favorite ? 'currentColor' : 'none'} />
                </button>
                {#if !readOnly}
                  <button
                    type="button"
                    class="hover:text-gray-900 dark:hover:text-white"
                    aria-label="{$LL.sketchClone()} {sketchboard.name}"
                    title={$LL.sketchClone()}
                    onclick={() => (transferring = { sketchboard, move: false })}
                  >
                    <Copy class="h-4 w-4" />
                  </button>
                {/if}
                {#if !readOnly && sketchboard.canDelete}
                  <button
                    type="button"
                    class="hover:text-gray-900 dark:hover:text-white"
                    aria-label="{$LL.sketchMove()} {sketchboard.name}"
                    title={$LL.sketchMove()}
                    onclick={() => (transferring = { sketchboard, move: true })}
                  >
                    <FolderInput class="h-4 w-4" />
                  </button>
                {/if}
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
            {#if labelsOf(sketchboard).length}
              <p class="mt-1 flex flex-wrap gap-1">
                {#each labelsOf(sketchboard) as label (label.id)}
                  <DiagramLabelChip {label} />
                {/each}
              </p>
            {/if}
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
      {labels}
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
  {#if managing === 'labels'}
    <SketchboardLabels
      {xfetch}
      {notifications}
      {apiPrefix}
      onChanged={() => {
        loadLabels();
        load();
      }}
      onClose={() => (managing = undefined)}
    />
  {:else if managing === 'templates'}
    <SketchboardTemplates {xfetch} {notifications} {apiPrefix} onClose={() => (managing = undefined)} />
  {/if}
  {#if transferring}
    <SketchboardTransfer
      {xfetch}
      {notifications}
      {apiPrefix}
      sketchboard={transferring.sketchboard}
      move={transferring.move}
      onDone={() => {
        transferring = undefined;
        load();
      }}
      onClose={() => (transferring = undefined)}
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
