<script lang="ts">
  import { Flag } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** why the item is flagged, shown when the badge is hovered or focused */
    reason: string;
  }

  let { reason }: Props = $props();
</script>

<span
  class="inline-flex items-center gap-1 whitespace-nowrap rounded bg-amber-100 px-1.5 text-xs font-semibold uppercase text-amber-900 dark:bg-amber-900 dark:text-amber-100"
  title={reason}
  data-testid="item-flagged"
>
  <Flag class="h-3 w-3" aria-hidden="true" />
  {$LL.workItemFlagged()}
  <span class="sr-only">: {reason}</span>
</span>
