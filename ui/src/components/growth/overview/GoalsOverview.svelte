<script lang="ts">
  import LL from '../../../i18n/i18n-svelte';
  import ObjectiveProgress from '../../objective/ObjectiveProgress.svelte';
  import { localDay } from '../../report/reportCsv';
  import Overview from './Overview.svelte';
  import { fetchData } from './fetchData';

  import type { ApiClient } from '../../../types/apiclient';
  import type { Goal } from '../../../types/goal';

  interface Props {
    xfetch: ApiClient;
    organizationId: string;
  }

  let { xfetch, organizationId }: Props = $props();

  /** those whose period today falls in */
  const load = () =>
    fetchData<Goal[]>(xfetch, `/api/organizations/${organizationId}/goals`).then(goals => {
      const today = localDay(new Date());

      return goals.filter(goal => goal.periodStart <= today && today <= goal.periodEnd);
    });
</script>

<Overview {load}>
  {#snippet children(goals)}
    {#if goals.length === 0}
      <p>{$LL.myGrowthNoGoals()}</p>
    {:else}
      <p class="font-semibold">{$LL.myGrowthActiveGoals({ count: goals.length })}</p>
      <ul class="space-y-2">
        {#each goals.slice(0, 3) as goal (goal.id)}
          <li>
            <p class="line-clamp-1 break-words" dir="auto">{goal.title}</p>
            <ObjectiveProgress progress={goal.progress} status={goal.status} label={goal.title} />
          </li>
        {/each}
      </ul>
    {/if}
  {/snippet}
</Overview>
