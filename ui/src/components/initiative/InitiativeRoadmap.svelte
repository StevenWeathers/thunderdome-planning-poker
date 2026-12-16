<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { initiativeStatusBar, initiativeStatusKey } from './initiativeLabels';
  import { initiativeHref, initiativeRoadmapLayout, percent } from './initiativeScope';

  import type { Initiative } from '../../types/initiative';

  interface Props {
    initiatives: Initiative[];
  }

  let { initiatives }: Props = $props();

  const layout = $derived(initiativeRoadmapLayout(initiatives));
  const monthName = (key: string) =>
    new Date(`${key}-01T00:00:00Z`).toLocaleDateString(undefined, { month: 'short', year: '2-digit', timeZone: 'UTC' });
</script>

<div class="overflow-x-auto" data-testid="initiative-roadmap">
  {#if layout.bars.length === 0}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.initiativeRoadmapEmpty()}</p>
  {:else}
    <div class="min-w-[40rem] text-gray-800 dark:text-gray-200" role="group" aria-label={$LL.initiativeViewRoadmap()}>
      <div aria-hidden="true" class="relative mb-2 h-6 border-b border-gray-300 dark:border-gray-700">
        {#each layout.months as month (month.key)}
          <span
            class="absolute top-0 truncate border-s border-gray-200 ps-1 text-xs text-gray-600 dark:border-gray-700 dark:text-gray-400"
            style="inset-inline-start: {month.left}%; width: {month.width}%"
          >
            {monthName(month.key)}
          </span>
        {/each}
      </div>
      <ul class="space-y-2">
        {#each layout.bars as bar (bar.initiative.id)}
          <li class="relative h-9" data-testid="initiative-roadmap-row">
            <a
              href={initiativeHref(bar.initiative)}
              class="absolute top-0 flex h-9 items-center overflow-hidden rounded bg-gray-200 px-2 text-sm text-gray-900 hover:ring-2 hover:ring-blue-500 dark:bg-gray-700 dark:text-white"
              style="inset-inline-start: {bar.left}%; width: max({bar.width}%, 4rem)"
              title="{bar.initiative.title} · {bar.initiative.startDate} – {bar.initiative.endDate} · {$LL[
                initiativeStatusKey(bar.initiative.status)
              ]()} · {percent(bar.initiative.progress)}%"
            >
              <span
                class="absolute inset-y-0 start-0 opacity-40 {initiativeStatusBar(bar.initiative.status)}"
                style="width: {percent(bar.initiative.progress)}%"
              ></span>
              <span class="relative truncate">{bar.initiative.title}</span>
            </a>
          </li>
        {/each}
      </ul>
    </div>
  {/if}
</div>
