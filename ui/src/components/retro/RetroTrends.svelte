<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import LL from '../../i18n/i18n-svelte';
  import { round, shortDate } from '../report/figures';
  import type { RetroTrends } from '../../types/retro';

  interface Props {
    trends: RetroTrends;
  }

  let { trends }: Props = $props();

  const width = 480;
  const height = 200;
  const margin = { top: 10, right: 12, bottom: 26, left: 34 };
  const palette = ['#4f46e5', '#d97706', '#059669', '#db2777', '#0891b2', '#7c3aed', '#65a30d', '#dc2626'];

  const retros = $derived(trends.retros);
  const columns = $derived([...new Set(retros.flatMap(r => Object.keys(r.itemsByColumn)))].sort());
  const completion = $derived(retros.map(r => (r.actionsTotal ? (r.actionsDone / r.actionsTotal) * 100 : null)));
  const participation = $derived(retros.map(r => r.participants));
  // a retro nobody scored has no ROTI, which is a gap and not a zero
  const roti = $derived(retros.map(r => (r.rotiCount ? r.rotiAverage : null)));
  const stackTop = $derived(Math.max(1, ...retros.map(r => Object.values(r.itemsByColumn).reduce((a, b) => a + b, 0))));

  const x = $derived(
    scaleLinear()
      .domain([0, Math.max(1, retros.length - 1)])
      .range([margin.left + 10, width - margin.right - 10]),
  );
  const barWidth = $derived(Math.min(32, (width - margin.left - margin.right) / Math.max(1, retros.length) - 6));
  const yFor = (top: number) =>
    scaleLinear()
      .domain([0, top])
      .nice()
      .range([height - margin.bottom, margin.top]);

  const y = $derived(yFor(stackTop));

  // consecutive points only: a null splits the line
  function segments(values: (number | null)[], y: (v: number) => number): string[] {
    const out: string[] = [];
    let current: string[] = [];
    values.forEach((v, i) => {
      if (v === null) {
        if (current.length) out.push(current.join(' '));
        current = [];
      } else {
        current.push(`${x(i)},${y(v)}`);
      }
    });
    if (current.length) out.push(current.join(' '));
    return out;
  }
</script>

{#snippet lineChart(title: string, label: string, values: (number | null)[], top: number, testid: string)}
  {@const y = yFor(top)}
  <figure class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4" data-testid={testid}>
    <figcaption class="font-semibold mb-2 dark:text-white">{title}</figcaption>
    <!-- time runs left to right in either reading direction -->
    <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={label} dir="ltr">
      {#each y.ticks(4) as tick (tick)}
        <line
          x1={margin.left}
          x2={width - margin.right}
          y1={y(tick)}
          y2={y(tick)}
          class="stroke-gray-200 dark:stroke-gray-700"
        />
        <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
          {tick}
        </text>
      {/each}
      {#each retros as retro, i (retro.retroId)}
        {#if retros.length <= 6 || i % 2 === retros.length % 2}
          <text x={x(i)} y={height - 8} text-anchor="middle" class="fill-gray-500 text-xs dark:fill-gray-400">
            {shortDate(retro.date)}
          </text>
        {/if}
      {/each}
      {#each segments(values, y) as points (points)}
        <polyline {points} fill="none" stroke-width="3" class="stroke-indigo-600 dark:stroke-indigo-400" />
      {/each}
      {#each values as value, i (retros[i].retroId)}
        {#if value !== null}
          <circle cx={x(i)} cy={y(value)} r="4" class="fill-indigo-600 dark:fill-indigo-400">
            <title>{retros[i].name} · {shortDate(retros[i].date)}: {round(value)}</title>
          </circle>
        {/if}
      {/each}
    </svg>
  </figure>
{/snippet}

<div class="w-full" data-testid="retro-trends">
  {#if retros.length === 0}
    <p class="text-gray-600 dark:text-gray-400">{$LL.retroTrendsEmpty()}</p>
  {:else}
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      {@render lineChart(
        $LL.retroTrendsParticipation(),
        $LL.retroTrendsParticipationLabel(),
        participation,
        Math.max(1, trends.teamMembers, ...participation),
        'trend-participation',
      )}
      {@render lineChart(
        $LL.retroTrendsActionCompletion(),
        $LL.retroTrendsActionCompletionLabel(),
        completion,
        100,
        'trend-completion',
      )}
      {@render lineChart($LL.retroTrendsRoti(), $LL.retroTrendsRotiLabel(), roti, 5, 'trend-roti')}

      <figure class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4" data-testid="trend-columns">
        <figcaption class="font-semibold mb-2 dark:text-white">{$LL.retroTrendsItemsPerColumn()}</figcaption>
        <svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.retroTrendsItemsPerColumnLabel()} dir="ltr">
          {#each y.ticks(4) as tick (tick)}
            <line
              x1={margin.left}
              x2={width - margin.right}
              y1={y(tick)}
              y2={y(tick)}
              class="stroke-gray-200 dark:stroke-gray-700"
            />
            <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
              {tick}
            </text>
          {/each}
          {#each retros as retro, i (retro.retroId)}
            {@const stacked = columns.reduce(
              (acc, column) => {
                const count = retro.itemsByColumn[column] ?? 0;
                acc.parts.push({ column, count, from: acc.total });
                acc.total += count;
                return acc;
              },
              { total: 0, parts: [] as { column: string; count: number; from: number }[] },
            )}
            {#each stacked.parts as part, c (part.column)}
              {#if part.count}
                <rect
                  x={x(i) - barWidth / 2}
                  y={y(part.from + part.count)}
                  width={barWidth}
                  height={y(part.from) - y(part.from + part.count)}
                  fill={palette[c % palette.length]}
                >
                  <title>{retro.name} · {part.column}: {part.count}</title>
                </rect>
              {/if}
            {/each}
            {#if retros.length <= 6 || i % 2 === retros.length % 2}
              <text x={x(i)} y={height - 8} text-anchor="middle" class="fill-gray-500 text-xs dark:fill-gray-400">
                {shortDate(retro.date)}
              </text>
            {/if}
          {/each}
        </svg>
        <ul class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
          {#each columns as column, c (column)}
            <li class="flex items-center gap-2">
              <span class="inline-block h-3 w-3 rounded-sm" style="background-color: {palette[c % palette.length]}" aria-hidden="true"></span>{column}
            </li>
          {/each}
        </ul>
      </figure>
    </div>

    <div class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4 mt-4" data-testid="trend-tags">
      <h3 class="font-semibold mb-2 dark:text-white">{$LL.retroTrendsRecurringTags()}</h3>
      {#if trends.tags.length === 0}
        <p class="text-gray-600 dark:text-gray-400">{$LL.retroTrendsNoTags()}</p>
      {:else}
        <ul class="space-y-1">
          {#each trends.tags as tag (tag.tag)}
            <li class="flex items-center gap-3 dark:text-gray-200">
              <span class="w-40 truncate">{tag.tag}</span>
              <span
                class="h-3 rounded bg-indigo-600 dark:bg-indigo-400"
                style="width: {(tag.retros / retros.length) * 100}%; min-width: 0.75rem; max-width: 60%"
                aria-hidden="true"
              ></span>
              <span class="text-sm text-gray-600 dark:text-gray-400">
                {$LL.retroTrendsTagRetros({ count: tag.retros })}
              </span>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
</div>
