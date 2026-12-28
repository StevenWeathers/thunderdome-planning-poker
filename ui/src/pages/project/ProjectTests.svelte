<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import TextInput from '../../components/forms/TextInput.svelte';
  import TestsTabs from '../../components/testing/TestsTabs.svelte';
  import FolderForm from '../../components/testing/FolderForm.svelte';
  import { folderTree, priorities, priorityName, withSubfolders } from '../../components/testing/testing';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { TestCaseSummary, TestFolder } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let folders = $state<TestFolder[]>([]);
  let cases = $state<TestCaseSummary[] | null>(null);
  // the folder shown, all cases when empty
  let folderId = $state(new URLSearchParams(window.location.search).get('folder') ?? '');
  let search = $state('');
  let priority = $state('');
  let archived = $state(false);
  let folderForm = $state<{ folder?: TestFolder } | null>(null);
  let deleting = $state<TestFolder | null>(null);

  const canEdit = $derived(!meta.archivedAt && meta.role !== 'VIEWER');
  const tree = $derived(folderTree(folders));
  const folder = $derived(folders.find(other => other.id === folderId));
  const inFolder = $derived(folder ? withSubfolders(folders, folder.id) : null);
  const shown = $derived(
    (cases ?? []).filter(
      testCase =>
        (!inFolder || inFolder.has(testCase.folderId)) &&
        (!priority || testCase.priority === priority) &&
        testCase.title.toLowerCase().includes(search.trim().toLowerCase()),
    ),
  );
  const casePath = $derived(`${appRoutes.projects}/${projectId}/tests`);

  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

  function loadCases() {
    const wanted = archived;

    return data(`/test-cases${wanted ? '?archived=true' : ''}`).then(result => {
      if (wanted === archived) {
        cases = result.data;
      }
    });
  }

  function load() {
    return Promise.all([
      loadCases(),
      data('/test-folders').then(result => {
        folders = result.data;
      }),
    ]).catch(() => notifications.danger($LL.testLoadError()));
  }

  function saveFolder(values: { name: string; parentId: string }) {
    const id = folderForm?.folder?.id;
    xfetch(`${projectPrefix}/test-folders${id ? `/${id}` : ''}`, { method: id ? 'PUT' : 'POST', body: values })
      .then(() => {
        folderForm = null;
        return load();
      })
      .catch(() => notifications.danger($LL.testFolderSaveError()));
  }

  function deleteFolder() {
    const removed = deleting;
    deleting = null;
    if (!removed) {
      return;
    }
    xfetch(`${projectPrefix}/test-folders/${removed.id}`, { method: 'DELETE' })
      .then(() => {
        folderId = removed.parentId;
        return load();
      })
      .catch(() => notifications.danger($LL.testFolderSaveError()));
  }

  function changeArchived() {
    cases = null;
    void loadCases().catch(() => notifications.danger($LL.testLoadError()));
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    data('')
      .then(project => {
        projectName = project.data.name;
        meta = project.meta ?? {};
        return load();
      })
      .catch(() => notifications.danger($LL.testLoadError()));
  });
</script>

<svelte:head>
  <title>{$LL.tests()} | {$LL.appName()}</title>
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
      <div class="flex flex-wrap gap-2">
        <HollowButton onClick={() => (folderForm = {})} testid="test-folder-create">
          {$LL.testFolderCreate()}
        </HollowButton>
        <SolidButton href="{casePath}/new{folder ? `?folder=${folder.id}` : ''}" testid="test-case-create">
          {$LL.testCaseCreate()}
        </SolidButton>
      </div>
    {/if}
  </div>

  <TestsTabs {projectId} active="cases" />

  <div class="flex flex-col gap-4 lg:flex-row">
    <nav aria-label={$LL.testFolders()} class="shrink-0 rounded-lg bg-white p-2 shadow dark:bg-gray-800 lg:w-64">
      <ul>
        {#each [{ id: '', name: $LL.testAllCases(), depth: 1, caseCount: undefined }, ...tree] as option (option.id)}
          <li>
            <button
              type="button"
              class="flex w-full justify-between gap-2 rounded px-2 py-1 text-start dark:text-white {(folder?.id ??
                '') === option.id
                ? 'bg-blue-100 dark:bg-gray-700'
                : 'hover:bg-gray-100 dark:hover:bg-gray-700'}"
              style="padding-inline-start: {option.depth * 0.75}rem"
              aria-current={(folder?.id ?? '') === option.id ? 'true' : undefined}
              data-testid="test-folder"
              onclick={() => (folderId = option.id)}
            >
              <span class="break-words">{option.name}</span>
              {#if option.caseCount}
                <span class="text-gray-500 dark:text-gray-400">{option.caseCount}</span>
              {/if}
            </button>
          </li>
        {/each}
      </ul>
    </nav>

    <div class="min-w-0 flex-1">
      <div class="mb-3 flex flex-wrap items-center gap-3">
        <div class="min-w-48 flex-1">
          <TextInput bind:value={search} aria-label={$LL.testSearch()} placeholder={$LL.testSearch()} />
        </div>
        <SelectInput bind:value={priority} aria-label={$LL.testPriority()}>
          <option value="">{$LL.testPriorityAny()}</option>
          {#each priorities as option (option)}
            <option value={option}>{priorityName($LL, option)}</option>
          {/each}
        </SelectInput>
        <label class="flex items-center gap-2 dark:text-white">
          <input type="checkbox" bind:checked={archived} onchange={changeArchived} />
          {$LL.testShowArchived()}
        </label>
        {#if folder && canEdit}
          <HollowButton onClick={() => (folderForm = { folder })} testid="test-folder-edit">
            {$LL.testFolderEdit()}
          </HollowButton>
          <HollowButton color="red" onClick={() => (deleting = folder)} testid="test-folder-delete">
            {$LL.testFolderDelete()}
          </HollowButton>
        {/if}
      </div>

      {#if cases && !shown.length}
        <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.testCasesNone()}</p>
      {:else if cases}
        <ul class="divide-y divide-gray-200 rounded-lg bg-white shadow dark:divide-gray-700 dark:bg-gray-800">
          {#each shown as testCase (testCase.id)}
            <li class="flex flex-wrap items-center gap-2 px-4 py-2" data-testid="test-case">
              <a class="flex-1 break-words text-blue-600 hover:underline dark:text-sky-400" href="{casePath}/{testCase.id}">
                {testCase.title}
              </a>
              {#each testCase.labels as label (label)}
                <span class="rounded bg-gray-200 px-2 text-sm dark:bg-gray-700 dark:text-white">{label}</span>
              {/each}
              <span class="text-sm text-gray-600 dark:text-gray-400">{priorityName($LL, testCase.priority)}</span>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </div>

  {#if folderForm}
    <FolderForm
      {folders}
      folder={folderForm.folder}
      parentId={folder?.id ?? ''}
      onSave={saveFolder}
      onClose={() => (folderForm = null)}
    />
  {/if}
  {#if deleting}
    <DeleteConfirmation
      confirmText={$LL.testFolderDeleteConfirm()}
      confirmBtnText={$LL.testFolderDelete()}
      handleDelete={deleteFolder}
      toggleDelete={() => (deleting = null)}
    />
  {/if}
</ProjectPageLayout>
