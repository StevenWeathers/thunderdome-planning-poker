<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import DiagramEditor from '../../components/diagram/DiagramEditor.svelte';
  import Modal from '../../components/global/Modal.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { downloadPng, downloadSvg } from '../../components/diagram/diagramExport';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Diagram, DiagramData, DiagramVersion } from '../../types/diagram';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
    diagramId: string;
  }

  let { xfetch, router, notifications, projectId, diagramId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);
  const diagramPath = $derived(`${projectPrefix}/diagrams/${diagramId}`);
  const AUTOSAVE_AFTER = 1000;

  let meta = $state<Partial<ProjectMeta>>({});
  let diagram = $state.raw<Diagram | null>(null);
  let name = $state('');
  let data = $state.raw<DiagramData>({ nodes: [], edges: [] });
  let status = $state<'saved' | 'unsaved' | 'saving' | 'conflict' | 'failed'>('saved');
  let revision = 0;
  let version = $state(0);
  let transparent = $state(false);
  let publishing = $state(false);
  let note = $state('');
  let history = $state.raw<DiagramVersion[] | null>(null);
  let editor = $state<ReturnType<typeof DiagramEditor>>();

  const canEdit = $derived(meta.role !== 'VIEWER' && !meta.archivedAt);

  let timer: ReturnType<typeof setTimeout> | undefined;
  // counts changes, so a save knows whether more were made while it was away
  let changes = 0;
  let saved = 0;
  let saving: Promise<boolean> | null = null;

  const json = (path: string, config?: Parameters<ApiClient>[1]) => xfetch(path, config).then(res => res.json());

  /** saves what hasn't been, one request at a time, and reports whether everything is */
  async function save(): Promise<boolean> {
    clearTimeout(timer);
    if (saving) {
      await saving;
    }
    if (saved === changes) return true;
    if (status === 'conflict' || !name.trim()) return false;

    const sending = changes;
    status = 'saving';
    saving = json(diagramPath, { method: 'PUT', body: { name, data, revision } })
      .then(result => {
        revision = result.data.revision;
        saved = sending;
        status = saved === changes ? 'saved' : 'unsaved';
        return true;
      })
      .catch(error => {
        status = error?.[1]?.status === 409 ? 'conflict' : 'failed';
        notifications.danger(status === 'conflict' ? $LL.diagramConflict() : $LL.diagramSaveError());
        return false;
      })
      .finally(() => (saving = null));

    const ok = await saving;

    return ok && saved !== changes ? save() : ok;
  }

  function changed() {
    changes++;
    if (status !== 'conflict') status = 'unsaved';
    clearTimeout(timer);
    timer = setTimeout(save, AUTOSAVE_AFTER);
  }

  async function publish() {
    if (!(await save())) return;
    json(`${diagramPath}/versions`, { body: { note, revision } })
      .then(result => {
        version = result.data;
        publishing = false;
        note = '';
        notifications.success($LL.diagramPublished({ version }));
      })
      .catch(error =>
        notifications.danger(error?.[1]?.status === 409 ? $LL.diagramPublishRefused() : $LL.diagramSaveError()),
      );
  }

  const openHistory = () =>
    json(`${diagramPath}/versions`)
      .then(result => (history = result.data))
      .catch(() => notifications.danger($LL.diagramLoadError()));

  const restore = (number: number) =>
    json(`${diagramPath}/versions/${number}`)
      .then(result => {
        editor?.replace(result.data.data);
        history = null;
      })
      .catch(() => notifications.danger($LL.diagramLoadError()));

  const png = () => downloadPng(data, name, transparent).catch(() => notifications.danger($LL.diagramExportError()));

  function load() {
    Promise.all([json(projectPrefix), json(diagramPath)])
      .then(([project, result]) => {
        meta = project.meta ?? {};
        name = result.data.name;
        data = result.data.data;
        revision = result.data.revision;
        version = result.data.version;
        changes = saved = 0;
        status = 'saved';
        diagram = result.data;
      })
      .catch(() => {
        notifications.danger($LL.diagramLoadError());
        router.route(`${appRoutes.projects}/${projectId}/diagrams`);
      });
  }

  function reload() {
    diagram = null;
    load();
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    load();
    const warn = (event: BeforeUnloadEvent) => {
      if (saved !== changes) event.preventDefault();
    };
    window.addEventListener('beforeunload', warn);

    return () => {
      window.removeEventListener('beforeunload', warn);
      // moving to another page keeps what was drawn
      void save();
    };
  });
</script>

<svelte:head>
  <title>{name} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout
  activePage="diagrams"
  {projectId}
  canManage={meta.canManage}
  disabledFeatures={meta.disabledFeatures}
  archivedAt={meta.archivedAt}
  archivedByName={meta.archivedByName}
>
  {#if diagram}
    <div class="flex h-[calc(100vh-8rem)] min-h-[32rem] flex-col gap-3 p-3 text-gray-800 dark:text-gray-200">
      <div class="flex flex-wrap items-center gap-3">
        <a class="hover:underline text-blue-600 dark:text-sky-400" href="{appRoutes.projects}/{projectId}/diagrams">
          {$LL.diagrams()}
        </a>
        <input
          class="min-w-0 flex-1 rounded border border-gray-300 bg-white p-2 text-lg font-semibold text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          aria-label={$LL.diagramName()}
          maxlength="200"
          bind:value={name}
          oninput={changed}
          readonly={!canEdit}
          data-testid="diagram-name"
        />
        <span role="status" class="text-sm text-gray-600 dark:text-gray-400" data-testid="diagram-status">
          {#if status === 'saving'}
            {$LL.diagramSaving()}
          {:else if status === 'saved'}
            {$LL.diagramSaved()}
          {:else}
            {$LL.diagramNotSaved()}
          {/if}
        </span>
        {#if status === 'conflict'}
          <HollowButton onClick={reload}>{$LL.diagramReload()}</HollowButton>
        {/if}
        <label class="flex items-center gap-1 text-sm">
          <input type="checkbox" bind:checked={transparent} />
          {$LL.diagramTransparent()}
        </label>
        <HollowButton onClick={png} testid="diagram-png">PNG</HollowButton>
        <HollowButton onClick={() => downloadSvg(data, name, transparent)} testid="diagram-svg">SVG</HollowButton>
        <HollowButton onClick={openHistory} testid="diagram-history">{$LL.diagramVersions()}</HollowButton>
        {#if canEdit}
          <SolidButton onClick={() => (publishing = true)} testid="diagram-publish">{$LL.diagramPublish()}</SolidButton>
        {/if}
      </div>
      <div class="min-h-0 flex-1">
        <DiagramEditor
          bind:this={editor}
          initial={diagram.data}
          readonly={!canEdit}
          onChange={next => {
            data = next;
            changed();
          }}
        />
      </div>
    </div>
  {/if}

  {#if publishing}
    <Modal closeModal={() => (publishing = false)} ariaLabel={$LL.diagramPublish()}>
      <form
        class="space-y-4 pt-8 text-gray-800 dark:text-gray-200"
        onsubmit={event => {
          event.preventDefault();
          void publish();
        }}
      >
        <p>{$LL.diagramPublishHint({ version: version + 1 })}</p>
        <label class="block">
          <span class="mb-1 block font-semibold">{$LL.diagramNote()}</span>
          <input
            class="w-full rounded border border-gray-300 p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
            maxlength="500"
            bind:value={note}
            data-testid="diagram-note"
          />
        </label>
        <div class="text-right">
          <SolidButton type="submit" testid="diagram-publish-confirm">{$LL.diagramPublish()}</SolidButton>
        </div>
      </form>
    </Modal>
  {/if}

  {#if history}
    <Modal closeModal={() => (history = null)} ariaLabel={$LL.diagramVersions()}>
      <div class="pt-8 text-gray-800 dark:text-gray-200">
        {#if !history.length}
          <p>{$LL.diagramUnpublished()}</p>
        {/if}
        <ul class="max-h-96 space-y-3 overflow-y-auto">
          {#each history as entry (entry.version)}
            <li class="flex items-start justify-between gap-3" data-testid="diagram-version">
              <div class="min-w-0 break-words">
                <div class="font-semibold">{$LL.diagramVersionNumber({ version: entry.version })}</div>
                {#if entry.note}<div>{entry.note}</div>{/if}
                <div class="text-sm text-gray-600 dark:text-gray-400">
                  {entry.createdBy} · {new Date(entry.createdAt).toLocaleString()}
                </div>
              </div>
              {#if canEdit}
                <HollowButton onClick={() => restore(entry.version)}>{$LL.diagramRestore()}</HollowButton>
              {/if}
            </li>
          {/each}
        </ul>
      </div>
    </Modal>
  {/if}
</ProjectPageLayout>
