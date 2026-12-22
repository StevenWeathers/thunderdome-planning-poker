<script lang="ts">
  import { untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { itemPath } from '../workitem/itemModal';
  import { hillEnd, hillHeight, positionAt } from './hill';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { HillMove } from '../../types/hill';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    /** the standard items with a dot */
    items: WorkItem[];
    lookups: ItemLookups;
    projectId: string;
    projectPrefix: string;
    readOnly?: boolean;
    /** after a dot is moved */
    onChanged: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { items, lookups, projectId, projectPrefix, readOnly = false, onChanged, xfetch, notifications }: Props =
    $props();

  let selectedId = $state('');
  // where the selected dot is being moved to, until saved; null while it hasn't been
  let draft = $state<number | null>(null);
  let note = $state('');
  let moves = $state<HillMove[]>([]);
  let dragging = false;
  let chart = $state<HTMLDivElement>();

  const isDone = (item: WorkItem) =>
    lookups.statuses.find(status => status.id === item.statusId)?.category === 'done';
  const placeOf = (item: WorkItem) => (isDone(item) ? hillEnd : (item.hillPosition ?? 0));
  const selected = $derived(items.find(item => item.id === selectedId));
  const movable = (item: WorkItem) => !readOnly && !isDone(item);

  // how near two dots have to be to cover each other
  const reach = 4;

  // dots near each other are stacked, so that each can be reached
  const dots = $derived.by(() => {
    const stacks: { position: number; count: number }[] = [];

    return items.map(item => {
      const position = item.id === selectedId && movable(item) && draft !== null ? draft : placeOf(item);
      let near = stacks.find(stack => Math.abs(stack.position - position) < reach);
      if (!near) {
        near = { position, count: 0 };
        stacks.push(near);
      }

      return { item, position, stack: near.count++ };
    });
  });
  const tallest = $derived(Math.max(0, ...dots.map(dot => dot.stack)));
  // where the selected dot shows, moved or not
  const shownAt = $derived(dots.find(dot => dot.item.id === selectedId)?.position ?? 0);

  // read again when the selected dot is moved, here or by someone else
  $effect(() => {
    const id = selected?.id;
    void selected?.hillPosition;
    if (id) {
      untrack(() => loadMoves(id));
    }
  });

  const curve = Array.from({ length: hillEnd + 1 }, (_, x) => `${x},${(1 - hillHeight(x)) * 100}`).join(' ');

  let request = 0;

  function loadMoves(id: string) {
    const current = ++request;
    xfetch(`${projectPrefix}/items/${id}/hill-moves`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          moves = result.data;
        }
      })
      .catch(() => notifications.danger($LL.workItemError()));
  }

  function select(item: WorkItem) {
    if (item.id !== selectedId) {
      selectedId = item.id;
      draft = null;
      note = '';
      moves = [];
    }
  }

  function grab(event: PointerEvent, item: WorkItem) {
    select(item);
    if (movable(item)) {
      dragging = true;
      (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
    }
  }

  function drag(event: PointerEvent) {
    if (dragging && chart) {
      const box = chart.getBoundingClientRect();
      draft = positionAt(event.clientX, box.left, box.width);
    }
  }

  function nudge(event: KeyboardEvent, item: WorkItem) {
    const step = { ArrowLeft: -5, ArrowRight: 5 }[event.key];
    if (step && movable(item)) {
      event.preventDefault();
      select(item);
      draft = Math.min(Math.max(shownAt + step, 0), hillEnd);
    }
  }

  function save(event: Event) {
    event.preventDefault();
    const id = selectedId;
    xfetch(`${projectPrefix}/items/${id}/hill-position`, { method: 'PUT', body: { position: shownAt, note } })
      .then(() => {
        note = '';
        // the same place saved again changes nothing to read it again for
        loadMoves(id);
        onChanged();
      })
      .catch(() => {
        draft = null;
        notifications.danger($LL.hillSaveError());
        onChanged();
      });
  }
</script>

<section
  class="mb-6 rounded-lg bg-white p-4 text-gray-800 shadow dark:bg-gray-800 dark:text-gray-200"
  aria-label={$LL.hillChart()}
  data-testid="hill-chart"
>
  <h2 class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">{$LL.hillChart()}</h2>
  {#if !items.length}
    <p class="text-gray-600 dark:text-gray-400">{$LL.hillEmpty()}</p>
  {:else}
    <!-- the hill is climbed from left to right in every language -->
    <div dir="ltr">
      <div class="px-4 pb-2" style="padding-top: {1 + tallest * 1.75}rem">
        <div class="relative h-40" bind:this={chart}>
          <svg
            class="h-full w-full overflow-visible text-gray-300 dark:text-gray-600"
            viewBox="0 0 100 100"
            preserveAspectRatio="none"
            aria-hidden="true"
          >
            <polyline points={curve} fill="none" stroke="currentColor" stroke-width="2" vector-effect="non-scaling-stroke" />
            <line x1="50" y1="0" x2="50" y2="100" stroke="currentColor" stroke-dasharray="4" vector-effect="non-scaling-stroke" />
          </svg>
          {#each dots as { item, position, stack } (item.id)}
            <button
              type="button"
              class="absolute flex h-7 w-7 -translate-x-1/2 translate-y-1/2 touch-none items-center justify-center rounded-full border-2 text-xs font-bold text-white {item.id ===
              selectedId
                ? 'z-10 border-yellow-300 bg-indigo-700'
                : 'border-white bg-indigo-500 dark:border-gray-800'} {movable(item) ? 'cursor-grab' : 'cursor-pointer'}"
              style="left: {position}%; bottom: calc({hillHeight(position) * 100}% + {stack * 1.75}rem)"
              aria-label="{item.itemKey} {item.title}"
              aria-pressed={item.id === selectedId}
              data-testid="hill-dot"
              data-position={position}
              onpointerdown={event => grab(event, item)}
              onpointermove={drag}
              onpointerup={() => (dragging = false)}
              onpointercancel={() => (dragging = false)}
              onkeydown={event => nudge(event, item)}
              onclick={() => select(item)}
            >
              {item.itemKey.split('-').at(-1)}
            </button>
          {/each}
        </div>
      </div>
      <div class="flex justify-between text-sm text-gray-600 dark:text-gray-400">
        <span dir="auto">{$LL.hillFiguring()}</span>
        <span dir="auto">{$LL.hillDoing()}</span>
      </div>
    </div>

    <ul class="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-sm">
      {#each items as item (item.id)}
        <li>
          <button type="button" class="text-start hover:underline" onclick={() => select(item)} data-testid="hill-item">
            <span class="font-semibold">{item.itemKey}</span>
            <bdi dir="auto">{item.title}</bdi>
          </button>
        </li>
      {/each}
    </ul>

    {#if selected}
      <div class="mt-4 border-t border-gray-200 pt-3 dark:border-gray-700" data-testid="hill-selected">
        <a class="text-blue-600 hover:underline dark:text-sky-400" href={itemPath({ projectId, itemId: selected.id })}>
          <span class="font-semibold">{selected.itemKey}</span>
          <bdi dir="auto">{selected.title}</bdi>
        </a>
        {#if isDone(selected)}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.hillDoneHint()}</p>
        {:else if !readOnly}
          <form class="mt-2 flex flex-wrap items-end gap-3" onsubmit={save}>
            <label class="flex min-w-48 flex-1 flex-col text-sm">
              {$LL.hillPosition()}
              <input
                type="range"
                min="0"
                max={hillEnd}
                dir="ltr"
                value={shownAt}
                oninput={event => (draft = event.currentTarget.valueAsNumber)}
              />
            </label>
            <label class="flex min-w-48 flex-1 flex-col text-sm">
              {$LL.hillNote()}
              <TextInput bind:value={note} maxlength={500} dir="auto" />
            </label>
            <SolidButton type="submit" testid="hill-save">{$LL.hillSave()}</SolidButton>
          </form>
        {/if}
        <h3 class="mt-3 text-sm font-semibold">{$LL.hillHistory()}</h3>
        {#if !moves.length}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.hillNoMoves()}</p>
        {/if}
        <ul class="space-y-1 text-sm" data-testid="hill-moves">
          {#each moves as move (move.id)}
            <li>
              <span class="text-gray-600 dark:text-gray-400">
                {new Date(move.createdAt).toLocaleString()} · <bdi>{move.userName}</bdi> · {move.position}/{hillEnd}
              </span>
              {#if move.note}
                <bdi dir="auto" class="block">{move.note}</bdi>
              {/if}
            </li>
          {/each}
        </ul>
      </div>
    {/if}
  {/if}
</section>
