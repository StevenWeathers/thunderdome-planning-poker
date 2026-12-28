<script lang="ts">
  import { resultName, resultStatuses } from './testing';
  import LL from '../../i18n/i18n-svelte';
  import type { TestCounts } from '../../types/testing';

  interface Props {
    counts: TestCounts;
  }

  let { counts }: Props = $props();
</script>

<ul class="flex flex-wrap gap-3 text-sm text-gray-700 dark:text-gray-300" data-testid="test-counts">
  {#each [...resultStatuses, 'notRun' as const] as status (status)}
    <li>{resultName($LL, status)}: <span class="font-semibold">{counts[status]}</span></li>
  {/each}
</ul>
