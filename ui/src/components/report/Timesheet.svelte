<script lang="ts">
  import { itemPath } from '../workitem/itemModal';
  import { formatDuration } from '../workitem/worklogTime';
  import { labelColorClasses } from '../workitem/labelColors';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import type { TimesheetSection } from './timesheet';

  interface Props {
    /** one for each member, with what they worked on */
    sections: TimesheetSection[];
    /** the days that are the columns */
    days: string[];
    projectId: string;
  }

  let { sections, days, projectId }: Props = $props();

  // days are dates, so they read the same in every time zone
  const dayLabel = (day: string) =>
    new Date(`${day}T00:00:00Z`).toLocaleDateString($locale, {
      weekday: 'short',
      month: 'short',
      day: 'numeric',
      timeZone: 'UTC',
    });
  // no time is nothing to read, rather than "0m"
  const time = (minutes: number | undefined) => (minutes ? formatDuration(minutes) : '');

  const cellClass = 'px-3 py-2 text-end whitespace-nowrap tabular-nums';
  const headClass = 'px-3 py-2 text-end font-semibold whitespace-nowrap';
</script>

{#each sections as section (section.memberId)}
  {@const name = section.name || $LL.commentDeletedUser()}
  <section class="mb-6 rounded-lg bg-white shadow dark:bg-gray-800" data-testid="timesheet-member">
    <div class="flex flex-wrap items-baseline justify-between gap-2 px-4 pt-4">
      <h3 class="text-xl font-semibold font-rajdhani dark:text-white" data-testid="timesheet-member-name">{name}</h3>
      <p class="font-semibold dark:text-white" data-testid="timesheet-member-total">
        {$LL.timesheetTotal()}: {formatDuration(section.total)}
      </p>
    </div>
    <div class="overflow-x-auto p-2">
      <table class="min-w-full text-sm text-gray-800 dark:text-gray-200">
        <caption class="sr-only">{$LL.timesheetCaption({ name })}</caption>
        <thead>
          <tr class="border-b border-gray-200 dark:border-gray-700">
            <th scope="col" class="px-3 py-2 text-start font-semibold">{$LL.timesheetTicket()}</th>
            {#each days as day (day)}
              <th scope="col" class={headClass}><time datetime={day}>{dayLabel(day)}</time></th>
            {/each}
            <th scope="col" class={headClass}>{$LL.timesheetTotal()}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100 dark:divide-gray-700">
          {#each section.tickets as ticket (ticket.itemId)}
            <tr data-testid="timesheet-ticket">
              <th scope="row" class="max-w-xs px-3 py-2 text-start font-normal">
                <a
                  class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href={itemPath({ projectId, itemId: ticket.itemId })}
                >
                  <span class="font-mono" dir="ltr">{ticket.itemKey}</span>
                  <span dir="auto">{ticket.itemTitle}</span>
                </a>
              </th>
              {#each days as day (day)}
                <td class={cellClass} data-day={day}>{time(ticket.minutes[day])}</td>
              {/each}
              <td class="{cellClass} font-semibold" data-testid="timesheet-ticket-total">{formatDuration(ticket.total)}</td>
            </tr>
          {/each}
          {#if section.entries.length}
            <tr class="bg-gray-50 dark:bg-gray-900/40">
              <th scope="colgroup" colspan={days.length + 2} class="px-3 py-2 text-start font-semibold">
                {$LL.timesheetNonItem()}
              </th>
            </tr>
            {#each section.entries as entry (entry.entryId)}
              <tr data-testid="timesheet-category">
                <th scope="row" class="max-w-xs px-3 py-2 text-start font-normal break-words">
                  <span
                    class="rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[entry.color] ??
                      labelColorClasses.gray}"
                    dir="auto">{entry.name}</span
                  >
                  {#if entry.description}
                    - <span dir="auto">{entry.description}</span>
                  {/if}
                </th>
                {#each days as day (day)}
                  <td class={cellClass} data-day={day}>{time(day === entry.date ? entry.minutes : 0)}</td>
                {/each}
                <td class="{cellClass} font-semibold" data-testid="timesheet-category-total">
                  {formatDuration(entry.minutes)}
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
        <tfoot>
          <tr class="border-t-2 border-gray-300 font-semibold dark:border-gray-600">
            <th scope="row" class="px-3 py-2 text-start">{$LL.timesheetTotal()}</th>
            {#each days as day (day)}
              <td class={cellClass} data-testid="timesheet-day-total">{time(section.dayTotals[day])}</td>
            {/each}
            <td class={cellClass}>{formatDuration(section.total)}</td>
          </tr>
        </tfoot>
      </table>
    </div>
  </section>
{/each}
