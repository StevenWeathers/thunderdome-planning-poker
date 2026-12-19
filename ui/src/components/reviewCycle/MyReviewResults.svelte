<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { downloadText } from '../poker/gameExport';
  import { localDay, reportCsv } from '../report/reportCsv';
  import { reviewExportRows } from './reviewExport';
  import RatingSpread from './RatingSpread.svelte';
  import { formatDay } from './reviewCycles';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewResultCycle, ReviewResultRow } from '../../types/reviewCycle';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let cycles = $state.raw<ReviewResultCycle[]>([]);
  /** whose history is shown, everyone's when empty */
  let personId = $state('');
  let exporting = $state(false);
  /** the cycle whose rating spread is open */
  let reportId = $state('');

  const people = $derived(
    [...new Map(cycles.flatMap(c => c.people).map(p => [p.id, p])).values()].sort(
      (a, b) => Number(b.own) - Number(a.own) || a.name.localeCompare(b.name),
    ),
  );
  // a history reads by the time covered, newest first
  const shown = $derived(
    cycles
      .map(c => (personId ? { ...c, people: c.people.filter(p => p.id === personId) } : c))
      .filter(c => c.people.length)
      .sort((a, b) => b.periodEnd.localeCompare(a.periodEnd)),
  );
  const canExport = $derived(cycles.some(c => c.people.some(p => p.own && p.shared)));

  function exportMine() {
    exporting = true;
    xfetch('/api/my-review-results/export')
      .then(res => res.json())
      .then(result => {
        const text = reportCsv(reviewExportRows($LL, result.data));
        downloadText(`my-reviews-${localDay(new Date())}.csv`, text, 'text/csv');
      })
      .catch(() => notifications.danger($LL.reviewExportError()))
      .finally(() => (exporting = false));
  }

  const standing = (row: ReviewResultRow) => {
    if (row.canShare) return $LL.reviewResultsToShare();
    if (row.acknowledged) return $LL.reviewResultsAcknowledged();

    return row.shared ? $LL.reviewResultsShared() : $LL.reviewResultsNotShared();
  };

  onMount(() => {
    xfetch('/api/my-review-results')
      .then(res => res.json())
      .then(result => {
        cycles = result.data;
      })
      .catch(() => {
        notifications.danger($LL.reviewResultsLoadError());
      });
  });
</script>

{#if cycles.length}
  <section class="mb-6" aria-labelledby="my-review-results">
    <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
      <h2 id="my-review-results" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.reviewResultsTitle()}
      </h2>
      {#if canExport}
        <HollowButton onClick={exportMine} disabled={exporting} testid="review-export">
          {$LL.reviewExport()}
        </HollowButton>
      {/if}
    </div>
    {#if people.length > 1}
      <div class="mb-3 max-w-sm">
        <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400" for="reviewHistoryPerson">
          {$LL.reviewHistoryPerson()}
        </label>
        <SelectInput bind:value={personId} id="reviewHistoryPerson">
          <option value="">{$LL.reviewHistoryEveryone()}</option>
          {#each people as person (person.id)}
            <option value={person.id}>{person.own ? $LL.reviewResultsOwn() : person.name}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
    <ul class="space-y-3">
      {#each shown as cycle (cycle.id)}
        <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="review-result-cycle">
          <p class="mb-2 font-semibold break-words text-gray-900 dark:text-white">
            {cycle.name}
            <span class="text-sm font-normal">
              · {cycle.organizationName} · {formatDay($locale, cycle.periodStart)} – {formatDay($locale, cycle.periodEnd)}
            </span>
          </p>
          <ul class="space-y-1">
            {#each cycle.people as person (person.id)}
              <li class="flex flex-wrap items-center justify-between gap-2" data-testid="review-result-person">
                <a
                  class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
                  href="{appRoutes.reviewResults}/{cycle.id}/{person.id}"
                >
                  {person.own ? $LL.reviewResultsOwn() : person.name}
                </a>
                <span class="text-sm text-gray-600 dark:text-gray-400">{standing(person)}</span>
              </li>
            {/each}
          </ul>
          {#if cycle.canReport}
            <div class="mt-2">
              <HollowButton
                size="small"
                onClick={() => (reportId = reportId === cycle.id ? '' : cycle.id)}
                options={{ 'aria-expanded': reportId === cycle.id }}
                testid="review-ratings"
              >
                {$LL.reviewRatings()}
              </HollowButton>
            </div>
            {#if reportId === cycle.id}
              <RatingSpread {xfetch} {notifications} cycleId={cycle.id} />
            {/if}
          {/if}
        </li>
      {/each}
    </ul>
  </section>
{/if}
