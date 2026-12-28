<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import TestsTabs from '../../components/testing/TestsTabs.svelte';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { TestPlan } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const plansPath = $derived(`${appRoutes.projects}/${projectId}/tests/plans`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let plans = $state<TestPlan[] | null>(null);

  const canEdit = $derived(!meta.archivedAt && meta.role !== 'VIEWER');
  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    Promise.all([data(''), data('/test-plans')])
      .then(([project, found]) => {
        projectName = project.data.name;
        meta = project.meta ?? {};
        plans = found.data;
      })
      .catch(() => notifications.danger($LL.testLoadError()));
  });
</script>

<svelte:head>
  <title>{$LL.testPlans()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="tests"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
    <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">
      {projectName}
      <span class="text-gray-500 dark:text-gray-400">{$LL.tests()}</span>
    </h1>
    {#if canEdit}
      <SolidButton href="{plansPath}/new" testid="test-plan-create">{$LL.testPlanCreate()}</SolidButton>
    {/if}
  </div>

  <TestsTabs {projectId} active="plans" />

  {#if plans && !plans.length}
    <p class="text-gray-600 dark:text-gray-400">{$LL.testPlansNone()}</p>
  {:else if plans}
    <ul class="divide-y divide-gray-200 rounded-lg bg-white px-4 shadow dark:divide-gray-700 dark:bg-gray-800">
      {#each plans as plan (plan.id)}
        <li class="flex flex-wrap items-center justify-between gap-2 py-3" data-testid="test-plan">
          <a class="text-blue-600 hover:underline dark:text-sky-400" href="{plansPath}/{plan.id}">{plan.name}</a>
          <span class="text-sm text-gray-600 dark:text-gray-400">
            {$LL.testPlanSummary({ cases: plan.caseCount, runs: plan.runCount })}
          </span>
        </li>
      {/each}
    </ul>
  {/if}
</ProjectPageLayout>
