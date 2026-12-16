<script lang="ts">
  import { onMount } from 'svelte';
  import { ListChecks } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { RetroFollowThrough } from '../../types/retro';

  interface Props {
    xfetch: ApiClient;
    // the team whose earlier retros' open actions are summed up
    team: { id: string; organization_id?: string; department_id?: string };
    // the retro being run, whose own actions are left out
    retroId: string;
  }

  let { xfetch, team, retroId }: Props = $props();

  const orgPrefix = $derived(team.organization_id ? `/api/organizations/${team.organization_id}` : '/api');
  const deptPrefix = $derived(team.department_id ? `${orgPrefix}/departments/${team.department_id}` : orgPrefix);
  const teamPrefix = $derived(`${deptPrefix}/teams/${team.id}`);

  let summary = $state<RetroFollowThrough['summary'] | null>(null);

  onMount(() => {
    xfetch(`${teamPrefix}/retro-follow-through?limit=1&excludeRetroId=${retroId}`)
      .then(response => response.json())
      .then(result => {
        summary = typeof result.data?.summary?.open === 'number' ? result.data.summary : null;
      })
      // the summary is a courtesy, the retro doesn't need it
      .catch(() => {});
  });
</script>

{#if summary && summary.open > 0}
  <div
    class="w-full mb-4 p-3 rounded-lg bg-white dark:bg-gray-800 shadow flex flex-wrap items-center gap-x-4 gap-y-1 text-start dark:text-white"
    role="status"
    data-testid="follow-through-start"
  >
    <span class="inline-flex items-center gap-2 font-semibold font-rajdhani text-lg">
      <ListChecks class="w-5 h-5" aria-hidden="true" />
      {$LL.retroFollowThroughStartTitle()}
    </span>
    <span data-testid="follow-through-start-open">{$LL.retroFollowThroughStartOpen({ count: summary.open })}</span>
    <span
      class={summary.overdue ? 'font-semibold text-red-600 dark:text-red-400' : 'text-gray-600 dark:text-gray-400'}
      data-testid="follow-through-start-overdue"
    >
      {$LL.retroFollowThroughStartOverdue({ count: summary.overdue })}
    </span>
  </div>
{/if}
