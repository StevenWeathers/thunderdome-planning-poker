<script lang="ts">
  import { resultName } from './testing';
  import LL from '../../i18n/i18n-svelte';
  import type { TestResultStatus } from '../../types/testing';

  interface Props {
    status: TestResultStatus | '';
  }

  let { status }: Props = $props();

  const colors: Record<TestResultStatus | '', string> = {
    passed: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    failed: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
    blocked: 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200',
    skipped: 'bg-sky-100 text-sky-800 dark:bg-sky-900 dark:text-sky-200',
    '': 'bg-gray-100 text-gray-700 dark:bg-gray-700 dark:text-gray-200',
  };
</script>

<span class="rounded px-2 py-0.5 text-sm font-semibold {colors[status]}" data-testid="test-result-status">
  {resultName($LL, status)}
</span>
