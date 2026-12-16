<script lang="ts">
  import Badge from '../global/Badge.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { percent } from './objectiveScope';
  import { statusBar, statusColor, statusKey } from './objectiveLabels';

  import type { ObjectiveStatus } from '../../types/objective';

  interface Props {
    /** 0 to 1 */
    progress: number;
    status?: ObjectiveStatus;
    /** names what the bar measures for those who can't see it */
    label: string;
  }

  let { progress, status, label }: Props = $props();
</script>

<div class="flex items-center gap-3" data-testid="objective-progress">
  <div
    class="h-2 w-32 shrink-0 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
    role="progressbar"
    aria-label={label}
    aria-valuemin="0"
    aria-valuemax="100"
    aria-valuenow={percent(progress)}
  >
    <div class="h-full {status ? statusBar(status) : 'bg-blue-500'}" style="width: {percent(progress)}%"></div>
  </div>
  <span class="w-10 text-sm tabular-nums text-gray-700 dark:text-gray-300">{percent(progress)}%</span>
  {#if status}
    <Badge
      label={$LL[statusKey(status)]()}
      color={statusColor(status)}
      class="!px-2 !py-0.5 text-xs"
      testId="objective-status"
    />
  {/if}
</div>
