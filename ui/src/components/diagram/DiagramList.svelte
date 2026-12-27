<script lang="ts">
  import { onMount } from 'svelte';
  import { Copy, FolderInput, Trash2 } from '@lucide/svelte';
  import type { Snippet } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DiagramTransfer from './DiagramTransfer.svelte';
  import DiagramLabels from './DiagramLabels.svelte';
  import DiagramJsonImport from './DiagramJsonImport.svelte';
  import DiagramSqlImport from './DiagramSqlImport.svelte';
  import DiagramTemplates from './DiagramTemplates.svelte';
  import DiagramMermaidImport from './DiagramMermaidImport.svelte';
  import DiagramLabelChip from './DiagramLabelChip.svelte';
  import FavoriteButton from '../global/FavoriteButton.svelte';
  import { matchShapes, type DiagramMatch } from './diagramSearch';
  import { withImages } from './diagramImages';
  import { diagramSvg } from './diagramRender';
  import { diagramFilesPrefix, diagramProjectId } from './diagramScope';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Diagram, DiagramData } from '../../types/diagram';

  // the diagrams of one owner, to open, start, copy, move and delete
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    /** the API path of the owner */
    apiPrefix: string;
    /** the page path of its diagrams */
    route: string;
    canEdit: boolean;
    /** manages its templates, and a project's labels */
    isAdmin: boolean;
    heading: Snippet;
  }

  let { xfetch, router, notifications, apiPrefix, route, canEdit, isAdmin, heading }: Props = $props();

  let diagrams = $state<Diagram[]>([]);
  let ready = $state(false);
  let creating = $state(false);
  let importing = $state(false);
  let importingMermaid = $state(false);
  let choosingTemplate = $state(false);
  let deleting = $state<Diagram | null>(null);
  let search = $state('');
  let labelId = $state('');
  let favoritesOnly = $state(false);
  let managing = $state(false);
  let transfer = $state.raw<{ diagram: Diagram; mode: 'clone' | 'move' } | null>(null);

  // the labels some diagram has, which are the ones there is something to filter by
  const used = $derived(
    [...new Map(diagrams.flatMap(diagram => diagram.labels ?? []).map(label => [label.id, label])).values()].sort(
      (a, b) => a.name.localeCompare(b.name),
    ),
  );
  // what of each drawing mentions what is searched for
  const matches = $derived.by(() => {
    const words = search.trim().toLocaleLowerCase();

    return new Map<string, DiagramMatch[]>(diagrams.map(d => [d.id, matchShapes(d.data, words)]));
  });
  const shown = $derived.by(() => {
    const words = search.trim().toLocaleLowerCase();

    // favorites first, each part in the order it came in
    return [...diagrams.filter(d => d.favorite), ...diagrams.filter(d => !d.favorite)].filter(
      diagram =>
        (!favoritesOnly || diagram.favorite) &&
        (!labelId || diagram.labels?.some(label => label.id === labelId)) &&
        (!words ||
          `${diagram.name}\n${diagram.description ?? ''}`.toLocaleLowerCase().includes(words) ||
          !!matches.get(diagram.id)?.length),
    );
  });

  const thumbnail = (data: DiagramData) => `data:image/svg+xml;charset=utf-8,${encodeURIComponent(diagramSvg(data).svg)}`;

  function load() {
    xfetch(`${apiPrefix}/diagrams`)
      .then(res => res.json())
      .then(result => {
        diagrams = result.data;
        ready = true;
      })
      .catch(() => notifications.danger($LL.diagramLoadError()));
  }

  function create() {
    creating = true;
    xfetch(`${apiPrefix}/diagrams`, { body: { name: $LL.diagramUntitled(), data: { nodes: [], edges: [] } } })
      .then(res => res.json())
      .then(result => router.route(`${route}/${result.data.id}`))
      .catch(error => {
        creating = false;
        notifications.danger(error?.[1]?.status === 409 ? $LL.diagramLimit() : $LL.diagramSaveError());
      });
  }

  function remove(diagram: Diagram) {
    xfetch(`${apiPrefix}/diagrams/${diagram.id}`, { method: 'DELETE' })
      .then(() => {
        deleting = null;
        load();
      })
      .catch(() => notifications.danger($LL.diagramSaveError()));
  }

  onMount(load);
</script>

  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      {@render heading()}
      <div class="flex flex-wrap items-center gap-2">
        {#if ready && canEdit && (isAdmin || !diagramProjectId(apiPrefix))}
          <HollowButton onClick={() => (managing = true)} testid="diagram-labels">{$LL.diagramLabels()}</HollowButton>
        {/if}
        {#if ready && canEdit}
          <DiagramJsonImport
            {xfetch}
            {notifications}
            {apiPrefix}
            onDone={id => router.route(`${route}/${id}`)}
          />
          <HollowButton onClick={() => (importing = true)} testid="diagram-sql-open">{$LL.diagramSqlImport()}</HollowButton>
          <HollowButton onClick={() => (importingMermaid = true)} testid="diagram-mermaid-open">
            {$LL.diagramMermaidImport()}
          </HollowButton>
          <HollowButton onClick={() => (choosingTemplate = true)} testid="diagram-templates-open">
            {$LL.diagramTemplates()}
          </HollowButton>
          <SolidButton onClick={create} disabled={creating} testid="diagram-create">{$LL.diagramCreate()}</SolidButton>
        {/if}
      </div>
    </div>

    {#if ready && diagrams.length === 0}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.diagramsNone()}</p>
    {/if}
    {#if diagrams.length}
      <div class="mb-4 flex flex-wrap gap-2">
        <input
          type="search"
          class="min-w-0 flex-1 rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          aria-label={$LL.diagramSearch()}
          placeholder={$LL.diagramSearch()}
          bind:value={search}
          data-testid="diagram-search"
        />
        {#if used.length}
          <select
            class="rounded border border-gray-300 bg-white p-2 pe-8 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
            aria-label={$LL.diagramFilterLabel()}
            bind:value={labelId}
            data-testid="diagram-filter-label"
          >
            <option value="">{$LL.diagramFilterAll()}</option>
            {#each used as label (label.id)}
              <option value={label.id}>{label.name}</option>
            {/each}
          </select>
        {/if}
        <label class="flex items-center gap-1">
          <input type="checkbox" bind:checked={favoritesOnly} data-testid="diagram-favorites-only" />
          {$LL.projectFavoritesOnly()}
        </label>
      </div>
    {/if}
    {#if diagrams.length && !shown.length}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.diagramNoMatches()}</p>
    {/if}
    <ul class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each shown as diagram (diagram.id)}
        {@const found = matches.get(diagram.id) ?? []}
        {@const show = found.length ? `?show=${encodeURIComponent(found[0].id)}` : ''}
        <li class="relative overflow-hidden rounded-lg bg-white shadow dark:bg-gray-800" data-testid="diagram-row">
          <div class="absolute end-2 top-2 rounded bg-white/90 dark:bg-gray-800/90">
            <FavoriteButton
              {xfetch}
              {notifications}
              url="{apiPrefix}/diagrams/{diagram.id}/favorite"
              addLabel={$LL.projectFavoriteAdd({ name: diagram.name })}
              removeLabel={$LL.projectFavoriteRemove({ name: diagram.name })}
              errorMessage={$LL.projectFavoriteError()}
              testid="diagram-favorite"
              favorite={!!diagram.favorite}
              onChange={favorite => (diagram.favorite = favorite)}
            />
          </div>
          <a href="{route}/{diagram.id}{show}" class="block">
            <div class="flex h-40 items-center justify-center bg-white p-2">
              {#await withImages(diagramFilesPrefix(apiPrefix), diagram.data) then drawing}
                <img src={thumbnail(drawing)} alt="" class="max-h-full max-w-full" />
              {/await}
            </div>
            <span class="block break-words px-4 pt-3 text-lg font-semibold text-blue-600 dark:text-sky-400">
              {diagram.name}
            </span>
          </a>
          {#if diagram.description}
            <p class="line-clamp-2 break-words px-4 text-sm text-gray-700 dark:text-gray-300" dir="auto">
              {diagram.description}
            </p>
          {/if}
          {#if found.length}
            <p class="break-words px-4 py-1 text-sm text-gray-700 dark:text-gray-300" data-testid="diagram-match">
              <mark class="bg-yellow-200 text-gray-900 dark:bg-yellow-700 dark:text-white" dir="auto"
                >{found[0].line}</mark
              >
              {#if found.length > 1}
                <span class="text-gray-600 dark:text-gray-400">{$LL.diagramMoreMatches({ count: found.length - 1 })}</span>
              {/if}
            </p>
          {/if}
          {#if diagram.labels?.length}
            <div class="flex flex-wrap gap-1 px-4 py-1">
              {#each diagram.labels as label (label.id)}
                <DiagramLabelChip {label} />
              {/each}
            </div>
          {/if}
          <div class="flex items-center justify-between gap-2 px-4 pb-3 text-sm text-gray-600 dark:text-gray-400">
            <span>
              {diagram.version ? $LL.diagramVersionNumber({ version: diagram.version }) : $LL.diagramUnpublished()}
            </span>
            {#if canEdit}
              <span class="flex items-center gap-3">
                <button
                  type="button"
                  class="hover:text-gray-900 dark:hover:text-white"
                  aria-label="{$LL.diagramClone()} {diagram.name}"
                  title={$LL.diagramClone()}
                  onclick={() => (transfer = { diagram, mode: 'clone' })}
                  data-testid="diagram-clone"
                >
                  <Copy class="h-4 w-4" />
                </button>
                {#if diagram.canDelete}
                  <button
                    type="button"
                    class="hover:text-gray-900 dark:hover:text-white"
                    aria-label="{$LL.diagramMove()} {diagram.name}"
                    title={$LL.diagramMove()}
                    onclick={() => (transfer = { diagram, mode: 'move' })}
                    data-testid="diagram-move"
                  >
                    <FolderInput class="h-4 w-4" />
                  </button>
                  <button
                    type="button"
                    class="hover:text-red-600"
                    aria-label="{$LL.delete()} {diagram.name}"
                    title={$LL.delete()}
                    onclick={() => (deleting = diagram)}
                    data-testid="diagram-delete"
                  >
                    <Trash2 class="h-4 w-4" />
                  </button>
                {/if}
              </span>
            {/if}
          </div>
        </li>
      {/each}
    </ul>

    {#if transfer}
      <DiagramTransfer
        {xfetch}
        {notifications}
        {apiPrefix}
        {route}
        diagram={transfer.diagram}
        mode={transfer.mode}
        onDone={where => {
          const moved = transfer?.mode === 'move';
          transfer = null;
          if (moved) {
            notifications.success($LL.diagramMoved());
            load();
          } else {
            router.route(`${where.route}/${where.diagramId}`);
          }
        }}
        onClose={() => (transfer = null)}
      />
    {/if}

    {#if importing}
      <DiagramSqlImport
        {xfetch}
        {notifications}
        {apiPrefix}
        onDone={diagramId => router.route(`${route}/${diagramId}`)}
        onClose={() => (importing = false)}
      />
    {/if}

    {#if choosingTemplate}
      <DiagramTemplates
        {xfetch}
        {notifications}
        {apiPrefix}
        {isAdmin}
        onDone={diagramId => router.route(`${route}/${diagramId}`)}
        onClose={() => (choosingTemplate = false)}
      />
    {/if}

    {#if importingMermaid}
      <DiagramMermaidImport
        {xfetch}
        {notifications}
        {apiPrefix}
        onDone={diagramId => router.route(`${route}/${diagramId}`)}
        onClose={() => (importingMermaid = false)}
      />
    {/if}

    {#if managing}
      <DiagramLabels
        {xfetch}
        {notifications}
        projectPrefix={apiPrefix}
        onChanged={() => {
          labelId = '';
          load();
        }}
        onClose={() => (managing = false)}
      />
    {/if}

    {#if deleting}
      <DeleteConfirmation
        confirmText={$LL.diagramDeleteConfirm({ name: deleting.name })}
        confirmBtnText={$LL.delete()}
        toggleDelete={() => (deleting = null)}
        handleDelete={() => remove(deleting!)}
      />
    {/if}
  </div>
