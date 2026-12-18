<script lang="ts">
  import { onMount } from 'svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import ObjectiveProgress from '../objective/ObjectiveProgress.svelte';
  import { formatDay } from '../reviewCycle/reviewCycles';

  import type { ApiClient } from '../../types/apiclient';
  import type { Goal } from '../../types/goal';

  interface Props {
    xfetch: ApiClient;
    pairingId: string;
  }

  let { xfetch, pairingId }: Props = $props();

  let goals = $state.raw<Goal[]>([]);

  onMount(() => {
    xfetch(`/api/my-reviews/${pairingId}/goals`)
      .then(res => res.json())
      .then(result => (goals = Array.isArray(result.data) ? result.data : []))
      // the review is written with or without them
      .catch(() => {});
  });
</script>

{#if goals.length > 0}
  <section class="mb-4 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="review-goals">
    <h2 class="mb-2 text-xl font-semibold uppercase font-rajdhani dark:text-white">{$LL.goalsOfPeriod()}</h2>
    <ul class="space-y-3">
      {#each goals as goal (goal.id)}
        <li>
          <div class="flex flex-wrap items-center gap-3">
            <span class="grow break-words font-semibold text-gray-900 dark:text-white" dir="auto">{goal.title}</span>
            <ObjectiveProgress progress={goal.progress} status={goal.status} label={goal.title} />
          </div>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            {formatDay($locale, goal.periodStart)} – {formatDay($locale, goal.periodEnd)}
            {#if goal.statusNote}· <bdi>{goal.statusNote}</bdi>{/if}
          </p>
        </li>
      {/each}
    </ul>
  </section>
{/if}
