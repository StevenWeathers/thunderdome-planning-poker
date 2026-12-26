<script lang="ts">
  import { untrack } from 'svelte';
  import { X } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SketchboardThumbnail from '../sketchboard/SketchboardThumbnail.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemSketchboard, Sketchboard } from '../../types/sketchboard';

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

  let boards = $state.raw<ItemSketchboard[]>([]);
  let loaded = $state(false);
  // the project's boards while one is being chosen, null otherwise
  let choices = $state.raw<Sketchboard[] | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  const base = $derived(`${projectPrefix}/items/${itemId}/sketchboards`);
  const json = (path: string) => xfetch(path).then(res => res.json());
  const failed = () => notifications.danger($LL.workItemSketchboardError());

  function load() {
    const request = ++latest;

    json(base)
      .then(result => {
        if (request === latest) {
          boards = result.data;
          loaded = true;
        }
      })
      .catch(() => notifications.danger($LL.sketchboardLoadError()));
  }

  let shown = '';
  $effect(() => {
    const item = itemId;
    version;
    untrack(() => {
      if (shown !== item) {
        shown = item;
        boards = [];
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
    json(`${projectPrefix}/sketchboards`)
      .then(result => (choices = result.data))
      .catch(failed);
  }

  const offered = $derived(choices?.filter(choice => !boards.some(d => d.id === choice.id && d.attached)) ?? []);

  function change(sketchboardId: string, method: 'PUT' | 'DELETE') {
    xfetch(`${base}/${sketchboardId}`, { method })
      .then(() => {
        notifications.success(method === 'PUT' ? $LL.workItemSketchboardAdded() : $LL.workItemSketchboardRemoved());
        choices = null;
        load();
      })
      .catch(() => {
        failed();
        load();
      });
  }
</script>

{#if loaded && (!readOnly || boards.length)}
  <section class="mt-8" aria-labelledby="item-sketchboards-heading" data-testid="item-sketchboards">
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2 id="item-sketchboards-heading" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.sketchboards()}
      </h2>
      {#if !readOnly}
        <HollowButton onClick={choose} testid="item-add-sketchboard">
          {choices ? $LL.cancel() : $LL.workItemSketchboardAdd()}
        </HollowButton>
      {/if}
    </div>

    {#if choices && !readOnly}
      {#if offered.length}
        <select
          class="mb-3 w-full rounded border-2 border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
          aria-label={$LL.workItemSketchboardChoose()}
          data-testid="item-sketchboard-choose"
          onchange={event => event.currentTarget.value && change(event.currentTarget.value, 'PUT')}
        >
          <option value="">{$LL.workItemSketchboardChoose()}</option>
          {#each offered as choice (choice.id)}
            <option value={choice.id}>{choice.name}</option>
          {/each}
        </select>
      {:else}
        <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.workItemSketchboardNone()}</p>
      {/if}
    {/if}

    {#if boards.length}
      <ul class="grid gap-3 sm:grid-cols-2">
        {#each boards as board (board.id)}
          {@const href = `${appRoutes.projects}/${projectId}/sketchboards/${board.id}`}
          <li class="rounded-lg bg-white p-3 shadow dark:bg-gray-800" data-testid="item-sketchboard">
            <a class="block overflow-hidden rounded" {href} tabindex="-1" aria-hidden="true">
              <SketchboardThumbnail {xfetch} path="{projectPrefix}/sketchboards/{board.id}" class="h-32" />
            </a>
            <div class="mt-2 flex items-center gap-2">
              <div class="min-w-0 flex-1 break-words">
                <a
                  class="font-medium text-blue-600 hover:underline dark:text-sky-400"
                  {href}
                  dir="auto">{board.name}</a
                >
                {#if board.onShape}
                  <div class="text-sm text-gray-500 dark:text-gray-400">{$LL.workItemSketchboardOnShape()}</div>
                {/if}
              </div>
              {#if !readOnly && board.attached}
                {@const label = $LL.workItemSketchboardRemove({ name: board.name })}
                <button
                  type="button"
                  class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 dark:hover:bg-gray-700 dark:hover:text-red-300"
                  aria-label={label}
                  title={label}
                  onclick={() => change(board.id, 'DELETE')}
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
