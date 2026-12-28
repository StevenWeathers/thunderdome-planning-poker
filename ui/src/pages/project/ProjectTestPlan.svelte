<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import TextInput from '../../components/forms/TextInput.svelte';
  import SelectInput from '../../components/forms/SelectInput.svelte';
  import TestCounts from '../../components/testing/TestCounts.svelte';
  import { apiErrorCode } from '../../components/workitem/itemLookups';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { TestCaseSummary, TestPlanDetail } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    /** new when making a plan */
    planId: string;
  }

  let { xfetch, router, notifications, projectId, planId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const testsPath = $derived(`${appRoutes.projects}/${projectId}/tests`);
  const isNew = $derived(planId === 'new');

  let meta = $state<Partial<ProjectMeta>>({});
  let plan = $state<TestPlanDetail | null>(null);
  let cases = $state<TestCaseSummary[]>([]);
  let releases = $state<{ id: string; name: string }[]>([]);
  let sprints = $state<{ id: string; name: string }[]>([]);
  let ready = $state(false);
  let saving = $state(false);
  let deleting = $state(false);

  let name = $state('');
  // release:ID or sprint:ID, empty for neither
  let scope = $state('');
  let selected = $state<string[]>([]);
  let search = $state('');
  let build = $state('');
  let environment = $state('');

  const canEdit = $derived(!meta.archivedAt && meta.role !== 'VIEWER');
  // a case the plan lists stays listed once archived
  const offered = $derived([...cases, ...(plan?.cases.filter(testCase => testCase.archivedAt) ?? [])]);
  const shown = $derived(
    offered.filter(testCase => testCase.title.toLowerCase().includes(search.trim().toLowerCase())),
  );

  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

  function show(found: TestPlanDetail) {
    plan = found;
    name = found.name;
    scope = found.releaseId ? `release:${found.releaseId}` : found.sprintId ? `sprint:${found.sprintId}` : '';
    selected = found.cases.map(testCase => testCase.id);
  }

  async function failed(error: unknown) {
    notifications.danger(
      (await apiErrorCode(error)) === 'TEST_HAS_RESULTS' ? $LL.testHasResults() : $LL.testPlanSaveError(),
    );
  }

  function save(event: Event) {
    event.preventDefault();
    const [kind, id] = scope.split(':');
    saving = true;
    xfetch(`${projectPrefix}/test-plans${isNew ? '' : `/${planId}`}`, {
      method: isNew ? 'POST' : 'PUT',
      body: {
        name: name.trim(),
        releaseId: kind === 'release' ? id : '',
        sprintId: kind === 'sprint' ? id : '',
        caseIds: $state.snapshot(selected),
      },
    })
      .then(res => res.json())
      .then(result => {
        if (isNew) {
          router.route(`${testsPath}/plans/${result.data.id}`);
          return;
        }
        show(result.data);
        notifications.success($LL.testPlanSaved());
      })
      .catch(failed)
      .finally(() => (saving = false));
  }

  function startRun(event: Event) {
    event.preventDefault();
    xfetch(`${projectPrefix}/test-plans/${planId}/runs`, { method: 'POST', body: { build, environment } })
      .then(res => res.json())
      .then(result => router.route(`${testsPath}/runs/${result.data.id}`))
      .catch(failed);
  }

  function remove() {
    deleting = false;
    xfetch(`${projectPrefix}/test-plans/${planId}`, { method: 'DELETE' })
      .then(() => router.route(`${testsPath}/plans`))
      .catch(failed);
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    Promise.all([
      data(''),
      data('/test-cases'),
      data('/releases'),
      data('/sprints'),
      isNew ? Promise.resolve({ data: null }) : data(`/test-plans/${planId}`),
    ])
      .then(([project, caseList, releaseList, sprintList, found]) => {
        meta = project.meta ?? {};
        cases = caseList.data;
        releases = releaseList.data;
        sprints = sprintList.data;
        if (found.data) {
          show(found.data);
        }
        ready = true;
      })
      .catch(() => notifications.danger($LL.testLoadError()));
  });

  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-300';
  const panelClass = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800 dark:text-white';
</script>

<svelte:head>
  <title>{plan?.name ?? $LL.testPlans()} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="tests"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  <a class="text-blue-600 hover:underline dark:text-sky-400" href="{testsPath}/plans">{$LL.testPlans()}</a>

  {#if ready}
    <div class="mt-2 mb-4 flex flex-wrap items-center justify-between gap-2">
      <h1 class="text-3xl font-semibold font-rajdhani break-words dark:text-white">
        {plan?.name ?? $LL.testPlanCreate()}
      </h1>
      {#if canEdit && plan}
        <HollowButton color="red" onClick={() => (deleting = true)} testid="test-plan-delete">
          {$LL.delete()}
        </HollowButton>
      {/if}
    </div>

    {#if plan}
      <section class="{panelClass} mb-4" aria-labelledby="test-runs">
        <h2 id="test-runs" class="mb-2 font-semibold uppercase">{$LL.testRuns()}</h2>
        {#if canEdit}
          <form onsubmit={startRun} class="mb-3 flex flex-wrap items-end gap-3">
            <div class="min-w-40 flex-1">
              <label class={labelClass} for="testRunBuild">{$LL.testRunBuild()}</label>
              <TextInput id="testRunBuild" bind:value={build} maxlength={100} />
            </div>
            <div class="min-w-40 flex-1">
              <label class={labelClass} for="testRunEnvironment">{$LL.testRunEnvironment()}</label>
              <TextInput id="testRunEnvironment" bind:value={environment} maxlength={100} />
            </div>
            <SolidButton type="submit" testid="test-run-start">{$LL.testRunStart()}</SolidButton>
          </form>
        {/if}
        {#if !plan.runs.length}
          <p class="text-gray-600 dark:text-gray-400">{$LL.testRunsNone()}</p>
        {/if}
        <ul class="divide-y divide-gray-200 dark:divide-gray-700">
          {#each plan.runs as run (run.id)}
            <li class="py-2" data-testid="test-run">
              <a class="text-blue-600 hover:underline dark:text-sky-400" href="{testsPath}/runs/{run.id}">
                {[run.build, run.environment].filter(Boolean).join(' · ') || new Date(run.createdAt).toLocaleString()}
              </a>
              {#if run.closedAt}
                <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{$LL.testRunClosed()}</span>
              {/if}
              <TestCounts counts={run.counts} />
            </li>
          {/each}
        </ul>
      </section>
    {/if}

    <form onsubmit={save} class="{panelClass} space-y-4" aria-label={$LL.testPlan()}>
      <div class="grid gap-4 md:grid-cols-2">
        <div>
          <label class={labelClass} for="testPlanName">{$LL.testPlanName()}</label>
          <TextInput id="testPlanName" bind:value={name} maxlength={100} required disabled={!canEdit} />
        </div>
        <div>
          <label class={labelClass} for="testPlanScope">{$LL.testPlanScope()}</label>
          <SelectInput id="testPlanScope" bind:value={scope} disabled={!canEdit}>
            <option value="">{$LL.testPlanScopeNone()}</option>
            {#each releases as release (release.id)}
              <option value="release:{release.id}">{$LL.testPlanRelease({ name: release.name })}</option>
            {/each}
            {#each sprints as sprint (sprint.id)}
              <option value="sprint:{sprint.id}">{$LL.testPlanSprint({ name: sprint.name })}</option>
            {/each}
          </SelectInput>
        </div>
      </div>

      <fieldset>
        <legend class={labelClass}>{$LL.testCases()} ({selected.length})</legend>
        <TextInput bind:value={search} aria-label={$LL.testSearch()} placeholder={$LL.testSearch()} />
        <ul class="mt-2 max-h-80 overflow-y-auto">
          {#each shown as testCase (testCase.id)}
            <li>
              <label class="flex items-start gap-2 py-1">
                <input type="checkbox" value={testCase.id} bind:group={selected} disabled={!canEdit} class="mt-1" />
                <span class="break-words">{testCase.title}</span>
              </label>
            </li>
          {/each}
        </ul>
      </fieldset>

      {#if canEdit}
        <div class="flex justify-end">
          <SolidButton type="submit" disabled={saving || !name.trim()} testid="test-plan-save">{$LL.save()}</SolidButton>
        </div>
      {/if}
    </form>
  {/if}

  {#if deleting}
    <DeleteConfirmation
      confirmText={$LL.testPlanDeleteConfirm()}
      confirmBtnText={$LL.delete()}
      handleDelete={remove}
      toggleDelete={() => (deleting = false)}
    />
  {/if}
</ProjectPageLayout>
