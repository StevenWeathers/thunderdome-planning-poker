<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import TestCounts from '../../components/testing/TestCounts.svelte';
  import ResultBadge from '../../components/testing/ResultBadge.svelte';
  import { apiErrorCode } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { TestCaseSummary, TestRunDetail } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    runId: string;
  }

  let { xfetch, router, notifications, projectId, runId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const testsPath = $derived(`${appRoutes.projects}/${projectId}/tests`);
  const base = $derived(`${projectPrefix}/test-runs/${runId}`);

  let meta = $state<Partial<ProjectMeta>>({});
  let run = $state<TestRunDetail | null>(null);
  let cases = $state<TestCaseSummary[]>([]);
  let adding = $state('');
  let deleting = $state(false);

  const canEdit = $derived(!meta.archivedAt && meta.role !== 'VIEWER');
  const open = $derived(canEdit && !!run && !run.closedAt);
  const addable = $derived(cases.filter(testCase => !run?.cases.some(other => other.caseId === testCase.id)));

  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());
  const load = () => data(`/test-runs/${runId}`).then(result => (run = result.data));

  async function failed(error: unknown) {
    notifications.danger(
      (await apiErrorCode(error)) === 'TEST_HAS_RESULTS' ? $LL.testHasResults() : $LL.testRunSaveError(),
    );
  }

  function change(path: string, method: string, body?: unknown) {
    xfetch(`${base}${path}`, { method, body }).then(load).catch(failed);
  }

  function add() {
    const caseId = adding;
    adding = '';
    if (caseId) {
      change('/cases', 'POST', { caseIds: [caseId] });
    }
  }

  function remove() {
    deleting = false;
    xfetch(base, { method: 'DELETE' })
      .then(() => router.route(`${testsPath}/plans/${run?.planId}`))
      .catch(failed);
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    Promise.all([data(''), data('/test-cases'), load()])
      .then(([project, caseList]) => {
        meta = project.meta ?? {};
        cases = caseList.data;
      })
      .catch(() => notifications.danger($LL.testLoadError()));
  });
</script>

<svelte:head>
  <title>{run?.planName ?? $LL.testRuns()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="tests"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  {#if run}
    <a class="text-blue-600 hover:underline dark:text-sky-400" href="{testsPath}/plans/{run.planId}">
      {run.planName}
    </a>
    <div class="mt-2 flex flex-wrap items-center justify-between gap-2">
      <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">{$LL.testRun()}</h1>
      {#if canEdit}
        <div class="flex flex-wrap gap-2">
          {#if run.closedAt}
            <HollowButton onClick={() => change('/closed', 'DELETE')} testid="test-run-reopen">
              {$LL.testRunReopen()}
            </HollowButton>
          {:else}
            <HollowButton onClick={() => change('/closed', 'PUT')} testid="test-run-close">
              {$LL.testRunClose()}
            </HollowButton>
          {/if}
          <HollowButton color="red" onClick={() => (deleting = true)} testid="test-run-delete">
            {$LL.delete()}
          </HollowButton>
        </div>
      {/if}
    </div>
    <p class="mb-2 flex flex-wrap gap-3 text-sm text-gray-600 dark:text-gray-400">
      {#if run.build}<span>{$LL.testRunBuild()}: {run.build}</span>{/if}
      {#if run.environment}<span>{$LL.testRunEnvironment()}: {run.environment}</span>{/if}
      {#if run.closedAt}<span class="font-semibold">{$LL.testRunClosed()}</span>{/if}
    </p>
    <div class="mb-4"><TestCounts counts={run.counts} /></div>

    <ul class="divide-y divide-gray-200 rounded-lg bg-white px-4 shadow dark:divide-gray-700 dark:bg-gray-800">
      {#each run.cases as testCase (testCase.caseId)}
        <li class="flex items-center gap-3 py-2" data-testid="test-run-case">
          <a
            class="min-w-0 flex-1 break-words text-blue-600 hover:underline dark:text-sky-400"
            href="{testsPath}/runs/{runId}/cases/{testCase.caseId}"
          >
            {testCase.title}
          </a>
          <ResultBadge status={testCase.status} />
          {#if open && !testCase.status}
            <button
              type="button"
              class="rounded p-1 text-gray-500 hover:text-red-700 dark:hover:text-red-300"
              aria-label={$LL.testRunCaseRemove({ name: testCase.title })}
              onclick={() => change(`/cases/${testCase.caseId}`, 'DELETE')}
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>

    {#if open && addable.length}
      <div class="mt-3">
        <SelectInput bind:value={adding} onchange={add} aria-label={$LL.testRunCaseAdd()}>
          <option value="">{$LL.testRunCaseAdd()}</option>
          {#each addable as testCase (testCase.id)}
            <option value={testCase.id}>{testCase.title}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
  {/if}

  {#if deleting}
    <DeleteConfirmation
      confirmText={$LL.testRunDeleteConfirm()}
      confirmBtnText={$LL.delete()}
      handleDelete={remove}
      toggleDelete={() => (deleting = false)}
    />
  {/if}
</ProjectPageLayout>
