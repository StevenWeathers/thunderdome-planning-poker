<script lang="ts">
  import { ClipboardCheck } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    met?: number;
    total?: number;
  }

  let { met = 0, total = 0 }: Props = $props();
</script>

{#if total > 0}
  <span
    class="inline-flex items-center gap-1 whitespace-nowrap text-xs font-semibold {met === total
      ? 'text-green-700 dark:text-green-400'
      : 'text-gray-600 dark:text-gray-300'}"
    title={$LL.workItemAcceptanceProgress({ met, total })}
    data-testid="item-acceptance-progress"
  >
    <ClipboardCheck class="h-3.5 w-3.5" aria-hidden="true" />
    <span aria-hidden="true" dir="ltr">{met}/{total}</span>
    <span class="sr-only">{$LL.workItemAcceptanceProgress({ met, total })}</span>
  </span>
{/if}
