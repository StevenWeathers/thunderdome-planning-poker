<script lang="ts">
  import { scaleLinear } from 'd3-scale';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import { round } from './figures';
  import type { ReportUnit, SprintVelocity } from '../../types/report';

  interface Props {
    /** oldest first */
    sprints: SprintVelocity[];
    unit: ReportUnit;
    projectId: string;
  }

  let { sprints, unit, projectId }: Props = $props();

  const width = 800;
  const height = 280;
  const margin = { top: 10, right: 16, bottom: 28, left: 44 };
  const AVERAGED = 3;

  const recent = $derived(sprints.slice(-AVERAGED));
  const average = $derived(
    recent.length ? recent.reduce((sum, sprint) => sum + sprint.completed[unit], 0) / recent.length : 0,
  );
  const y = $derived(
    scaleLinear()
      .domain([0, Math.max(1, ...sprints.flatMap(sprint => [sprint.committed[unit], sprint.completed[unit]]))])
      .nice()
      .range([height - margin.bottom, margin.top]),
  );
  const slot = $derived((width - margin.left - margin.right) / Math.max(1, sprints.length));
  const bar = $derived(Math.min(36, slot * 0.35));
  const shorten = (name: string) => (name.length > 12 ? `${name.slice(0, 11)}…` : name);
</script>

<p class="mb-2 text-sm font-semibold" data-testid="velocity-average">
  {$PL.reportAverage({ count: recent.length, value: round(average) })}
</p>

<!-- time runs left to right in either reading direction -->
<svg viewBox="0 0 {width} {height}" class="w-full" role="img" aria-label={$LL.reportVelocity()} dir="ltr">
  {#each y.ticks(5) as tick (tick)}
    <line x1={margin.left} x2={width - margin.right} y1={y(tick)} y2={y(tick)} class="stroke-gray-200 dark:stroke-gray-700" />
    <text x={margin.left - 6} y={y(tick) + 4} text-anchor="end" class="fill-gray-500 text-xs dark:fill-gray-400">
      {tick}
    </text>
  {/each}
  {#each sprints as sprint, index (sprint.id)}
    {@const middle = margin.left + slot * index + slot / 2}
    <rect x={middle - bar} y={y(sprint.committed[unit])} width={bar} height={y(0) - y(sprint.committed[unit])} class="fill-gray-400 dark:fill-gray-500">
      <title>{sprint.name}, {$LL.sprintCommitted()}: {round(sprint.committed[unit])}</title>
    </rect>
    <rect x={middle} y={y(sprint.completed[unit])} width={bar} height={y(0) - y(sprint.completed[unit])} class="fill-green-500">
      <title>{sprint.name}, {$LL.sprintDone()}: {round(sprint.completed[unit])}</title>
    </rect>
    <text x={middle} y={height - 8} text-anchor="middle" class="fill-gray-500 text-xs dark:fill-gray-400">
      {shorten(sprint.name)}
    </text>
  {/each}
  <line x1={margin.left} x2={width - margin.right} y1={y(average)} y2={y(average)} stroke-width="2" stroke-dasharray="6 4" class="stroke-indigo-600 dark:stroke-indigo-400" />
</svg>

<ul class="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
  <li class="flex items-center gap-2">
    <span class="inline-block h-3 w-3 bg-gray-400 dark:bg-gray-500" aria-hidden="true"></span>{$LL.sprintCommitted()}
  </li>
  <li class="flex items-center gap-2">
    <span class="inline-block h-3 w-3 bg-green-500" aria-hidden="true"></span>{$LL.sprintDone()}
  </li>
</ul>

<details class="mt-3">
  <summary class="cursor-pointer text-sm font-semibold">{$LL.reportShowData()}</summary>
  <div class="overflow-x-auto">
    <table class="mt-2 w-full text-sm" data-testid="velocity-table">
      <thead>
        <tr>
          <th class="py-1 pe-4 text-start">{$PL.workItemSprint()}</th>
          <th class="py-1 pe-4 text-start">{$LL.sprintCommitted()}</th>
          <th class="py-1 text-start">{$LL.sprintDone()}</th>
        </tr>
      </thead>
      <tbody>
        {#each sprints as sprint (sprint.id)}
          <tr class="border-t border-gray-200 dark:border-gray-700">
            <td class="py-1 pe-4">
              <a class="text-blue-600 hover:underline dark:text-sky-400" href="{appRoutes.projects}/{projectId}/sprints/{sprint.id}">
                {sprint.name}
              </a>
            </td>
            <td class="py-1 pe-4">{round(sprint.committed[unit])}</td>
            <td class="py-1">{round(sprint.completed[unit])}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
</details>
