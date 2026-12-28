<script lang="ts">
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    projectId: string;
    active: 'cases' | 'plans';
  }

  let { projectId, active }: Props = $props();

  const base = $derived(`${appRoutes.projects}/${projectId}/tests`);
  const tabs = $derived([
    { id: 'cases', name: $LL.testCases(), href: base },
    { id: 'plans', name: $LL.testPlans(), href: `${base}/plans` },
  ]);
</script>

<nav aria-label={$LL.tests()} class="mb-4 flex gap-4 border-b border-gray-300 dark:border-gray-700">
  {#each tabs as tab (tab.id)}
    <a
      class="-mb-px border-b-2 px-1 py-2 {tab.id === active
        ? 'border-blue-600 font-semibold text-blue-700 dark:border-sky-400 dark:text-sky-300'
        : 'border-transparent text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'}"
      href={tab.href}
      aria-current={tab.id === active ? 'page' : undefined}
    >
      {tab.name}
    </a>
  {/each}
</nav>
