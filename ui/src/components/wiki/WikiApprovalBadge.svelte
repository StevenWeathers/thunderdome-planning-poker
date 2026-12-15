<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  import type { WikiApprovalStatus } from '../../types/wiki';

  interface Props {
    status: WikiApprovalStatus;
    /** the page changed since it was approved */
    changed?: boolean;
    /** a smaller badge, for the tree */
    compact?: boolean;
  }

  let { status, changed = false, compact = false }: Props = $props();

  const label = $derived(
    status === 'draft'
      ? $LL.wikiApprovalStatusDraft()
      : status === 'in_review'
        ? $LL.wikiApprovalStatusInReview()
        : status === 'approved'
          ? $LL.wikiApprovalStatusApproved()
          : status === 'changes_requested'
            ? $LL.wikiApprovalStatusChangesRequested()
            : '',
  );
  const colors = $derived(
    status === 'approved'
      ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-100'
      : status === 'changes_requested'
        ? 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-100'
        : status === 'in_review'
          ? 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-100'
          : 'bg-gray-200 text-gray-700 dark:bg-gray-700 dark:text-gray-200',
  );
</script>

{#if status}
  <span
    class="inline-block rounded-full font-medium {compact ? 'ms-1 px-1.5 text-xs' : 'px-2 py-0.5 text-sm'} {colors}"
    data-testid="wiki-approval-status"
    data-status={status}
  >
    {label}{#if changed && !compact}
      <span class="sr-only">, {$LL.wikiApprovalChanged()}</span>
    {/if}
  </span>
  {#if changed && !compact}
    <span
      class="inline-block rounded-full bg-orange-100 px-2 py-0.5 text-sm font-medium text-orange-800 dark:bg-orange-900 dark:text-orange-100"
      data-testid="wiki-approval-changed"
      aria-hidden="true"
    >
      {$LL.wikiApprovalChanged()}
    </span>
  {/if}
{/if}
