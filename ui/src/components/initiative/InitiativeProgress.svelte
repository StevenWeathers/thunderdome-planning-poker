<script lang="ts">
  import Badge from '../global/Badge.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { percent } from './initiativeScope';
  import { initiativeStatusBar, initiativeStatusColor, initiativeStatusKey } from './initiativeLabels';

  import type { InitiativeStatus } from '../../types/initiative';

  interface Props {
    /** 0 to 1 */
    progress: number;
    status?: InitiativeStatus;
    /** names what the bar measures for those who can't see it */
    label: string;
  }

  let { progress, status, label }: Props = $props();
</script>

<div class="flex items-center gap-3" data-testid="initiative-progress">
  <div
    class="h-2 w-32 shrink-0 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
    role="progressbar"
    aria-label={label}
    aria-valuemin="0"
    aria-valuemax="100"
    aria-valuenow={percent(progress)}
  >
    <div class="h-full {status ? initiativeStatusBar(status) : 'bg-blue-500'}" style="width: {percent(progress)}%"></div>
  </div>
  <span class="w-10 text-sm tabular-nums text-gray-700 dark:text-gray-300">{percent(progress)}%</span>
  {#if status}
    <Badge
      label={$LL[initiativeStatusKey(status)]()}
      color={initiativeStatusColor(status)}
      class="!px-2 !py-0.5 text-xs"
      testId="initiative-status"
    />
  {/if}
</div>
