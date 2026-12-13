<script lang="ts">
  import { ListChecks } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    done?: number;
    total?: number;
  }

  let { done = 0, total = 0 }: Props = $props();
</script>

{#if total > 0}
  <span
    class="inline-flex items-center gap-1 whitespace-nowrap text-xs font-semibold {done === total
      ? 'text-green-700 dark:text-green-400'
      : 'text-gray-600 dark:text-gray-300'}"
    title={$LL.workItemChecklistProgress({ done, total })}
    data-testid="item-checklist-progress"
  >
    <ListChecks class="h-3.5 w-3.5" aria-hidden="true" />
    <span aria-hidden="true" dir="ltr">{done}/{total}</span>
    <span class="sr-only">{$LL.workItemChecklistProgress({ done, total })}</span>
  </span>
{/if}
