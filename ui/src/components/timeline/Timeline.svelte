<script lang="ts" module>
  import type { TimelineEntry } from './timelineLayout';

  /** what the timeline draws: a work item or a release */
  export type TimelineRow = TimelineEntry & {
    label: string;
    /** where the bar goes to, empty when it isn't a link */
    href: string;
    /** a tailwind background for the bar */
    color: string;
    /** read out with the bar, as its dates */
    title: string;
    /** the dates can be changed by dragging the bar, or its ends, or with the arrow keys */
    editable?: boolean;
    /** rows with the same group in a run are listed under its heading */
    group?: string;
  };
</script>

<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { dragBar, dragDates, layoutTimeline, timelineZooms, type DragMode, type TimelineZoom } from './timelineLayout';

  interface Props {
    rows: TimelineRow[];
    zoom: TimelineZoom;
    /** YYYY-MM-DD */
    today: string;
    locale: string;
    testid?: string;
    /** told the new dates of a row that was changed, either may be empty */
    onChange?: (id: string, start: string, end: string) => void;
  }

  let { rows, zoom, today, locale, testid = 'timeline', onChange }: Props = $props();

  const layout = $derived(layoutTimeline(rows, today, locale));
  const pixels = $derived(timelineZooms[zoom]);

  // the bar being dragged, by whole days from where the pointer went down
  let drag = $state<{ id: string; mode: DragMode; delta: number; from: number; sign: number } | null>(null);
  // a drag ends with a click on the bar, which isn't meant to open it
  let dragged = false;

  const place = (bar: { entry: TimelineRow; offset: number; length: number }) =>
    drag && drag.id === bar.entry.id ? dragBar(bar.offset, bar.length, drag.mode, drag.delta) : bar;

  function change(row: TimelineRow, mode: DragMode, delta: number) {
    const dates = dragDates(row, mode, delta);
    if (dates && (dates.start !== row.start || dates.end !== row.end)) {
      onChange?.(row.id, dates.start, dates.end);
    }
  }

  function pointerDown(event: PointerEvent, row: TimelineRow) {
    if (!row.editable || event.button !== 0) {
      return;
    }
    const handle = (event.target as HTMLElement).dataset.handle as 'start' | 'end' | undefined;
    // a bar starts at the right in right to left text
    const sign = getComputedStyle(event.currentTarget as HTMLElement).direction === 'rtl' ? -1 : 1;
    drag = { id: row.id, mode: handle ?? 'move', delta: 0, from: event.clientX, sign };
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
  }

  function pointerMove(event: PointerEvent) {
    if (drag) {
      drag.delta = Math.round(((event.clientX - drag.from) / pixels) * drag.sign);
    }
  }

  function pointerUp(row: TimelineRow) {
    if (!drag) {
      return;
    }
    const { mode, delta } = drag;
    drag = null;
    if (delta !== 0) {
      dragged = true;
      setTimeout(() => (dragged = false), 0);
      change(row, mode, delta);
    }
  }

  function keyDown(event: KeyboardEvent, row: TimelineRow) {
    if (!row.editable || (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight')) {
      return;
    }
    event.preventDefault();
    const sign = getComputedStyle(event.currentTarget as HTMLElement).direction === 'rtl' ? -1 : 1;
    const step = (event.key === 'ArrowRight' ? 1 : -1) * sign;
    change(row, event.shiftKey ? 'end' : 'move', step);
  }
</script>

{#if layout.bars.length}
  <div class="overflow-x-auto rounded-lg bg-white shadow dark:bg-gray-800" data-testid={testid}>
    <div class="relative" style="width: calc(14rem + {layout.days * pixels}px)">
      <div class="flex border-b border-gray-200 dark:border-gray-700">
        <div class="sticky start-0 z-20 w-56 shrink-0 bg-white dark:bg-gray-800"></div>
        {#each layout.months as month (month.offset)}
          <div
            class="shrink-0 overflow-hidden whitespace-nowrap border-s border-gray-200 px-1 py-1 text-xs text-gray-600 dark:border-gray-700 dark:text-gray-400"
            style="width: {month.length * pixels}px"
          >
            {month.label}
          </div>
        {/each}
      </div>
      {#each layout.bars as bar, index (bar.entry.id)}
        {#if bar.entry.group !== undefined && bar.entry.group !== layout.bars[index - 1]?.entry.group}
          <div
            class="flex border-b border-gray-100 bg-gray-50 dark:border-gray-700/50 dark:bg-gray-900/40"
            data-testid="timeline-group"
          >
            <h3
              class="sticky start-0 z-20 w-56 shrink-0 truncate bg-gray-50 px-3 py-1 text-xs font-semibold uppercase text-gray-600 dark:bg-gray-900 dark:text-gray-400"
              title={bar.entry.group}
            >
              {bar.entry.group}
            </h3>
          </div>
        {/if}
        {@const shown = place(bar)}
        <div class="flex items-center border-b border-gray-100 dark:border-gray-700/50" data-testid="timeline-row">
          {#if bar.entry.href}
            <a
              href={bar.entry.href}
              class="sticky start-0 z-20 w-56 shrink-0 truncate bg-white px-3 py-2 text-sm text-blue-600 hover:underline dark:bg-gray-800 dark:text-sky-400"
              title={bar.entry.label}
            >
              {bar.entry.label}
            </a>
          {:else}
            <span
              class="sticky start-0 z-20 w-56 shrink-0 truncate bg-white px-3 py-2 text-sm text-gray-700 dark:bg-gray-800 dark:text-gray-300"
              title={bar.entry.label}
            >
              {bar.entry.label}
            </span>
          {/if}
          <div class="relative h-8" style="width: {layout.days * pixels}px">
            <svelte:element
              this={bar.entry.href ? 'a' : 'span'}
              href={bar.entry.href || undefined}
              role={bar.entry.href ? undefined : 'img'}
              tabindex={!bar.entry.href && bar.entry.editable ? 0 : undefined}
              class="absolute top-1.5 h-5 touch-none rounded {bar.entry.color} opacity-90 hover:opacity-100 {bar.entry
                .editable
                ? 'cursor-grab'
                : ''} {drag?.id === bar.entry.id ? 'cursor-grabbing ring-2 ring-indigo-500' : ''}"
              style="inset-inline-start: {shown.offset * pixels}px; width: {shown.length * pixels}px; min-width: 6px"
              aria-label="{bar.entry.label}, {bar.entry.title}"
              title={bar.entry.title}
              data-testid="timeline-bar"
              onpointerdown={(event: PointerEvent) => pointerDown(event, bar.entry)}
              onpointermove={pointerMove}
              onpointerup={() => pointerUp(bar.entry)}
              onpointercancel={() => (drag = null)}
              onkeydown={(event: KeyboardEvent) => keyDown(event, bar.entry)}
              onclick={(event: MouseEvent) => dragged && event.preventDefault()}
              ondragstart={(event: DragEvent) => event.preventDefault()}
            >
              {#if bar.entry.editable}
                <span
                  class="absolute inset-y-0 start-0 w-1.5 cursor-ew-resize"
                  data-handle="start"
                  data-testid="timeline-handle-start"
                ></span>
                <span
                  class="absolute inset-y-0 end-0 w-1.5 cursor-ew-resize"
                  data-handle="end"
                  data-testid="timeline-handle-end"
                ></span>
              {/if}
            </svelte:element>
          </div>
        </div>
      {/each}
      {#if layout.today !== null}
        <div
          class="pointer-events-none absolute top-0 bottom-0 z-10 w-px bg-red-500"
          style="inset-inline-start: calc(14rem + {layout.today * pixels}px)"
          title={$LL.today()}
          data-testid="timeline-today"
        ></div>
      {/if}
    </div>
  </div>
{/if}

{#if layout.undated.length}
  <div class="mt-3 text-sm text-gray-600 dark:text-gray-400" data-testid="{testid}-undated">
    <h3 class="font-semibold">{$LL.timelineUndated()}</h3>
    <ul class="mt-1 flex flex-wrap gap-x-4 gap-y-1">
      {#each layout.undated as entry (entry.id)}
        <li>
          {#if entry.href}
            <a href={entry.href} class="text-blue-600 hover:underline dark:text-sky-400">{entry.label}</a>
          {:else}
            <span>{entry.label}</span>
          {/if}
        </li>
      {/each}
    </ul>
  </div>
{/if}
