<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import RichText from '../../components/workitem/RichText.svelte';
  import TestCaseItems from '../../components/testing/TestCaseItems.svelte';
  import TestCaseBugs from '../../components/testing/TestCaseBugs.svelte';
  import ItemAttachments from '../../components/workitem/ItemAttachments.svelte';
  import { projectImageUploader } from '../../components/workitem/uploadImage';
  import { priorityName } from '../../components/testing/testing';
  import { apiErrorCode } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { TestCaseValues } from '../../components/testing/TestCaseForm.svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { TestCase, TestFolder } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    /** new when writing a case */
    caseId: string;
  }

  let { xfetch, router, notifications, projectId, caseId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const testsPath = $derived(`${appRoutes.projects}/${projectId}/tests`);
  const isNew = $derived(caseId === 'new');
  const folderFromAddress = new URLSearchParams(window.location.search).get('folder') ?? '';

  let meta = $state<Partial<ProjectMeta>>({});
  let folders = $state<TestFolder[]>([]);
  let labelSuggestions = $state<string[]>([]);
  let testCase = $state<TestCase | null>(null);
  let ready = $state(false);
  let editing = $state(false);
  let saving = $state(false);
  let deleting = $state(false);
  // loaded when first needed, so that reading cases doesn't download the editor
  let form = $state<Promise<typeof import('../../components/testing/TestCaseForm.svelte')> | null>(null);

  const canEdit = $derived(!meta.archivedAt && meta.role !== 'VIEWER');
  const uploadImage = $derived(projectImageUploader(xfetch, notifications, projectPrefix));
  const folderName = $derived(folders.find(folder => folder.id === testCase?.folderId)?.name);

  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

  function edit() {
    form = import('../../components/testing/TestCaseForm.svelte');
    editing = true;
  }

  function save(values: TestCaseValues) {
    saving = true;
    xfetch(`${projectPrefix}/test-cases${isNew ? '' : `/${caseId}`}`, {
      method: isNew ? 'POST' : 'PUT',
      body: values,
    })
      .then(res => res.json())
      .then(result => {
        if (isNew) {
          router.route(`${testsPath}/${result.data.id}`);
          return;
        }
        testCase = result.data;
        editing = false;
      })
      .catch(() => notifications.danger($LL.testCaseSaveError()))
      .finally(() => (saving = false));
  }

  function cancel() {
    if (isNew) {
      router.route(testsPath);
      return;
    }
    editing = false;
  }

  function setArchived(archived: boolean) {
    xfetch(`${projectPrefix}/test-cases/${caseId}/archive`, { method: archived ? 'PUT' : 'DELETE' })
      .then(() => data(`/test-cases/${caseId}`))
      .then(result => (testCase = result.data))
      .catch(() => notifications.danger($LL.testCaseSaveError()));
  }

  function remove() {
    deleting = false;
    xfetch(`${projectPrefix}/test-cases/${caseId}`, { method: 'DELETE' })
      .then(() => router.route(testsPath))
      .catch(async error => {
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'TEST_HAS_RESULTS'
            ? $LL.testHasResults()
            : code === 'TEST_CASE_IN_CLOSED_RUN'
              ? $LL.testCaseInClosedRun()
              : $LL.testCaseSaveError(),
        );
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    Promise.all([
      data(''),
      data('/test-folders'),
      data('/item-labels'),
      isNew ? Promise.resolve({ data: null }) : data(`/test-cases/${caseId}`),
    ])
      .then(([project, folderList, labels, found]) => {
        meta = project.meta ?? {};
        folders = folderList.data;
        labelSuggestions = labels.data;
        testCase = found.data;
        ready = true;
        if (isNew) {
          edit();
        }
      })
      .catch(() => notifications.danger($LL.testLoadError()));
  });
</script>

<svelte:head>
  <title>{testCase?.title ?? $LL.tests()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="tests"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  <a class="text-blue-600 hover:underline dark:text-sky-400" href={testsPath}>{$LL.tests()}</a>

  {#if ready && editing && form}
    <div class="mt-3 rounded-lg bg-white p-4 shadow dark:bg-gray-800">
      {#await form then { default: TestCaseForm }}
        <TestCaseForm
          testCase={testCase ?? undefined}
          {folders}
          folderId={folderFromAddress}
          {labelSuggestions}
          {saving}
          {uploadImage}
          onSave={save}
          onCancel={cancel}
        />
      {/await}
    </div>
  {:else if testCase}
    <div class="mt-2 flex flex-wrap items-center justify-between gap-2">
      <h1 class="text-3xl font-semibold font-rajdhani break-words dark:text-white">{testCase.title}</h1>
      {#if canEdit}
        <div class="flex flex-wrap gap-2">
          <SolidButton onClick={edit} testid="test-case-edit">{$LL.edit()}</SolidButton>
          {#if testCase.archivedAt}
            <HollowButton onClick={() => setArchived(false)} testid="test-case-restore">
              {$LL.workItemRestore()}
            </HollowButton>
          {:else}
            <HollowButton onClick={() => setArchived(true)} testid="test-case-archive">{$LL.workItemArchive()}</HollowButton>
          {/if}
          <HollowButton color="red" onClick={() => (deleting = true)} testid="test-case-delete">
            {$LL.delete()}
          </HollowButton>
        </div>
      {/if}
    </div>
    <p class="mb-4 flex flex-wrap gap-3 text-sm text-gray-600 dark:text-gray-400">
      <span>{$LL.testPriority()}: {priorityName($LL, testCase.priority)}</span>
      <span>{$LL.testFolder()}: {folderName ?? $LL.testFolderTopLevel()}</span>
      {#if testCase.labels.length}
        <span>{$LL.workItemLabels()}: {testCase.labels.join(', ')}</span>
      {/if}
      {#if testCase.changedSinceRun}
        <span class="text-amber-700 dark:text-amber-300">{$LL.testCaseChangedSinceRun()}</span>
      {/if}
      {#if testCase.archivedAt}
        <span class="font-semibold">{$LL.testCaseArchived()}</span>
      {/if}
    </p>

    <div class="space-y-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800 dark:text-white">
      {#if testCase.preconditions}
        <section aria-labelledby="test-preconditions">
          <h2 id="test-preconditions" class="mb-1 font-semibold uppercase">{$LL.testPreconditions()}</h2>
          <RichText html={testCase.preconditions} testid="test-preconditions-text" />
        </section>
      {/if}
      <section aria-labelledby="test-steps">
        <h2 id="test-steps" class="mb-1 font-semibold uppercase">{$LL.testSteps()}</h2>
        {#if !testCase.steps.length}
          <p class="text-gray-600 dark:text-gray-400">{$LL.testStepsNone()}</p>
        {/if}
        <ol class="divide-y divide-gray-200 dark:divide-gray-700">
          {#each testCase.steps as step, index (index)}
            <li class="grid gap-2 py-2 md:grid-cols-[2rem_1fr_1fr]" data-testid="test-step">
              <span class="font-semibold">{index + 1}.</span>
              <div>
                <h3 class="text-sm text-gray-600 dark:text-gray-400">{$LL.testStepAction()}</h3>
                <RichText html={step.action} />
              </div>
              <div>
                <h3 class="text-sm text-gray-600 dark:text-gray-400">{$LL.testStepExpected()}</h3>
                <RichText html={step.expected} />
              </div>
            </li>
          {/each}
        </ol>
      </section>
    </div>

    <TestCaseItems {xfetch} {notifications} {projectPrefix} {projectId} {caseId} readOnly={!canEdit} />

    <TestCaseBugs {xfetch} {notifications} {projectPrefix} {projectId} {caseId} />

    <ItemAttachments
      {xfetch}
      {notifications}
      basePath="{projectPrefix}/test-cases/{caseId}/attachments"
      isAdmin={meta.role === 'ADMIN' || $user.rank === 'ADMIN'}
      readOnly={!canEdit}
    />
  {/if}

  {#if deleting}
    <DeleteConfirmation
      confirmText={$LL.testCaseDeleteConfirm()}
      confirmBtnText={$LL.delete()}
      handleDelete={remove}
      toggleDelete={() => (deleting = false)}
    />
  {/if}
</ProjectPageLayout>
