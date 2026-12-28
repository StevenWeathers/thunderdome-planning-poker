<script lang="ts">
  // one sketchboard, saved as it is drawn on and worked on by everyone who has it open
  import { onMount } from 'svelte';
  import SketchboardEditor from './SketchboardEditor.svelte';
  import UsedIn from '../session/UsedIn.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SketchboardSaveTemplate from './SketchboardSaveTemplate.svelte';
  import SketchboardShare from './SketchboardShare.svelte';
  import SketchboardHistory from './SketchboardHistory.svelte';
  import SketchboardVersions from './SketchboardVersions.svelte';
  import SketchboardComments from './SketchboardComments.svelte';
  import { elementKindName } from './sketchNames';
  import { Download, Eye, EyeOff, FileClock, History, LayoutTemplate, MessageSquare, Share2, Upload } from '@lucide/svelte';
  import ActionsMenu from '../global/ActionsMenu.svelte';
  import FavoriteButton from '../global/FavoriteButton.svelte';
  import type { SketchElement } from './sketchModel';
  import { createSaver, type SaveState } from './sketchSync';
  import PresenceAvatars from '../global/PresenceAvatars.svelte';
  import { openSketchLive, type Collaborator, type SketchLive } from './sketchLive';
  import type { SketchChange } from './sketchMerge';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { guardLeaving } from '../../leaveGuard';
  import { projectImageUploader } from '../workitem/uploadImage';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CanvasColor, Sketchboard, SketchboardComment } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the sketchboard */
    apiPrefix: string;
    sketchboardId: string;
    readOnly?: boolean;
    onLoaded?: (sketchboard: Sketchboard) => void;
    /** opens the connection to the others with the board open */
    connect?: typeof openSketchLive;
    /** admins the owner, and so may save the board as a template */
    canManage?: boolean;
  }

  let {
    xfetch,
    notifications,
    apiPrefix,
    sketchboardId,
    readOnly = false,
    onLoaded,
    connect = openSketchLive,
    canManage = false,
  }: Props = $props();

  // whether the owner takes new templates, which may need a subscription
  let canSaveTemplate = $state(false);
  let savingTemplate = $state(false);
  let sharing = $state(false);
  let showing = $state<'history' | 'versions'>();
  // the version a notification of a sign-off names
  let signOff = $state(0);
  let comments = $state.raw<SketchboardComment[]>([]);
  let commenting = $state(false);
  let watching = $state(false);
  let chosen = $state.raw<string[]>([]);
  let drawnNow = $state.raw<SketchElement[]>([]);
  let asked = 0;

  // the open threads about each element
  const marks = $derived.by(() => {
    const counts = new Map<string, number>();
    const roots = new Map(comments.filter(c => !c.parent_id && !c.resolvedAt && c.targetId).map(c => [c.id, c.targetId]));
    for (const comment of comments) {
      const target = roots.get(comment.parent_id || comment.id);
      if (target) counts.set(target, (counts.get(target) ?? 0) + 1);
    }

    return [...counts].map(([id, count]) => {
      const type = drawnNow.find(el => el.id === id)?.type ?? '';
      return { id, count, label: $LL.sketchCommentsOn({ count, name: elementKindName($LL, type) }) };
    });
  });

  const openThreads = $derived(comments.filter(c => !c.parent_id && !c.resolvedAt).length);

  // what can be done with the board besides drawing and talking about it, as with a diagram
  const actions = $derived([
    {
      label: watching ? $LL.diagramUnwatch() : $LL.sketchWatch(),
      icon: watching ? EyeOff : Eye,
      onclick: toggleWatch,
      testId: 'sketchboard-watch',
    },
    { label: $LL.sketchVersions(), icon: FileClock, onclick: () => (showing = 'versions'), testId: 'sketchboard-versions' },
    { label: $LL.sketchHistory(), icon: History, onclick: openHistory, testId: 'sketchboard-history' },
    ...(canManage && AppConfig.FeatureSketchboardPublicLinks
      ? [
          {
            label: $LL.diagramShare(),
            icon: Share2,
            onclick: () => (sharing = true),
            testId: 'sketchboard-share',
          },
        ]
      : []),
    ...(canSaveTemplate
      ? [
          {
            label: $LL.sketchSaveTemplate(),
            icon: LayoutTemplate,
            onclick: () => (savingTemplate = true),
            testId: 'sketchboard-save-template',
          },
        ]
      : []),
    { label: $LL.sketchExport(), icon: Download, onclick: () => editor?.openExport(), testId: 'sketchboard-export' },
    ...(readOnly
      ? []
      : [{ label: $LL.sketchImport(), icon: Upload, onclick: () => editor?.openImport(), testId: 'sketchboard-import' }]),
  ]);

  async function openHistory() {
    // so that the last of what was drawn is in it
    await saver?.flush();
    showing = 'history';
  }

  function loadComments() {
    const ticket = ++asked;
    xfetch(`${path}/comments`)
      .then(res => res.json())
      .then(result => ticket === asked && Array.isArray(result.data) && (comments = result.data))
      .catch(() => {});
  }

  function toggleWatch() {
    const next = !watching;
    watching = next;
    xfetch(`${path}/watch`, { method: 'PUT', body: { watching: next } }).catch(() => {
      watching = !next;
      notifications.danger($LL.sketchWatchError());
    });
  }

  const path = $derived(`${apiPrefix}/sketchboards/${sketchboardId}`);

  // pictures are added only where the instance takes them
  const images = $derived.by(() => {
    const upload = readOnly ? undefined : projectImageUploader(xfetch, notifications, path);
    return {
      base: `${AppConfig.PathPrefix}${path}/images/`,
      // the address of the upload, of which the ID is the end
      upload: upload && (async (file: File) => (await upload(file)).split('/').at(-1)!),
    };
  });

  let sketchboard = $state.raw<Sketchboard>();
  let editor = $state<ReturnType<typeof SketchboardEditor>>();
  let others = $state.raw<Collaborator[]>([]);
  let following = $state<string>();
  let saveState = $state<SaveState>('saved');
  let offline = $state(false);
  let background = $state<CanvasColor>('');
  let gone = $state(false);
  let leaving = $state.raw<() => void>();
  let saver: ReturnType<typeof createSaver> | undefined;
  let live: SketchLive | undefined;
  // the last save all of whose predecessors have been taken in, and those heard of ahead of it
  let revision = 0;
  let ahead = new Set<number>();
  let gap: ReturnType<typeof setTimeout> | undefined;
  let reading: Promise<void> | undefined;
  let holding: string[] = [];
  let closed = false;

  const read = (query = '') =>
    xfetch(`${path}${query}`)
      .then(res => res.json())
      .then(result => result.data as Sketchboard);

  function heard(latest: number) {
    if (latest <= revision) return;
    ahead.add(latest);
    while (ahead.delete(revision + 1)) revision++;
    clearTimeout(gap);
    // one that doesn't arrive is made up for by reading the board
    if (ahead.size) gap = setTimeout(resync, 1500);
  }

  function absorb(change: SketchChange) {
    if (!saver) return [];
    const { conflicts, ...news } = saver.absorb(change);
    editor?.receive(news);
    return conflicts;
  }

  /** reads the board again, for what was missed or where two people changed one thing */
  function resync() {
    reading ??= (async () => {
      for (let tries = 0; tries < 3 && saver && !closed; tries++) {
        await saver.flush();
        const found = await read();
        // more was saved while this was on its way
        if (found.revision < revision) continue;
        const server = found.elements ?? [];
        const ids = new Set(server.map(el => el.id));
        absorb({ upsert: server, remove: saver.known().filter(id => !ids.has(id)) });
        background = found.background ?? '';
        revision = found.revision;
        ahead = new Set([...ahead].filter(n => n > revision));
        return;
      }
    })()
      .catch(error => {
        if (error?.[1]?.status === 404) gone = true;
      })
      .finally(() => (reading = undefined));
    return reading;
  }

  function join() {
    live = connect(path, {
      connected: () => {
        offline = false;
        // some may have been made while away
        loadComments();
        // a little of the board says whether anything was missed, without reading all of it
        read('?preview=true')
          .then(found => {
            if (found.revision !== revision) void resync();
          })
          .catch(() => {});
        if (saver?.pending()) void saver.flush();
      },
      disconnected: () => (offline = true),
      laser: (trail, color, points) => editor?.pointed(trail, color, points),
      changes: message => {
        if (message.background !== undefined) background = message.background;
        const conflicts = message.clientId === live?.id ? [] : absorb(message);
        heard(message.revision);
        if (conflicts.length) void resync();
      },
      others: found => (others = found),
      denied: ids => editor?.denied(ids),
      gone: () => (gone = true),
      commented: loadComments,
    });
  }

  function changing(ids: string[]) {
    const added = ids.filter(id => !holding.includes(id));
    const done = holding.filter(id => !ids.includes(id));
    holding = ids;
    if (added.length) live?.claim(added);
    // others may have them once what was done to them is saved
    if (done.length) void saver?.flush().then(() => live?.release(done.filter(id => !holding.includes(id))));
  }

  function recolor(color: CanvasColor) {
    const before = background;
    background = color;
    xfetch(`${path}/background`, { method: 'PUT', body: { background: color, clientId: live?.id } })
      .then(res => res.json())
      .then(result => heard(result.data.revision))
      .catch(() => {
        background = before;
        notifications.danger($LL.sketchboardSaveError());
      });
  }

  function load() {
    read()
      .then(found => {
        if (closed) return;
        revision = found.revision;
        saver = createSaver({
          elements: found.elements ?? [],
          // soon, so others see it soon
          delay: 150,
          send: async change => {
            const saved = await xfetch(`${path}/elements`, {
              method: 'PATCH',
              body: { ...change, clientId: live?.id },
            }).then(res => res.json());
            heard(saved.data.revision);
            // someone else was changing some of it, so what they have is read back
            if (saved.data.refused?.length) setTimeout(resync);
          },
          onState: (state, error) => {
            saveState = state;
            if (state === 'failed') void failed(error);
          },
        });
        sketchboard = found;
        background = found.background ?? '';
        onLoaded?.(found);
        join();
      })
      .catch(() => {
        notifications.danger($LL.sketchboardLoadError());
      });
  }

  /** saves what is drawn and gives its revision, for what is made of what is saved */
  async function savedRevision() {
    await saver?.flush();
    return saver?.pending() ? undefined : revision;
  }

  function wentBack() {
    showing = undefined;
    notifications.success($LL.sketchRestored());
    // told of it anyway, this also serves where the connection is down
    void resync();
  }

  async function failed(error: unknown) {
    const code = await apiErrorCode(error);
    notifications.danger(code === 'SKETCHBOARD_FULL' ? $LL.sketchboardFull() : $LL.sketchboardSaveError());
  }

  onMount(() => {
    load();
    loadComments();
    // a notification about a comment opens them
    const query = new URLSearchParams(window.location.search);
    commenting = query.has('comments');
    // and one about a sign-off opens its version
    signOff = Number(query.get('signoff')) || 0;
    if (signOff > 0) showing = 'versions';
    xfetch(`${path}/watch`)
      .then(res => res.json())
      .then(result => (watching = result.data.watching))
      .catch(() => {});
    if (canManage && !readOnly) {
      xfetch(`${apiPrefix}/sketchboard-templates`)
        .then(res => res.json())
        .then(result => (canSaveTemplate = result.data.canSave))
        .catch(() => {});
    }
    const unguard = guardLeaving({
      holds: () => !!saver?.pending(),
      // saving is usually all it takes, the person is only asked when it can't be done
      ask: proceed => void saver?.flush().then(() => (saver?.pending() ? (leaving = proceed) : proceed())),
    });
    return () => {
      closed = true;
      unguard();
      clearTimeout(gap);
      const leave = live;
      void Promise.resolve(saver?.flush()).finally(() => leave?.close());
    };
  });
</script>

{#if gone}
  <p class="py-8 text-center text-gray-600 dark:text-gray-400" role="alert">{$LL.sketchboardDeleted()}</p>
{:else if sketchboard}
  {#if sketchboard.description}
    <p class="mb-2 whitespace-pre-line break-words text-gray-600 dark:text-gray-400">{sketchboard.description}</p>
  {/if}
  <UsedIn kind="sketchboard" targetId={sketchboardId} {xfetch} {notifications} class="mb-2" />
  {#snippet status()}
    {#if offline}
      <span role="alert">{$LL.sketchboardOffline()}</span>
    {/if}
    <span role="status" data-testid="sketchboard-state">
      {#if readOnly}
        {$LL.sketchboardReadOnly()}
      {:else if saveState === 'saving'}
        {$LL.sketchboardSaving()}
      {:else if saveState === 'failed'}
        {$LL.sketchboardNotSaved()}
      {:else}
        {$LL.sketchboardAllSaved()}
      {/if}
    </span>
    <PresenceAvatars
      people={others}
      {following}
      onFollow={id => (following = id ?? undefined)}
      testid="sketchboard-others"
      personTestid="sketchboard-follow"
    />
  {/snippet}
  <div class="mb-2 flex min-h-8 flex-wrap items-center justify-end gap-3 text-sm text-gray-600 dark:text-gray-400">
    {@render status()}
    <FavoriteButton
      {xfetch}
      {notifications}
      url="{path}/favorite"
      addLabel={$LL.projectFavoriteAdd({ name: sketchboard.name })}
      removeLabel={$LL.projectFavoriteRemove({ name: sketchboard.name })}
      errorMessage={$LL.projectFavoriteError()}
      testid="sketchboard-favorite"
    />
    <button
      type="button"
      class="flex items-center gap-1 rounded-lg p-1.5 hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-blue-500 dark:hover:bg-gray-700 {commenting
        ? 'bg-gray-100 text-blue-600 dark:bg-gray-700 dark:text-sky-400'
        : 'text-gray-500 dark:text-gray-400'}"
      aria-label={openThreads ? `${$LL.sketchComments()} (${openThreads})` : $LL.sketchComments()}
      aria-pressed={commenting}
      title={$LL.sketchComments()}
      onclick={() => (commenting = !commenting)}
      data-testid="sketchboard-comments"
    >
      <MessageSquare class="h-5 w-5" aria-hidden="true" />
      {#if openThreads}<span class="text-sm font-semibold">{openThreads}</span>{/if}
    </button>
    <ActionsMenu ariaLabel={$LL.actions()} testId="sketchboard-actions" iconSize="medium" minWidthClass="min-w-56" {actions} />
  </div>
  {#if showing === 'history'}
    <SketchboardHistory
      {xfetch}
      {notifications}
      {path}
      canRestore={!readOnly}
      onRestored={wentBack}
      onClose={() => (showing = undefined)}
    />
  {:else if showing === 'versions'}
    <SketchboardVersions
      {xfetch}
      {notifications}
      {path}
      canEdit={!readOnly}
      isAdmin={canManage}
      userId={$user.id}
      current={{ background, elements: drawnNow }}
      {signOff}
      saved={savedRevision}
      onRestored={wentBack}
      onClose={() => (showing = undefined)}
    />
  {/if}
  {#if sharing}
    <SketchboardShare {xfetch} {notifications} {path} onClose={() => (sharing = false)} />
  {/if}
  {#if savingTemplate}
    <SketchboardSaveTemplate
      {xfetch}
      {notifications}
      {apiPrefix}
      {sketchboardId}
      suggested={sketchboard.name}
      onClose={() => (savingTemplate = false)}
    />
  {/if}
  <div class="flex flex-col gap-3 lg:flex-row lg:items-start">
    <div class="min-w-0 flex-1">
      <SketchboardEditor
        {marks}
        filesInMenu
        findLinks={readOnly
          ? undefined
          : (kind, search) =>
              xfetch(`${path}/link-targets?${new URLSearchParams({ kind, q: search })}`)
                .then(res => res.json())
                .then(result => result.data)}
        onmark={id => {
          editor?.show(id);
          commenting = true;
        }}
        onselect={(ids, elements) => {
          chosen = ids;
          drawnNow = elements;
        }}
        {status}
    {background}
    onbackground={readOnly ? undefined : recolor}
    onlaser={(trail, points) => live?.laser(trail, points)}
    bind:this={editor}
    initial={sketchboard.elements}
    {readOnly}
    fileName={sketchboard.name}
    {others}
    bind:following
    onpresence={state => live?.presence(state)}
    onchanging={changing}
    onchange={elements => saver?.changed(elements)}
    onfull={() => notifications.danger($LL.sketchboardFull())}
    {images}
    onproblem={message => notifications.danger(message)}
      />
    </div>
    {#if commenting}
      <SketchboardComments
        {xfetch}
        {notifications}
        boardPath={path}
        elements={drawnNow}
        {comments}
        subject={chosen.length === 1 ? chosen[0] : null}
        {readOnly}
        isAdmin={canManage}
        onChanged={loadComments}
        onShow={id => editor?.show(id)}
        onClose={() => (commenting = false)}
      />
    {/if}
  </div>
{/if}
{#if leaving}
  <DeleteConfirmation
    toggleDelete={() => (leaving = undefined)}
    handleDelete={() => {
      const proceed = leaving;
      leaving = undefined;
      saver = undefined;
      proceed?.();
    }}
    permanent={false}
    ariaLabel={$LL.sketchboardNotSaved()}
    confirmText={$LL.sketchboardLeaveConfirm()}
    confirmBtnText={$LL.sketchboardLeave()}
  />
{/if}
