<script lang="ts">
  import LL, { locale } from '../../../i18n/i18n-svelte';
  import { formatDay } from '../../reviewCycle/reviewCycles';
  import Overview from './Overview.svelte';
  import { fetchData } from './fetchData';

  import type { ApiClient } from '../../../types/apiclient';
  import type { GrowthProfile } from '../../../types/growth';

  interface Props {
    xfetch: ApiClient;
    organizationId: string;
  }

  let { xfetch, organizationId }: Props = $props();

  /** what is planned and not yet done, the soonest due first and those without a date last */
  const load = () =>
    fetchData<GrowthProfile>(xfetch, `/api/organizations/${organizationId}/growth`).then(profile =>
      profile.actions
        .filter(action => !action.doneDate)
        .sort((a, b) => (a.dueDate || '9999').localeCompare(b.dueDate || '9999')),
    );
</script>

<Overview {load}>
  {#snippet children(actions)}
    {#if actions.length === 0}
      <p>{$LL.myGrowthNoFocus()}</p>
    {:else}
      <p class="font-semibold">{$LL.myGrowthOpenActions({ count: actions.length })}</p>
      <ul class="space-y-1">
        {#each actions.slice(0, 3) as action (action.id)}
          <li class="line-clamp-2 break-words" dir="auto">
            {action.title}
            {#if action.dueDate}
              <span class="text-gray-500 dark:text-gray-400">· {formatDay($locale, action.dueDate)}</span>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  {/snippet}
</Overview>
