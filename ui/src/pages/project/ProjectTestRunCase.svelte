<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import RichText from '../../components/workitem/RichText.svelte';
  import CaseText from '../../components/testing/CaseText.svelte';
  import ResultBadge from '../../components/testing/ResultBadge.svelte';
  import ResultBugs from '../../components/testing/ResultBugs.svelte';
  import ItemAttachments from '../../components/workitem/ItemAttachments.svelte';
  import { projectImageUploader } from '../../components/workitem/uploadImage';
  import { apiErrorCode } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { TestFile, TestResultStatus, TestRunCaseDetail } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    runId: string;
    caseId: string;
  }

  let { xfetch, router, notifications, projectId, runId, caseId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const testsPath = $derived(`${appRoutes.projects}/${projectId}/tests`);

  let meta = $state<Partial<ProjectMeta>>({});
  let detail = $state<TestRunCaseDetail | null>(null);
  let saving = $state(false);
  // the form is emptied by making it anew
  let recorded = $state(0);
  // loaded when first needed, so that reading results doesn't download the editor
  let form = $state<Promise<typeof import('../../components/testing/ResultForm.svelte')> | null>(null);

  const open = $derived(!meta.archivedAt && meta.role !== 'VIEWER' && !!detail && !detail.run.closedAt);
  const uploadImage = $derived(projectImageUploader(xfetch, notifications, projectPrefix));
  const latest = $derived(detail?.results[0]);

  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());
  const load = () => data(`/test-runs/${runId}/cases/${caseId}`).then(result => (detail = result.data));

  const fileHref = (file: TestFile) =>
    `${AppConfig.PathPrefix}${projectPrefix}/test-cases/${caseId}/attachments/${file.id}`;

  function record(status: TestResultStatus, note: string) {
    saving = true;
    xfetch(`${projectPrefix}/test-runs/${runId}/cases/${caseId}/results`, {
      method: 'POST',
      body: { status, note, revision: detail?.case.revision },
    })
      .then(load)
      .then(() => recorded++)
      .catch(async error => {
        const code = await apiErrorCode(error);
        if (code === 'TEST_CASE_CHANGED') {
          notifications.danger($LL.testCaseChanged());
          await load();
          return;
        }
        notifications.danger(code === 'TEST_RUN_CLOSED' ? $LL.testRunClosed() : $LL.testRunSaveError());
      })
      .finally(() => (saving = false));
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    form = import('../../components/testing/ResultForm.svelte');
    Promise.all([data(''), load()])
      .then(([project]) => (meta = project.meta ?? {}))
      .catch(() => notifications.danger($LL.testLoadError()));
  });

  const panelClass = 'mt-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800 dark:text-white';
</script>

<svelte:head>
  <title>{detail?.case.title ?? $LL.testRun()} | {$LL.appName()}</title>
</svelte:head>

{#snippet files(list: TestFile[])}
  {#if list.length}
    <ul class="flex flex-wrap gap-3 text-sm">
      {#each list as file (file.id)}
        <li>
          <a class="text-blue-600 hover:underline dark:text-sky-400" href={fileHref(file)} download>{file.name}</a>
        </li>
      {/each}
    </ul>
  {/if}
{/snippet}

<ProjectPageLayout
  activePage="tests"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  {#if detail}
    <a class="text-blue-600 hover:underline dark:text-sky-400" href="{testsPath}/runs/{runId}">
      {detail.run.planName}
    </a>
    <div class="mt-2 flex flex-wrap items-center gap-3">
      <h1 class="text-3xl font-semibold font-rajdhani break-words dark:text-white">{detail.case.title}</h1>
      <ResultBadge status={latest?.status ?? ''} />
    </div>

    {#if latest && latest.caseRevision !== detail.case.revision}
      <p class="mt-2 text-amber-700 dark:text-amber-300" role="status">{$LL.testCaseChangedSinceRun()}</p>
    {/if}

    <div class={panelClass}>
      <CaseText preconditions={detail.case.preconditions} steps={detail.case.steps} />
    </div>

    <ItemAttachments
      {xfetch}
      {notifications}
      basePath="{projectPrefix}/test-cases/{caseId}/attachments"
      readOnly={true}
      version={String(detail.case.revision)}
    />

    {#if open && form}
      <div class={panelClass}>
        {#await form then { default: ResultForm }}
          {#key recorded}
            <ResultForm {saving} {uploadImage} onRecord={record} />
          {/key}
        {/await}
      </div>
    {/if}

    {#if latest}
      <ItemAttachments
        {xfetch}
        {notifications}
        basePath="{projectPrefix}/test-runs/{runId}/results/{latest.id}/attachments"
        isAdmin={meta.role === 'ADMIN' || $user.rank === 'ADMIN'}
        readOnly={!open}
        version={latest.id}
      />

      <section class={panelClass} aria-labelledby="test-results">
        <h2 id="test-results" class="mb-2 font-semibold uppercase">{$LL.testResults()}</h2>
        <ul class="divide-y divide-gray-200 dark:divide-gray-700">
          {#each detail.results as result (result.id)}
            <li class="space-y-2 py-3" data-testid="test-result">
              <p class="flex flex-wrap items-center gap-3 text-sm">
                <ResultBadge status={result.status} />
                <span>{result.recordedByName}</span>
                <span class="text-gray-500 dark:text-gray-400">{new Date(result.createdAt).toLocaleString()}</span>
              </p>
              <RichText html={result.note} />
              {@render files(result.files)}
              {#if result.status === 'failed'}
                <ResultBugs
                  {xfetch}
                  {notifications}
                  {projectId}
                  basePath="{projectPrefix}/test-runs/{runId}/results/{result.id}/bugs"
                  {result}
                  releaseId={detail.releaseId}
                  sprintId={detail.sprintId}
                  readOnly={!open}
                  onChange={load}
                />
              {/if}
              <details>
                <summary class="cursor-pointer text-sm text-blue-600 dark:text-sky-400">
                  {$LL.testResultAsRead()}
                </summary>
                <div class="mt-2 space-y-2 border-s-2 border-gray-200 ps-3 dark:border-gray-600">
                  <p class="font-semibold">{result.title}</p>
                  <CaseText preconditions={result.preconditions} steps={result.steps} />
                  {@render files(result.caseFiles)}
                </div>
              </details>
            </li>
          {/each}
        </ul>
      </section>
    {/if}
  {/if}
</ProjectPageLayout>
