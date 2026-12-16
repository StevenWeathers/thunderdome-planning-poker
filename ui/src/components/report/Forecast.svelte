<script lang="ts">
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { addDays } from './timesheet';
  import { downloadReport, localDay } from './reportCsv';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Release } from '../../types/release';
  import type { Forecast } from '../../types/report';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    /** the period, type and label the reports are limited to, as a query */
    filter: string;
    releases: Release[];
  }

  let { xfetch, notifications, projectPrefix, filter, releases }: Props = $props();

  // what the server takes
  const maxItems = 10000;
  const maxDays = 730;
  const minFinished = 5;
  const group = $props.id();
  const today = localDay(new Date());

  let question = $state<'when' | 'howMany'>('when');
  // the items to finish: all that are open, a number of them, or else those of the release with this ID
  let set = $state('open');
  let count = $state('10');
  let date = $state(addDays(today, 30));
  let forecast = $state<Forecast | null>(null);

  const countValid = $derived(/^\d+$/.test(count.trim()) && +count >= 1 && +count <= maxItems);
  const dateValid = $derived(/^\d{4}-\d{2}-\d{2}$/.test(date) && date > today && date <= addDays(today, maxDays));
  // what to ask, empty while what was typed can't be
  const query = $derived.by(() => {
    const params = new URLSearchParams(filter);
    if (question === 'howMany') {
      if (!dateValid) {
        return '';
      }
      params.set('date', date);
    } else if (set === 'number') {
      if (!countValid) {
        return '';
      }
      params.set('items', String(+count));
    } else if (set !== 'open') {
      params.set('releaseId', set);
    }
    // the days are the viewer's own
    params.set('offset', String(-new Date().getTimezoneOffset()));

    return params.toString();
  });

  // only the answer to the latest request is used
  let latest = 0;

  function load(asked: string) {
    const request = ++latest;
    xfetch(`${projectPrefix}/forecast?${asked}`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          forecast = result.data;
        }
      })
      .catch(() => {
        if (request === latest) {
          notifications.danger($LL.reportError());
        }
      });
  }

  // waits for typing to pause, as each forecast is worked out anew
  $effect(() => {
    const asked = query;
    // an answer to another question must not stay up, nor arrive, under this one
    latest++;
    forecast = null;
    if (!asked) {
      return;
    }
    const timer = setTimeout(() => load(asked), 250);

    return () => clearTimeout(timer);
  });

  const dayName = (day: string) =>
    day
      ? new Date(day).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric', timeZone: 'UTC' })
      : $LL.reportForecastFar();

  function exportCsv() {
    downloadReport('forecast', [
      [$LL.reportForecastPercent(), $LL.reportDate(), $LL.reportItems()],
      ...(forecast?.levels ?? []).map(level => [level.confidence, level.date, level.items]),
    ]);
  }

  const labelClass = 'mb-1 block text-sm font-semibold';
</script>

<p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.reportForecastHelp()}</p>

<fieldset class="mb-3 flex flex-wrap items-center gap-3 text-sm">
  <legend class="sr-only">{$LL.reportForecastQuestion()}</legend>
  <label class="flex items-center gap-1">
    <input type="radio" name={group} value="when" bind:group={question} />
    {$LL.reportForecastWhen()}
  </label>
  <label class="flex items-center gap-1">
    <input type="radio" name={group} value="howMany" bind:group={question} />
    {$LL.reportForecastHowMany()}
  </label>
</fieldset>

<div class="mb-4 flex flex-wrap items-start gap-3">
  {#if question === 'when'}
    <div class="min-w-48">
      <label class={labelClass} for="{group}-set">{$LL.reportForecastItems()}</label>
      <SelectInput id="{group}-set" bind:value={set}>
        <option value="open">{$LL.reportForecastAllOpen()}</option>
        {#each releases as release (release.id)}
          <option value={release.id}>{$LL.workItemRelease()}: {release.name}</option>
        {/each}
        <option value="number">{$LL.reportForecastNumber()}</option>
      </SelectInput>
    </div>
    {#if set === 'number'}
      <div class="w-40">
        <label class={labelClass} for="{group}-count">{$LL.reportForecastCount()}</label>
        <TextInput id="{group}-count" bind:value={count} inputmode="numeric" maxlength={5} aria-invalid={!countValid} />
        {#if !countValid}
          <p class="mt-1 text-sm text-red-600 dark:text-red-400" role="alert">
            {$LL.reportForecastCountInvalid({ max: maxItems })}
          </p>
        {/if}
      </div>
    {/if}
  {:else}
    <div>
      <label class={labelClass} for="{group}-date">{$LL.reportForecastDate()}</label>
      <TextInput
        id="{group}-date"
        type="date"
        bind:value={date}
        min={addDays(today, 1)}
        max={addDays(today, maxDays)}
        aria-invalid={!dateValid}
      />
      {#if !dateValid}
        <p class="mt-1 text-sm text-red-600 dark:text-red-400" role="alert">
          {$LL.reportForecastDateInvalid({ max: maxDays })}
        </p>
      {/if}
    </div>
  {/if}
</div>

<div class="min-h-28" aria-live="polite">
  {#if forecast}
    {#if question === 'when' && forecast.items === 0}
      <p class="text-gray-600 dark:text-gray-400">{$LL.reportForecastNone()}</p>
    {:else if forecast.levels.length === 0}
      <p class="text-gray-600 dark:text-gray-400">{$LL.reportForecastFew({ count: minFinished })}</p>
    {:else}
      <div class="flex flex-wrap items-start justify-between gap-3">
        {#if question === 'when'}
          <p class="mb-2 font-semibold" data-testid="forecast-items">
            {$LL.reportForecastToFinish({ count: forecast.items })}
          </p>
        {:else}
          <p class="mb-2 font-semibold">{$LL.reportForecastBy({ date: dayName(forecast.date) })}</p>
        {/if}
        <HollowButton onClick={exportCsv} testid="forecast-export">{$LL.timesheetExport()}</HollowButton>
      </div>
      <dl class="mt-2 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        {#each forecast.levels as level (level.confidence)}
          <div
            class="rounded border border-gray-300 p-3 dark:border-gray-600"
            data-testid="forecast-{level.confidence}"
          >
            <dt class="text-sm font-semibold text-gray-600 dark:text-gray-400">
              {$LL.reportForecastConfidence({ percent: level.confidence })}
            </dt>
            <dd class="font-rajdhani text-2xl font-semibold">
              {question === 'when' ? dayName(level.date) : $LL.reportForecastAtLeast({ count: level.items })}
            </dd>
            <!-- how sure it is, at a glance -->
            <div class="mt-2 h-1.5 rounded bg-gray-200 dark:bg-gray-700" aria-hidden="true">
              <div class="h-full rounded bg-indigo-600 dark:bg-indigo-400" style="width: {level.confidence}%"></div>
            </div>
          </div>
        {/each}
      </dl>
      <p class="mt-3 text-sm text-gray-600 dark:text-gray-400" data-testid="forecast-basis">
        {$LL.reportForecastBasis({ finished: forecast.finished, days: forecast.sampleDays })}
      </p>
    {/if}
  {/if}
</div>
