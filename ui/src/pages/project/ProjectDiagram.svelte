<script lang="ts">
  import { withImages } from '../../components/diagram/diagramImages';
  import { projectImageUploader } from '../../components/workitem/uploadImage';
  import DiagramSqlImport from '../../components/diagram/DiagramSqlImport.svelte';
  import DiagramSaveTemplate from '../../components/diagram/DiagramSaveTemplate.svelte';
  import DiagramSqlExport from '../../components/diagram/DiagramSqlExport.svelte';
  import DiagramMermaidImport from '../../components/diagram/DiagramMermaidImport.svelte';
  import { onMount, tick } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import DiagramEditor from '../../components/diagram/DiagramEditor.svelte';
  import DiagramDetails from '../../components/diagram/DiagramDetails.svelte';
  import DiagramTransfer from '../../components/diagram/DiagramTransfer.svelte';
  import DiagramHistory from '../../components/diagram/DiagramHistory.svelte';
  import DiagramComments from '../../components/diagram/DiagramComments.svelte';
  import DiagramSignOff from '../../components/diagram/DiagramSignOff.svelte';
  import WikiApprovalBadge from '../../components/wiki/WikiApprovalBadge.svelte';
  import DiagramActions from '../../components/diagram/DiagramActions.svelte';
  import DiagramShare from '../../components/diagram/DiagramShare.svelte';
  import DiagramCompare from '../../components/diagram/DiagramCompare.svelte';
  import DiagramLabelChip from '../../components/diagram/DiagramLabelChip.svelte';
  import DiagramLinkSection from '../../components/diagram/DiagramLinkSection.svelte';
  import FavoriteButton from '../../components/global/FavoriteButton.svelte';
  import { openDiagramLive } from '../../components/diagram/diagramLive';
  import type { Collaborator } from '../../components/diagram/diagramPresence';
  import Modal from '../../components/global/Modal.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { downloadJson, downloadPng, downloadSvg } from '../../components/diagram/diagramExport';
  import { printDiagram } from '../../components/diagram/diagramPrint';
  import { MessageSquare } from '@lucide/svelte';
  import { diagramToken } from '../../components/wiki/diagramBlock';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Diagram, DiagramComment, DiagramData, DiagramLabel, DiagramVersion } from '../../types/diagram';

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
  const NAME_AFTER = 500;

  let meta = $state<Partial<ProjectMeta>>({});
  let diagram = $state.raw<Diagram | null>(null);
  let name = $state('');
  let data = $state.raw<DiagramData>({ nodes: [], edges: [] });
  let saved = $state(true);
  let connected = $state(false);
  let others = $state.raw<Collaborator[]>([]);
  let full = $state(false);
  let version = $state(0);
  let about = $state.raw<{ description: string; labels: DiagramLabel[] }>({ description: '', labels: [] });
  let showDetails = $state(false);
  let sharing = $state(false);
  let showChanges = $state(false);
  let transfer = $state.raw<{ mode: 'clone' | 'move'; version?: number } | null>(null);
  // set once this tab moves the diagram, whose closing of the connection is then expected
  let movingAway = false;
  let transparent = $state(false);
  let publishing = $state(false);
  let note = $state('');
  let history = $state.raw<DiagramVersion[] | null>(null);
  // the version whose sign-off is shown
  let signing = $state<number | null>(null);
  let comparing = $state.raw<{ versions: DiagramVersion[]; version: number } | null>(null);
  let following = $state<string | null>(null);
  let watching = $state(false);
  let comments = $state.raw<DiagramComment[]>([]);
  let showComments = $state(false);
  let selectedIds = $state.raw<string[]>([]);
  // the project's diagrams, read only once a link to one is shown or being chosen
  let diagrams = $state.raw<{ id: string; name: string }[] | null>(null);
  // the diagrams followed to reach this one, the first first
  let trail = $state.raw<string[]>([]);
  const TRAIL_MAX = 10;
  let reading: Promise<{ id: string; name: string }[]> | null = null;
  const lookedFor = new Set<string>();

  const linked = $derived(data.nodes.flatMap(node => (node.link?.type === 'diagram' ? [node.link.id] : [])));
  const known = $derived(diagrams ? new Set(diagrams.map(d => d.id)) : undefined);

  function loadDiagrams() {
    reading ??= json(`${projectPrefix}/diagrams`)
      .then(result => (diagrams = (result.data ?? []).map((d: Diagram) => ({ id: d.id, name: d.name }))))
      .finally(() => (reading = null)) as Promise<{ id: string; name: string }[]>;

    return reading;
  }

  // read for what is linked or came before, and again for one not in what was read, which may be new since
  $effect(() => {
    const missing = [...linked, ...trail].filter(id => !known?.has(id) && !lookedFor.has(id));
    if (!missing.length) return;
    missing.forEach(id => lookedFor.add(id));
    loadDiagrams().catch(() => {});
  });

  const trailHref = (id: string, before: string[]) =>
    `${appRoutes.projects}/${projectId}/diagrams/${id}` + (before.length ? `?from=${before.join(',')}` : '');

  /** follows a shape's link, remembering the way back */
  async function openLinked(id: string) {
    const all = await loadDiagrams().catch(() => null);
    if (all && !all.some(d => d.id === id)) {
      const name = data.nodes.find(node => node.link?.id === id)?.link!.label ?? '';
      notifications.danger($LL.diagramLinkedUnavailable({ name }));
      return;
    }
    if (canEdit && !(await settled())) {
      notifications.danger($LL.diagramSaveError());
      return;
    }
    // going back round to one already passed cuts the way there
    const path = [...trail, diagramId];
    const at = path.indexOf(id);
    router.route(trailHref(id, (at < 0 ? path : path.slice(0, at)).slice(-TRAIL_MAX)));
  }

  const openThreads = $derived(comments.filter(comment => !comment.parent_id && !comment.resolvedAt));
  // how many open threads each shape or connector has
  const commented = $derived(
    openThreads.reduce(
      (counts, { targetId }) => (targetId ? counts.set(targetId, (counts.get(targetId) ?? 0) + 1) : counts),
      new Map<string, number>(),
    ),
  );

  const readComments = () =>
    json(`${diagramPath}/comments`)
      .then(result => (comments = result.data ?? []))
      .catch(() => notifications.danger($LL.commentsError()));
  let editor = $state<ReturnType<typeof DiagramEditor>>();

  const canEdit = $derived(meta.role !== 'VIEWER' && !meta.archivedAt);
  const isAdmin = $derived(meta.role === 'ADMIN' || validateUserIsAdmin($user));

  let live: ReturnType<typeof openDiagramLive> | undefined;
  let nameTimer: ReturnType<typeof setTimeout> | undefined;
  let naming = false;

  const json = (path: string, config?: Parameters<ApiClient>[1]) => xfetch(path, config).then(res => res.json());

  function sendName() {
    clearTimeout(nameTimer);
    if (!naming) return;
    naming = false;
    if (name.trim()) live?.commit([{ op: 'name', name: name.trim() }]);
  }

  function renamed() {
    naming = true;
    clearTimeout(nameTimer);
    nameTimer = setTimeout(sendName, NAME_AFTER);
  }

  /** waits for what was changed here to be saved, which publishing is of */
  async function settled() {
    sendName();
    for (let i = 0; i < 50 && live && !live.session.saved; i++) {
      await new Promise(resolve => setTimeout(resolve, 100));
    }

    return !!live?.session.saved;
  }

  let addingSql = $state(false);
  let addingMermaid = $state(false);
  let exportingSql = $state(false);
  let savingTemplate = $state(false);
  const tables = $derived(data.nodes.filter(node => node.type === 'table'));
  const uploadImage = $derived(projectImageUploader(xfetch, notifications, projectPrefix));

  async function arrange(ids: string[]) {
    if (!(await settled())) {
      notifications.danger($LL.diagramSaveError());
      return;
    }
    try {
      const { ops } = (await (await xfetch(`${diagramPath}/arrange`, { body: { ids } })).json()).data;
      if (!ops.length) {
        notifications.success($LL.diagramTidyNothing());
        return;
      }
      editor?.apply(ops);
      if (!ids.length) {
        await tick();
        editor?.fitView();
      }
    } catch {
      notifications.danger($LL.diagramTidyError());
    }
  }

  async function publish() {
    if (!(await settled())) {
      notifications.danger($LL.diagramSaveError());
      return;
    }
    json(`${diagramPath}/versions`, { body: { note, revision: live!.session.revision } })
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

  // the server draws it, so that it is a change of its own in the history, and tells everyone to read it again
  async function restore(number: number) {
    if (!(await settled())) {
      notifications.danger($LL.diagramSaveError());
      return;
    }
    xfetch(`${diagramPath}/versions/${number}/restore`, { method: 'POST' })
      .then(() => (history = null))
      .catch(() => notifications.danger($LL.diagramSaveError()));
  }

  function compare(number: number) {
    comparing = { versions: history!, version: number };
    history = null;
  }

  const toggleWatch = () =>
    xfetch(`${diagramPath}/watch`, { method: watching ? 'DELETE' : 'PUT' })
      .then(() => (watching = !watching))
      .catch(() => notifications.danger($LL.diagramSaveError()));

  // what was changed here is saved first, so that it is in what is listed
  const openChanges = () => settled().then(() => (showChanges = true));

  const copyBlock = (number: number) =>
    navigator.clipboard
      .writeText(diagramToken({ diagramId, version: number }))
      .then(() => notifications.success($LL.diagramCopied()))
      .catch(() => notifications.danger($LL.diagramCopyError()));

  function download(format: 'PNG' | 'SVG' | 'PDF' | 'JSON') {
    if (format === 'JSON') {
      downloadJson(data, name, about.description, projectPrefix).catch(() => notifications.danger($LL.diagramExportError()));
    } else {
      // the pictures are put into the drawing, as what it becomes can't fetch them
      withImages(projectPrefix, data)
        .then(drawn => {
          if (format === 'PNG') return downloadPng(drawn, name, transparent);
          if (format === 'SVG') return downloadSvg(drawn, name, transparent);
          return printDiagram(drawn, name);
        })
        .catch(() => notifications.danger($LL.diagramExportError()));
    }
  }

  // a diagram no longer here may have been moved, and is followed by those who can open where it went
  async function gone() {
    if (movingAway || left) return;
    try {
      const where = (await json(`/api/diagrams/${diagramId}/location`)).data;
      if (where.projectId !== projectId) {
        notifications.success($LL.diagramMoved());
        router.route(`${appRoutes.projects}/${where.projectId}/diagrams/${diagramId}`);
        return;
      }
    } catch {
      // it was deleted, or is somewhere this person can't open
    }
    notifications.danger($LL.diagramLoadError());
    router.route(`${appRoutes.projects}/${projectId}/diagrams`);
  }

  // what was changed here is saved first, so that it is in the copy, or goes with the move
  async function openTransfer(mode: 'clone' | 'move', number?: number) {
    if (!(await settled())) {
      notifications.danger($LL.diagramSaveError());
      return;
    }
    history = null;
    transfer = { mode, version: number };
  }

  function transferred(where: { projectId: string; diagramId: string }) {
    movingAway = transfer?.mode === 'move';
    if (movingAway) notifications.success($LL.diagramMoved());
    transfer = null;
    router.route(`${appRoutes.projects}/${where.projectId}/diagrams/${where.diagramId}`);
  }

  const describe = (found: Diagram) => (about = { description: found.description ?? '', labels: found.labels ?? [] });
  const read = () =>
    json(diagramPath).then(result => {
      describe(result.data);
      return result.data as Diagram;
    });

  let left = false;

  function load() {
    Promise.all([json(projectPrefix), read()])
      .then(async ([project, result]) => {
        if (left) return;
        meta = project.meta ?? {};
        name = result.name;
        data = result.data;
        version = result.version;
        describe(result);
        diagram = result;
        json(`${diagramPath}/watch`)
          .then(found => (watching = !!found.data?.watching))
          .catch(() => {});
        live = openDiagramLive(projectId, diagramId, result, {
          read,
          changed: (state, isSaved) => {
            data = state.data;
            saved = isSaved;
            if (!naming) name = state.name;
          },
          connection: is => (connected = is),
          others: list => (others = list),
          laser: (trail, color, points) => editor?.showLaser(trail, color, points),
          refused: () => notifications.danger($LL.diagramSaveError()),
          gone,
          comments: () => void readComments(),
        });
        void readComments();
        await tick();
        editor?.fitView();
        // a search of the list opens on what it matched
        const show = new URLSearchParams(window.location.search).get('show');
        if (show) {
          // twice: after the editor has fitted itself, then again once the properties panel has taken its room
          for (let i = 0; i < 2; i++) {
            await new Promise(requestAnimationFrame);
            editor?.choose(show, 1);
          }
        }
      })
      .catch(gone);
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    const query = new URLSearchParams(window.location.search);
    showComments = query.has('comments');
    // a notification of a sign-off opens its version
    const signOff = Number(query.get('signoff'));
    if (signOff > 0) {
      signing = signOff;
      void openHistory();
    }
    trail = (query.get('from') ?? '')
      .split(',')
      .filter(id => /^[0-9a-f-]{36}$/i.test(id) && id !== diagramId)
      .slice(-TRAIL_MAX);
    load();
    const warn = (event: BeforeUnloadEvent) => {
      if (live && !live.session.saved) event.preventDefault();
    };
    window.addEventListener('beforeunload', warn);

    return () => {
      left = true;
      window.removeEventListener('beforeunload', warn);
      sendName();
      live?.close();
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
    <!-- full screen is level with the header, so later in the page is over it, as dialogs are over both -->
    <div
      class="flex flex-col gap-3 p-3 text-gray-800 dark:text-gray-200 {full
        ? 'fixed inset-0 z-50 bg-slate-100 dark:bg-gray-900'
        : 'h-[calc(100vh-8rem)] min-h-[32rem]'}"
      data-testid="diagram-workspace"
    >
      <nav aria-label={$LL.diagramTrail()} data-testid="diagram-trail">
        <ol class="flex flex-wrap items-center gap-1 text-sm">
          <li>
            <a class="text-blue-600 hover:underline dark:text-sky-400" href="{appRoutes.projects}/{projectId}/diagrams">
              {$LL.diagrams()}
            </a>
          </li>
          <!-- after the list of them, the diagrams drilled down through to get here -->
          {#if trail.length && diagrams}
            {#each trail as id, i (id)}
              {@const passed = diagrams.find(d => d.id === id)}
              {#if passed}
                <li class="flex min-w-0 items-center gap-1">
                  <span aria-hidden="true" class="text-gray-400 rtl:-scale-x-100">›</span>
                  <a
                    class="max-w-48 truncate text-blue-600 hover:underline dark:text-sky-400"
                    href={trailHref(id, trail.slice(0, i))}
                  >
                    {passed.name}
                  </a>
                </li>
              {/if}
            {/each}
            <li class="flex min-w-0 items-center gap-1" aria-current="page">
              <span aria-hidden="true" class="text-gray-400 rtl:-scale-x-100">›</span>
              <span class="max-w-48 truncate font-semibold">{name}</span>
            </li>
          {/if}
        </ol>
      </nav>
      <div class="flex flex-wrap items-center gap-3">
        <input
          class="min-w-[10rem] flex-1 rounded border border-gray-300 bg-white p-2 text-lg font-semibold text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          aria-label={$LL.diagramName()}
          maxlength="200"
          bind:value={name}
          oninput={renamed}
          onblur={sendName}
          readonly={!canEdit}
          data-testid="diagram-name"
        />
        <FavoriteButton
          {xfetch}
          {notifications}
          url="{diagramPath}/favorite"
          addLabel={$LL.projectFavoriteAdd({ name })}
          removeLabel={$LL.projectFavoriteRemove({ name })}
          errorMessage={$LL.projectFavoriteError()}
          testid="diagram-favorite"
        />
        <span role="status" class="text-sm text-gray-600 dark:text-gray-400" data-testid="diagram-status">
          {#if !connected}
            {$LL.diagramReconnecting()}
          {:else if saved}
            {$LL.diagramSaved()}
          {:else}
            {$LL.diagramSaving()}
          {/if}
        </span>
        {#if others.length}
          <ul class="flex items-center gap-1" aria-label={$LL.diagramAlsoHere()} data-testid="diagram-others">
            {#each others as other (other.id)}
              {@const followed = following === other.id}
              {@const label = followed
                ? $LL.diagramStopFollowingName({ name: other.name })
                : $LL.diagramFollow({ name: other.name })}
              <li>
                <button
                  type="button"
                  class="flex h-7 w-7 items-center justify-center rounded-full text-xs font-bold text-white ring-offset-2 hover:ring-2 dark:ring-offset-gray-900"
                  class:ring-2={followed}
                  style:background-color={other.color}
                  title={label}
                  aria-label={label}
                  aria-pressed={followed}
                  onclick={() => (following = followed ? null : other.id)}
                  data-testid="diagram-follow"
                >
                  {other.name.slice(0, 2).toUpperCase()}
                </button>
              </li>
            {/each}
          </ul>
        {/if}
        <button
          type="button"
          class="flex items-center gap-1 rounded-lg p-1.5 hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-blue-500 dark:hover:bg-gray-700 {showComments
            ? 'bg-gray-100 text-blue-600 dark:bg-gray-700 dark:text-sky-400'
            : 'text-gray-500 dark:text-gray-400'}"
          aria-label={openThreads.length ? `${$LL.comments()} (${openThreads.length})` : $LL.comments()}
          aria-pressed={showComments}
          title={$LL.comments()}
          onclick={() => (showComments = !showComments)}
          data-testid="diagram-comments"
        >
          <MessageSquare class="h-5 w-5" aria-hidden="true" />
          {#if openThreads.length}<span class="text-sm font-semibold">{openThreads.length}</span>{/if}
        </button>
        <DiagramActions
          {canEdit}
          {isAdmin}
          {watching}
          {transparent}
          onPublish={() => (publishing = true)}
          onWatch={toggleWatch}
          onVersions={openHistory}
          onHistory={openChanges}
          onDetails={() => (showDetails = true)}
          onClone={() => openTransfer('clone')}
          onMove={() => openTransfer('move')}
          onTransparent={() => (transparent = !transparent)}
          onSql={() => (addingSql = true)}
          onMermaid={() => (addingMermaid = true)}
          onShare={isAdmin && !meta.archivedAt && AppConfig.FeatureDiagramPublicLinks
            ? () => (sharing = true)
            : undefined}
          onSaveTemplate={isAdmin && !meta.archivedAt ? () => (savingTemplate = true) : undefined}
          onSqlExport={tables.length ? () => (exportingSql = true) : undefined}
          onExport={download}
        />
      </div>
      {#if about.description || about.labels.length}
        <div class="flex min-w-0 items-center gap-2" data-testid="diagram-about">
          {#each about.labels as label (label.id)}
            <DiagramLabelChip {label} />
          {/each}
          <p class="min-w-0 truncate text-sm text-gray-600 dark:text-gray-400" title={about.description} dir="auto">
            {about.description}
          </p>
        </div>
      {/if}
      <div class="flex min-h-0 flex-1 gap-3">
        <div class="min-h-0 min-w-0 flex-1">
        <DiagramEditor
          bind:this={editor}
          {data}
          {others}
          readonly={!canEdit}
          onOps={ops => live?.commit(ops)}
          origin={{ projectId, diagramId }}
          onPasteRefused={() => notifications.danger($LL.diagramPasteTooLarge())}
          onArrange={canEdit ? arrange : undefined}
          onImage={canEdit && uploadImage ? async file => (await uploadImage(file)).split('/').pop()! : undefined}
          onImagesOff={() => notifications.danger($LL.diagramImagesOff())}
          onPointer={state => live?.pointer(state)}
          onLaser={(trail, points) => live?.laser(trail, points)}
          {following}
          onUnfollow={() => (following = null)}
          diagrams={known}
          onOpenDiagram={openLinked}
          {commented}
          onComment={() => (showComments = true)}
          onSelect={ids => (selectedIds = ids)}
          hideProperties={showComments}
          {full}
          onFull={next => (full = next)}
        >
          {#snippet linkSection(link, change)}
            <DiagramLinkSection
              {xfetch}
              {projectId}
              {link}
              onChange={change}
              {diagramId}
              {diagrams}
              {loadDiagrams}
              onOpenDiagram={openLinked}
            />
          {/snippet}
        </DiagramEditor>
        </div>
        {#if showComments}
          <DiagramComments
            {xfetch}
            {notifications}
            {projectId}
            {diagramPath}
            {data}
            {comments}
            subject={selectedIds.length === 1 ? selectedIds[0] : null}
            readOnly={!canEdit}
            {isAdmin}
            onChanged={readComments}
            onShow={id => editor?.choose(id)}
            onClose={() => (showComments = false)}
          />
        {/if}
      </div>
    </div>
  {/if}

  {#if showDetails}
    <DiagramDetails
      {xfetch}
      {notifications}
      {projectPrefix}
      {diagramId}
      description={about.description}
      labels={about.labels}
      readOnly={!canEdit}
      onSaved={(description, labels) => {
        about = { description, labels };
        showDetails = false;
      }}
      onClose={() => (showDetails = false)}
    />
  {/if}

  {#if sharing}
    <DiagramShare {xfetch} {notifications} {diagramPath} onClose={() => (sharing = false)} />
  {/if}

  {#if transfer}
    <DiagramTransfer
      {xfetch}
      {notifications}
      {projectId}
      diagram={{ id: diagramId, name }}
      mode={transfer.mode}
      version={transfer.version}
      onDone={transferred}
      onClose={() => (transfer = null)}
    />
  {/if}

  {#if showChanges}
    <DiagramHistory
      {xfetch}
      {notifications}
      {diagramPath}
      canRestore={canEdit}
      onRestored={() => (showChanges = false)}
      onClose={() => (showChanges = false)}
    />
  {/if}

  {#if comparing}
    <DiagramCompare
      {xfetch}
      {notifications}
      {diagramPath}
      current={{ name, data }}
      versions={comparing.versions}
      version={comparing.version}
      onClose={() => (comparing = null)}
    />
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
            <li class="flex flex-wrap items-start justify-between gap-3" data-testid="diagram-version">
              <div class="min-w-0 flex-1 break-words">
                <div class="flex flex-wrap items-center gap-2 font-semibold">
                  {$LL.diagramVersionNumber({ version: entry.version })}
                  <WikiApprovalBadge status={entry.approval ?? ''} />
                </div>
                {#if entry.note}<div>{entry.note}</div>{/if}
                <div class="text-sm text-gray-600 dark:text-gray-400">
                  {entry.createdBy} · {new Date(entry.createdAt).toLocaleString()}
                </div>
              </div>
              <div class="flex flex-wrap justify-end gap-2">
                <HollowButton
                  onClick={() => (signing = signing === entry.version ? null : entry.version)}
                  testid="diagram-version-signoff"
                >
                  {$LL.wikiApproval()}
                </HollowButton>
                <HollowButton onClick={() => compare(entry.version)} testid="diagram-version-compare">
                  {$LL.diagramCompare()}
                </HollowButton>
                {#if AppConfig.FeatureWiki}
                  <HollowButton onClick={() => copyBlock(entry.version)} testid="diagram-copy-block">
                    {$LL.diagramCopyWiki()}
                  </HollowButton>
                {/if}
                {#if canEdit}
                  <HollowButton onClick={() => restore(entry.version)}>{$LL.diagramRestore()}</HollowButton>
                  <HollowButton onClick={() => openTransfer('clone', entry.version)} testid="diagram-version-clone">
                    {$LL.diagramClone()}
                  </HollowButton>
                {/if}
              </div>
              {#if signing === entry.version}
                <div class="w-full">
                  <DiagramSignOff
                    {xfetch}
                    {notifications}
                    {projectId}
                    path="{diagramPath}/versions/{entry.version}"
                    userId={$user.id}
                    canAsk={canEdit}
                    {isAdmin}
                    onChange={openHistory}
                  />
                </div>
              {/if}
            </li>
          {/each}
        </ul>
      </div>
    </Modal>
  {/if}
</ProjectPageLayout>

{#if addingMermaid}
  <DiagramMermaidImport
    {xfetch}
    {notifications}
    {projectId}
    into={{ diagramId, save: settled, apply: ops => editor?.apply(ops) }}
    onClose={() => (addingMermaid = false)}
  />
{/if}

{#if savingTemplate}
  <DiagramSaveTemplate
    {xfetch}
    {notifications}
    {projectId}
    {diagramId}
    diagramName={name}
    save={settled}
    onClose={() => (savingTemplate = false)}
  />
{/if}

{#if exportingSql}
  <DiagramSqlExport
    {xfetch}
    {notifications}
    {projectId}
    {diagramId}
    {name}
    {tables}
    selected={selectedIds}
    save={settled}
    onClose={() => (exportingSql = false)}
  />
{/if}

{#if addingSql}
  <DiagramSqlImport
    {xfetch}
    {notifications}
    {projectId}
    into={{ diagramId, save: settled, apply: ops => editor?.apply(ops) }}
    onClose={() => (addingSql = false)}
  />
{/if}
