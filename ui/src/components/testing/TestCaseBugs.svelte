<script lang="ts">
  import { onMount } from 'svelte';
  import BugLink from './BugLink.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TestLinkedItem } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    projectId: string;
    caseId: string;
  }

  let { xfetch, notifications, projectPrefix, projectId, caseId }: Props = $props();

  let bugs = $state<TestLinkedItem[]>([]);

  onMount(() => {
    xfetch(`${projectPrefix}/test-cases/${caseId}/bugs`)
      .then(res => res.json())
      .then(result => (bugs = result.data))
      .catch(() => notifications.danger($LL.testLoadError()));
  });
</script>

{#if bugs.length}
  <section class="mt-8" aria-labelledby="test-case-bugs" data-testid="test-case-bugs">
    <h2 id="test-case-bugs" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.testBugs()}
    </h2>
    <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
      {#each bugs as bug (bug.id)}
        <li class="py-2"><BugLink {projectId} item={bug} /></li>
      {/each}
    </ul>
  </section>
{/if}
