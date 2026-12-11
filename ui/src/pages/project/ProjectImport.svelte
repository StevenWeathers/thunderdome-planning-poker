<script lang="ts">
  import { onDestroy, onMount } from 'svelte';

  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import LL from '../../i18n/i18n-svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import ImportStart from '../../components/project/import/ImportStart.svelte';
  import ImportMapping from '../../components/project/import/ImportMapping.svelte';
  import ImportProgress from '../../components/project/import/ImportProgress.svelte';
  import ImportReport from '../../components/project/import/ImportReport.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import { importErrorMessage } from '../../components/project/import/importErrors';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ProjectMeta } from '../../types/project';
  import type { ProjectImport } from '../../types/projectimport';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  /** how often an import that is going is looked at */
  const pollMs = 2000;

  let { xfetch, router, notifications, projectId }: Props = $props();

  let project = $state<any>(null);
  let meta = $state<Partial<ProjectMeta>>({});
  // the import the project is busy with, or the latest that ended
  let current = $state<ProjectImport | null>(null);
  // a person who has seen how the last one ended may start another
  let starting = $state(false);
  let timer: ReturnType<typeof setInterval> | undefined;

  // what an owner that isn't subscribed has to say about it is said before anything is offered. An import under way
  // can still be looked at and cancelled.
  const subscribed = $derived(meta.paid !== false);
  const going = $derived(current?.state === 'scanning' || current?.state === 'running');
  const ended = $derived(current !== null && ['done', 'failed', 'cancelled'].includes(current.state));
  const base = $derived(`/api/projects/${projectId}/imports`);

  const fail = async (error: unknown) => notifications.danger(await importErrorMessage(error, $LL));

  function getProject() {
    xfetch(`/api/projects/${projectId}`)
      .then(res => res.json())
      .then(result => {
        if (!result.meta?.canManage) {
          router.route(`${appRoutes.projects}/${projectId}`);
          return;
        }
        meta = result.meta;
        project = result.data;
        loadCurrent();
      })
      .catch(() => notifications.danger($LL.projectGetError()));
  }

  function loadCurrent() {
    xfetch(`${base}/current`)
      .then(res => res.json())
      .then(result => (current = result.data?.id ? (result.data as ProjectImport) : null))
      .catch(fail);
  }

  function refresh() {
    if (!current?.id) {
      return;
    }
    xfetch(`${base}/${current.id}`)
      .then(res => res.json())
      .then(result => (current = result.data as ProjectImport))
      .catch(fail);
  }

  function cancel() {
    if (!current?.id) {
      return;
    }
    xfetch(`${base}/${current.id}`, { method: 'DELETE' })
      .then(() => refresh())
      .catch(fail);
  }

  function started(next: ProjectImport) {
    current = next;
    starting = false;
  }

  // an import that is going is looked at until it is ready for a person, or has ended
  $effect(() => {
    clearInterval(timer);
    if (going) {
      timer = setInterval(refresh, pollMs);
    }
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    getProject();
  });

  onDestroy(() => clearInterval(timer));
</script>

<svelte:head>
  <title>{$LL.projectImportTitle()} {project?.name ?? ''} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="settings" {projectId} canManage={meta.canManage} disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}>
  {#if project}
    <div class="max-w-3xl">
      <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white break-words">
        {$LL.projectImportTitle()}: {project.name}
      </h1>

      <div class="space-y-6">
        {#if !subscribed}
          <div data-testid="import-subscribe">
            <FeatureSubscribeBanner salesPitch={$LL.projectImportSubscribe()} />
          </div>
        {/if}

        {#if ended && !starting}
          <ImportReport
            projectImport={current!}
            {projectId}
            canStart={subscribed}
            onagain={() => (starting = true)}
          />
        {/if}

        {#if going}
          <div class="rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6">
            <ImportProgress projectImport={current!} oncancel={cancel} />
          </div>
        {:else if current?.state === 'ready'}
          <div class="rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6">
            {#key current.id}
              <ImportMapping
                {projectId}
                projectImport={current}
                canRun={subscribed}
                onrun={refresh}
                oncancel={cancel}
                {xfetch}
                {notifications}
              />
            {/key}
          </div>
        {:else if subscribed && (current === null || starting)}
          <div class="rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6">
            <ImportStart {projectId} onstarted={started} {xfetch} {notifications} />
          </div>
        {/if}
      </div>
    </div>
  {/if}
</ProjectPageLayout>
