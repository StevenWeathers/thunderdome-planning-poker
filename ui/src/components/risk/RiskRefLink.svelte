<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { bandClasses, riskPath } from './riskLabels';

  import type { RiskRef } from '../../types/risk';

  interface Props {
    risk: RiskRef;
  }

  let { risk }: Props = $props();
</script>

<span class="inline-flex min-w-0 flex-wrap items-center gap-2" data-testid="risk-ref">
  <span class="rounded px-2 py-0.5 text-sm font-semibold {bandClasses[risk.band]}">{risk.score}</span>
  <a class="min-w-0 break-words text-blue-700 hover:underline dark:text-sky-400" href={riskPath(risk)} dir="auto">
    {risk.title}
  </a>
  <span class="text-sm text-gray-500 dark:text-gray-400">
    <bdi>{risk.source.name}</bdi>
    {#if risk.closed}· {$LL.linkedRiskClosed()}{/if}
  </span>
</span>
