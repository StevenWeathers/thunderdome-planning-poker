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
    /** the share of the work done under it, 0 to 1, drawn in the bar */
    progress?: number;
    /** IDs of the rows whose work blocks this one, drawn as arrows */
    blockedBy?: string[];
    /** its work is done, so it is no problem for the rows it blocks when it ends late */
    done?: boolean;
  };
</script>

<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { dragBar, dragDates, layoutTimeline, timelineZooms, type DragMode, type TimelineZoom } from './timelineLayout';

  interface Props {
    rows: TimelineRow[];
    /** fit makes the whole timeline as wide as the space it has */
    zoom: TimelineZoom | 'fit';
    /** YYYY-MM-DD */
    today: string;
    locale: string;
    testid?: string;
    /** told the new dates of a row that was changed, either may be empty */
    onChange?: (id: string, start: string, end: string) => void;
  }

  let { rows, zoom, today, locale, testid = 'timeline', onChange }: Props = $props();

  const layout = $derived(layoutTimeline(rows, today, locale));
  // the width taken by the row names, in pixels
  const nameWidth = 224;
  let width = $state(0);
  const pixels = $derived(
    zoom === 'fit' && width > 0 && layout.days > 0
      ? Math.max(0.001, (width - nameWidth) / layout.days)
      : timelineZooms[zoom === 'fit' ? 'months' : zoom],
  );

  // the bar being dragged, by whole days from where the pointer went down
  let drag = $state<{ id: string; mode: DragMode; delta: number; from: number; sign: number } | null>(null);
  // a drag ends with a click on the bar, which isn't meant to open it
  let dragged = false;

  // heights in pixels of the month heading, of a row and of a group heading, to place the dependency arrows
  const headHeight = 28;
  const rowHeight = 36;
  const groupHeight = 28;

  // an arrow runs from the end of the work that blocks to the start of the work it blocks, in red when the one ends
  // after the other starts
  const arrows = $derived.by(() => {
    const places = new Map<string, { bar: (typeof layout.bars)[number]; y: number }>();
    let y = headHeight;
    layout.bars.forEach((bar, index) => {
      if (bar.entry.group !== undefined && bar.entry.group !== layout.bars[index - 1]?.entry.group) {
        y += groupHeight;
      }
      places.set(bar.entry.id, { bar, y: y + rowHeight / 2 });
      y += rowHeight;
    });

    const list: { id: string; x1: number; y1: number; x2: number; y2: number; late: boolean }[] = [];
    for (const [id, to] of places) {
      for (const fromId of to.bar.entry.blockedBy ?? []) {
        const from = places.get(fromId);
        if (from) {
          list.push({
            id: `${fromId}-${id}`,
            x1: (from.bar.offset + from.bar.length) * pixels,
            y1: from.y,
            x2: to.bar.offset * pixels,
            y2: to.y,
            late: !from.bar.entry.done && from.bar.offset + from.bar.length - 1 > to.bar.offset,
          });
        }
      }
    }

    return { list, height: y };
  });

  // dates typed for a row that has none, set once there are both and the end isn't before the start
  let chosen = $state<Record<string, { start: string; end: string }>>({});

  function choose(row: TimelineRow, part: 'start' | 'end', value: string) {
    const next = { start: '', end: '', ...chosen[row.id], [part]: value };
    chosen[row.id] = next;
    if (next.start && next.end && next.end >= next.start) {
      onChange?.(row.id, next.start, next.end);
    }
  }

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
  <div
    class="overflow-x-auto rounded-lg bg-white shadow print:overflow-visible print:shadow-none dark:bg-gray-800"
    data-testid={testid}
    bind:clientWidth={width}
  >
    <div class="relative" style="width: calc(14rem + {layout.days * pixels}px)">
      <div class="flex h-7 border-b border-gray-200 dark:border-gray-700">
        <div class="sticky start-0 z-20 w-56 shrink-0 bg-white dark:bg-gray-800"></div>
        {#each layout.months as month (month.offset)}
          <!-- a month too narrow for its name has no padding or edge either, which would make it wider than it is -->
          {@const narrow = month.length * pixels < 24}
          <div
            class="shrink-0 overflow-hidden whitespace-nowrap py-1 text-xs text-gray-600 dark:text-gray-400 {narrow
              ? ''
              : 'border-s border-gray-200 px-1 dark:border-gray-700'}"
            style="width: {month.length * pixels}px"
          >
            {narrow ? '' : month.label}
          </div>
        {/each}
      </div>
      {#each layout.bars as bar, index (bar.entry.id)}
        {#if bar.entry.group !== undefined && bar.entry.group !== layout.bars[index - 1]?.entry.group}
          <div
            class="flex h-7 border-b border-gray-100 bg-gray-50 dark:border-gray-700/50 dark:bg-gray-900/40"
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
        <div class="flex h-9 items-center border-b border-gray-100 dark:border-gray-700/50" data-testid="timeline-row">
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
          <div class="relative h-8 {zoom === 'fit' ? 'overflow-x-clip' : ''}" style="width: {layout.days * pixels}px">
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
              data-row-id={bar.entry.id}
              data-testid="timeline-bar"
              onpointerdown={(event: PointerEvent) => pointerDown(event, bar.entry)}
              onpointermove={pointerMove}
              onpointerup={() => pointerUp(bar.entry)}
              onpointercancel={() => (drag = null)}
              onkeydown={(event: KeyboardEvent) => keyDown(event, bar.entry)}
              onclick={(event: MouseEvent) => dragged && event.preventDefault()}
              ondragstart={(event: DragEvent) => event.preventDefault()}
            >
              {#if bar.entry.progress !== undefined}
                <span
                  class="pointer-events-none absolute inset-y-0 start-0 rounded bg-black/30"
                  style="width: {bar.entry.progress * 100}%"
                  data-testid="timeline-progress"
                ></span>
              {/if}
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
      {#if arrows.list.length}
        <svg
          class="pointer-events-none absolute top-0 z-10 rtl:-scale-x-100"
          style="inset-inline-start: 14rem"
          width={layout.days * pixels}
          height={arrows.height}
          aria-hidden="true"
          data-testid="timeline-arrows"
        >
          <defs>
            <marker id="{testid}-head" markerWidth="6" markerHeight="6" refX="5" refY="3" orient="auto">
              <path d="M0 0 L6 3 L0 6 z" fill="#6b7280" />
            </marker>
            <marker id="{testid}-head-late" markerWidth="6" markerHeight="6" refX="5" refY="3" orient="auto">
              <path d="M0 0 L6 3 L0 6 z" fill="#dc2626" />
            </marker>
          </defs>
          {#each arrows.list as arrow (arrow.id)}
            <path
              d="M {arrow.x1} {arrow.y1} C {arrow.x1 + 24} {arrow.y1} {arrow.x2 - 24} {arrow.y2} {arrow.x2} {arrow.y2}"
              fill="none"
              stroke={arrow.late ? '#dc2626' : '#6b7280'}
              stroke-width="1.5"
              marker-end="url(#{testid}-{arrow.late ? 'head-late' : 'head'})"
              data-testid={arrow.late ? 'timeline-arrow-late' : 'timeline-arrow'}
            />
          {/each}
        </svg>
      {/if}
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
        <li class="flex flex-wrap items-center gap-2">
          {#if entry.href}
            <a href={entry.href} class="text-blue-600 hover:underline dark:text-sky-400">{entry.label}</a>
          {:else}
            <span>{entry.label}</span>
          {/if}
          {#if entry.editable && onChange}
            {@const inputClass =
              'rounded border border-gray-300 bg-white px-1 py-0.5 text-sm dark:border-gray-600 dark:bg-gray-700 dark:text-gray-200'}
            <input
              type="date"
              class={inputClass}
              value={chosen[entry.id]?.start ?? ''}
              aria-label="{$LL.workItemStartDate()}: {entry.label}"
              onchange={(event: Event) => choose(entry, 'start', (event.currentTarget as HTMLInputElement).value)}
              data-row-id={entry.id}
              data-testid="timeline-undated-start"
            />
            <input
              type="date"
              class={inputClass}
              value={chosen[entry.id]?.end ?? ''}
              min={chosen[entry.id]?.start || undefined}
              aria-label="{$LL.workItemEndDate()}: {entry.label}"
              onchange={(event: Event) => choose(entry, 'end', (event.currentTarget as HTMLInputElement).value)}
              data-row-id={entry.id}
              data-testid="timeline-undated-end"
            />
          {/if}
        </li>
      {/each}
    </ul>
  </div>
{/if}
