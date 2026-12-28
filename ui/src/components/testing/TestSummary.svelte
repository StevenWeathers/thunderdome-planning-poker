<script lang="ts">
  import { onMount } from 'svelte';
  import TestCounts from './TestCounts.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TestSummary } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    releaseId?: string;
    sprintId?: string;
  }

  let { xfetch, notifications, projectId, releaseId = '', sprintId = '' }: Props = $props();

  let summary = $state<TestSummary | null>(null);

  onMount(() => {
    const scope = new URLSearchParams(releaseId ? { releaseId } : { sprintId });
    xfetch(`/api/projects/${projectId}/test-summary?${scope}`)
      .then(res => res.json())
      .then(result => (summary = result.data))
      .catch(() => notifications.danger($LL.testLoadError()));
  });
</script>

<!-- only where something was planned -->
{#if summary?.counts && (summary.runs.length || Object.values(summary.counts).some(Boolean))}
  <section
    class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
    aria-labelledby="test-summary"
    data-testid="test-summary"
  >
    <h2 id="test-summary" class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">
      {$LL.testSummary()}
    </h2>
    <TestCounts counts={summary.counts} />
    <ul class="mt-3 divide-y divide-gray-200 dark:divide-gray-700">
      {#each summary.runs as run (run.id)}
        <li class="flex flex-wrap items-center justify-between gap-2 py-2">
          <a
            class="min-w-0 break-words font-medium text-blue-600 hover:underline dark:text-sky-400"
            href="{appRoutes.projects}/{projectId}/tests/runs/{run.id}"
          >
            {[run.planName, run.build, run.environment].filter(Boolean).join(' · ')}
          </a>
          <TestCounts counts={run.counts} />
        </li>
      {/each}
    </ul>
  </section>
{/if}
