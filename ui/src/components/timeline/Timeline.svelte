<script lang="ts" module>
  import type { TimelineEntry } from './timelineLayout';

  /** what the timeline draws: a work item or a release */
  export type TimelineRow = TimelineEntry & {
    label: string;
    href: string;
    /** a tailwind background for the bar */
    color: string;
    /** read out with the bar, as its dates */
    title: string;
  };
</script>

<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { layoutTimeline, timelineZooms, type TimelineZoom } from './timelineLayout';

  interface Props {
    rows: TimelineRow[];
    zoom: TimelineZoom;
    /** YYYY-MM-DD */
    today: string;
    locale: string;
    testid?: string;
  }

  let { rows, zoom, today, locale, testid = 'timeline' }: Props = $props();

  const layout = $derived(layoutTimeline(rows, today, locale));
  const pixels = $derived(timelineZooms[zoom]);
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
      {#each layout.bars as bar (bar.entry.id)}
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
            {#if bar.entry.href}
              <a
                href={bar.entry.href}
                class="absolute top-1.5 h-5 rounded {bar.entry.color} opacity-90 hover:opacity-100"
                style="inset-inline-start: {bar.offset * pixels}px; width: {bar.length * pixels}px; min-width: 6px"
                aria-label="{bar.entry.label}, {bar.entry.title}"
                title={bar.entry.title}
                data-testid="timeline-bar"
              ></a>
            {:else}
              <span
                class="absolute top-1.5 h-5 rounded {bar.entry.color} opacity-90"
                style="inset-inline-start: {bar.offset * pixels}px; width: {bar.length * pixels}px; min-width: 6px"
                role="img"
                aria-label="{bar.entry.label}, {bar.entry.title}"
                title={bar.entry.title}
                data-testid="timeline-bar"
              ></span>
            {/if}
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
