<script lang="ts">
  import { ChevronLeft, ChevronRight } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { addMonths, calendarMonth, dayOfMonth, monthOf } from './calendarLayout';
  import LL from '../../i18n/i18n-svelte';

  import type { TimelineRow } from './Timeline.svelte';

  interface Props {
    rows: TimelineRow[];
    /** YYYY-MM-DD */
    today: string;
    locale: string;
    testid?: string;
  }

  let { rows, today, locale, testid = 'calendar' }: Props = $props();

  // the most rows of bars shown in a week, the rest are counted
  const maxLanes = 4;

  // it opens on the month of today, and is moved from there
  // svelte-ignore state_referenced_locally
  let month = $state(monthOf(today));

  // 1 Monday to 7 Sunday, as the locale has it
  const firstDay = $derived.by(() => {
    try {
      return (new Intl.Locale(locale) as any).getWeekInfo?.().firstDay ?? 1;
    } catch {
      return 1;
    }
  });
  const weeks = $derived(calendarMonth(rows, month, firstDay));
  const title = $derived(
    new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(
      new Date(`${month}-01T00:00:00Z`),
    ),
  );
  const weekdays = $derived(
    (weeks[0]?.days ?? []).map(day =>
      new Intl.DateTimeFormat(locale, { weekday: 'short', timeZone: 'UTC' }).format(new Date(`${day.date}T00:00:00Z`)),
    ),
  );
  const undated = $derived(rows.filter(row => !row.start && !row.end));
</script>

<div class="rounded-lg bg-white shadow dark:bg-gray-800" data-testid={testid}>
  <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 p-3 dark:border-gray-700">
    <h2 class="text-lg font-semibold text-gray-800 dark:text-gray-200" data-testid="calendar-month">{title}</h2>
    <div class="flex items-center gap-2">
      <HollowButton onClick={() => (month = addMonths(month, -1))} testid="calendar-previous">
        <ChevronLeft class="h-4 w-4 rtl:rotate-180" aria-label={$LL.calendarPrevious()} />
      </HollowButton>
      <HollowButton onClick={() => (month = monthOf(today))} testid="calendar-today">{$LL.today()}</HollowButton>
      <HollowButton onClick={() => (month = addMonths(month, 1))} testid="calendar-next">
        <ChevronRight class="h-4 w-4 rtl:rotate-180" aria-label={$LL.calendarNext()} />
      </HollowButton>
    </div>
  </div>

  <div class="grid grid-cols-7 border-b border-gray-200 text-center text-xs font-semibold text-gray-600 dark:border-gray-700 dark:text-gray-400">
    {#each weekdays as weekday (weekday)}
      <div class="py-1">{weekday}</div>
    {/each}
  </div>

  {#each weeks as week (week.days[0].date)}
    {@const shown = Math.min(week.lanes, maxLanes)}
    {@const hidden = week.bars.filter(bar => bar.lane >= maxLanes).length}
    <div
      class="grid grid-cols-7 gap-y-0.5"
      style="grid-template-rows: 1.75rem repeat({shown}, 1.5rem) minmax(0.5rem, auto)"
      data-testid="calendar-week"
    >
      {#each week.days as day, index (day.date)}
        <div
          class="border-b border-s border-gray-100 px-1 pt-0.5 text-xs dark:border-gray-700/50 {day.inMonth
            ? 'text-gray-700 dark:text-gray-300'
            : 'bg-gray-50 text-gray-400 dark:bg-gray-900/40 dark:text-gray-600'} {day.date === today
            ? 'bg-indigo-50 font-bold dark:bg-indigo-950'
            : ''}"
          style="grid-column: {index + 1}; grid-row: 1 / span {shown + 2}"
          data-testid={day.date === today ? 'calendar-today-cell' : undefined}
        >
          {dayOfMonth(day.date)}
        </div>
      {/each}
      {#each week.bars.filter(bar => bar.lane < maxLanes) as bar (bar.entry.id)}
        <svelte:element
          this={bar.entry.href ? 'a' : 'span'}
          href={bar.entry.href || undefined}
          role={bar.entry.href ? undefined : 'img'}
          class="z-10 mx-0.5 truncate px-1 text-xs leading-6 text-white {bar.entry.color} {bar.starts
            ? 'rounded-s'
            : ''} {bar.ends ? 'rounded-e' : ''}"
          style="grid-column: {bar.column + 1} / span {bar.length}; grid-row: {bar.lane + 2}"
          aria-label="{bar.entry.label}, {bar.entry.title}"
          title="{bar.entry.label}, {bar.entry.title}"
          data-testid="calendar-bar"
        >
          {bar.starts || bar.column === 0 ? bar.entry.label : ''}
        </svelte:element>
      {/each}
      {#if hidden > 0}
        <p
          class="z-10 px-1 text-end text-xs text-gray-600 dark:text-gray-400"
          style="grid-column: 1 / span 7; grid-row: {shown + 2}"
          data-testid="calendar-more"
        >
          {$LL.calendarMore({ count: hidden })}
        </p>
      {/if}
    </div>
  {/each}
</div>

{#if undated.length}
  <div class="mt-3 text-sm text-gray-600 dark:text-gray-400" data-testid="{testid}-undated">
    <h3 class="font-semibold">{$LL.timelineUndated()}</h3>
    <ul class="mt-1 flex flex-wrap gap-x-4 gap-y-1">
      {#each undated as entry (entry.id)}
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
