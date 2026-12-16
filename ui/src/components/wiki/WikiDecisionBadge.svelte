<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  import type { WikiDecisionStatus } from '../../types/wiki';

  interface Props {
    status: WikiDecisionStatus;
  }

  let { status }: Props = $props();

  const label = $derived(
    status === 'accepted'
      ? $LL.wikiDecisionStatusAccepted()
      : status === 'rejected'
        ? $LL.wikiDecisionStatusRejected()
        : status === 'deprecated'
          ? $LL.wikiDecisionStatusDeprecated()
          : status === 'superseded'
            ? $LL.wikiDecisionStatusSuperseded()
            : $LL.wikiDecisionStatusProposed(),
  );
  const colors = $derived(
    status === 'accepted'
      ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-100'
      : status === 'rejected'
        ? 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-100'
        : status === 'deprecated' || status === 'superseded'
          ? 'bg-gray-200 text-gray-800 dark:bg-gray-700 dark:text-gray-100'
          : 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-100',
  );
</script>

<span class="rounded-full px-2 py-0.5 text-sm font-semibold {colors}" data-testid="wiki-decision-badge" data-status={status}>
  {label}
</span>
