<script lang="ts">
  import { untrack } from 'svelte';
  import { X } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { diagramImage } from '../diagram/diagramImage';
  import { withImages } from '../diagram/diagramImages';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Diagram, ItemDiagram } from '../../types/diagram';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    projectId: string;
    itemId: string;
    /** changes when the item does, which reads the list again */
    version?: string;
    readOnly?: boolean;
  }

  let { xfetch, notifications, projectPrefix, projectId, itemId, version = '', readOnly = false }: Props = $props();

  let diagrams = $state.raw<ItemDiagram[]>([]);
  let loaded = $state(false);
  // the project's diagrams while one is being chosen, null otherwise
  let choices = $state.raw<Diagram[] | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  const base = $derived(`${projectPrefix}/items/${itemId}/diagrams`);
  const json = (path: string) => xfetch(path).then(res => res.json());
  const failed = () => notifications.danger($LL.workItemDiagramError());

  function load() {
    const request = ++latest;

    json(base)
      .then(result => {
        if (request === latest) {
          diagrams = result.data;
          loaded = true;
        }
      })
      .catch(() => notifications.danger($LL.diagramLoadError()));
  }

  let shown = '';
  $effect(() => {
    const item = itemId;
    version;
    untrack(() => {
      if (shown !== item) {
        shown = item;
        diagrams = [];
        loaded = false;
        choices = null;
      }
      load();
    });
  });

  function choose() {
    if (choices) {
      choices = null;
      return;
    }
    json(`${projectPrefix}/diagrams`)
      .then(result => (choices = result.data))
      .catch(failed);
  }

  const offered = $derived(choices?.filter(choice => !diagrams.some(d => d.id === choice.id && d.attached)) ?? []);

  function change(diagramId: string, method: 'PUT' | 'DELETE') {
    xfetch(`${base}/${diagramId}`, { method })
      .then(() => {
        notifications.success(method === 'PUT' ? $LL.workItemDiagramAdded() : $LL.workItemDiagramRemoved());
        choices = null;
        load();
      })
      .catch(() => {
        failed();
        load();
      });
  }
</script>

{#if loaded && (!readOnly || diagrams.length)}
  <section class="mt-8" aria-labelledby="item-diagrams-heading" data-testid="item-diagrams">
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2 id="item-diagrams-heading" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.workItemDiagrams()}
      </h2>
      {#if !readOnly}
        <HollowButton onClick={choose} testid="item-add-diagram">
          {choices ? $LL.cancel() : $LL.workItemDiagramAdd()}
        </HollowButton>
      {/if}
    </div>

    {#if choices && !readOnly}
      {#if offered.length}
        <select
          class="mb-3 w-full rounded border-2 border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
          aria-label={$LL.workItemDiagramChoose()}
          data-testid="item-diagram-choose"
          onchange={event => event.currentTarget.value && change(event.currentTarget.value, 'PUT')}
        >
          <option value="">{$LL.workItemDiagramChoose()}</option>
          {#each offered as choice (choice.id)}
            <option value={choice.id}>{choice.name}</option>
          {/each}
        </select>
      {:else}
        <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.diagramsNone()}</p>
      {/if}
    {/if}

    {#if diagrams.length}
      <ul class="grid gap-3 sm:grid-cols-2">
        {#each diagrams as diagram (diagram.id)}
          {@const href = `${appRoutes.projects}/${projectId}/diagrams/${diagram.id}`}
          <li class="rounded-lg bg-white p-3 shadow dark:bg-gray-800" data-testid="item-diagram">
            <a class="flex h-32 items-center justify-center overflow-hidden" {href} tabindex="-1" aria-hidden="true">
              {#await withImages(projectPrefix, diagram.data) then drawing}
                <img class="max-h-full max-w-full dark:hidden" src={diagramImage(drawing).src} alt="" />
                <img class="hidden max-h-full max-w-full dark:block" src={diagramImage(drawing, 'dark').src} alt="" />
              {/await}
            </a>
            <div class="mt-2 flex items-center gap-2">
              <div class="min-w-0 flex-1 break-words">
                <a
                  class="font-medium text-blue-600 hover:underline dark:text-sky-400"
                  {href}
                  dir="auto">{diagram.name}</a
                >
                {#if diagram.onShape}
                  <div class="text-sm text-gray-500 dark:text-gray-400">{$LL.workItemDiagramOnShape()}</div>
                {/if}
              </div>
              {#if !readOnly && diagram.attached}
                {@const label = $LL.workItemDiagramRemove({ name: diagram.name })}
                <button
                  type="button"
                  class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 dark:hover:bg-gray-700 dark:hover:text-red-300"
                  aria-label={label}
                  title={label}
                  onclick={() => change(diagram.id, 'DELETE')}
                >
                  <X class="h-4 w-4" aria-hidden="true" />
                </button>
              {/if}
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}
