<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { ArrowDown, ArrowUp, IndentDecrease, IndentIncrease, Plus, Trash2 } from '@lucide/svelte';
  import WikiTree from './WikiTree.svelte';
  import WikiHistory from './WikiHistory.svelte';
  import WikiTrash from './WikiTrash.svelte';
  import RichText from '../workitem/RichText.svelte';
  import DiscardConfirmation from '../workitem/DiscardConfirmation.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { projectImageUploader } from '../workitem/uploadImage';
  import { guardLeaving } from '../../leaveGuard';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiPage, WikiPageSummary, WikiPageVersion } from '../../types/wiki';

  interface Props {
    /** the API of whose wiki it is, such as /api/projects/{id} */
    apiPrefix: string;
    /** the API images are sent to and read from, when that isn't the wiki's */
    imagePrefix?: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    /** the page to show */
    pageId?: string;
    canWrite: boolean;
    /** admins may delete pages others made */
    isAdmin: boolean;
    router: any;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { apiPrefix, imagePrefix, basePath, pageId, canWrite, isAdmin, router, xfetch, notifications }: Props = $props();

  const pagesPath = $derived(`${apiPrefix}/wiki/pages`);
  // the trash has the address of a page, whose IDs can't be this
  const inTrash = $derived(pageId === 'trash');

  let pages = $state<WikiPageSummary[] | null>(null);
  let page = $state<WikiPage | null>(null);
  let missing = $state(false);

  // what is being written: a page as it was opened, or a new one when there is no version
  let form = $state<{ parentId: string | null; version: number; title: string; body: string } | null>(null);
  let title = $state('');
  let body = $state('');
  let saving = $state(false);
  // what someone else saved while this was being written
  let theirs = $state<WikiPage | null>(null);
  let leaving = $state<(() => void) | null>(null);
  let deleting = $state(false);
  let history = $state(false);
  // loaded when first needed, so that reading doesn't download the editor
  let editor = $state<Promise<typeof import('../forms/RichTextEditor.svelte')> | null>(null);

  const uploadImage = $derived(projectImageUploader(xfetch, notifications, imagePrefix ?? apiPrefix, 'wiki/files'));
  // images being sent, which the page isn't saved without
  let uploading = $state(false);

  // an image on its way isn't in the body yet, but would be lost all the same
  const dirty = () => form !== null && (uploading || title !== form.title || body !== form.body);

  const siblings = $derived(pages?.filter(other => other.parentId === page?.parentId) ?? []);
  const index = $derived(siblings.findIndex(other => other.id === page?.id));
  const canDelete = $derived(canWrite && (isAdmin || page?.createdById === $user.id));

  const data = (path: string, options?: Parameters<ApiClient>[1]) =>
    xfetch(path, options).then(res => res.json().then((result: any) => result.data));

  function loadPages() {
    data(pagesPath)
      .then(result => (pages = result))
      .catch(() => notifications.danger($LL.wikiLoadError()));
  }

  function loadPage(id: string | undefined) {
    page = null;
    missing = false;
    form = null;
    uploading = false;
    theirs = null;
    history = false;
    if (!id || id === 'trash') {
      return;
    }
    data(`${pagesPath}/${id}`)
      .then(result => {
        // another may have been chosen since
        if (id === pageId) {
          page = result;
        }
      })
      .catch(error => {
        if (error?.[1]?.status === 404) {
          missing = true;
        } else {
          notifications.danger($LL.wikiLoadError());
        }
      });
  }

  $effect(() => {
    const id = pageId;
    untrack(() => loadPage(id));
  });

  function write(next: { parentId: string | null; version: number; title: string; body: string }) {
    form = next;
    title = next.title;
    body = next.body;
    theirs = null;
    editor = import('../forms/RichTextEditor.svelte');
  }

  const addPage = (parentId: string | null) => write({ parentId, version: 0, title: '', body: '' });
  const edit = () =>
    page && write({ parentId: page.parentId, version: page.version, title: page.title, body: page.bodyHtml });

  function close() {
    form = null;
    uploading = false;
    theirs = null;
  }

  function cancel() {
    if (dirty()) {
      leaving = close;
    } else {
      close();
    }
  }

  function discard() {
    const proceed = leaving;
    leaving = null;
    close();
    proceed?.();
  }

  async function save(version = form?.version ?? 0) {
    if (!form || !title.trim() || uploading) {
      return;
    }
    saving = true;
    const creating = form.version === 0;
    try {
      const saved: WikiPage = creating
        ? await data(pagesPath, { body: { parentId: form.parentId, title, bodyHtml: body } })
        : await data(`${pagesPath}/${page?.id}`, { method: 'PUT', body: { title, bodyHtml: body, version } });
      close();
      loadPages();
      if (creating) {
        router.route(`${basePath}/${saved.id}`);
      } else if (saved.id === pageId) {
        // another may have been chosen while saving
        page = saved;
      }
    } catch (error: any) {
      // a conflict is someone else's save, unless the version is still the one saved over
      const latest: WikiPage | null =
        !creating && error?.[1]?.status === 409
          ? await data(`${pagesPath}/${page?.id}`).catch(() => null)
          : null;
      if (latest && latest.version !== version) {
        theirs = latest;
      } else {
        notifications.danger($LL.wikiSaveError());
      }
    }
    saving = false;
  }

  // restoring saves the old title and body over the page, which keeps what it has now in its history
  async function restore(version: WikiPageVersion) {
    const id = page?.id;
    try {
      const saved: WikiPage = await data(`${pagesPath}/${id}`, {
        method: 'PUT',
        body: { title: version.title, bodyHtml: version.bodyHtml, version: page?.version },
      });
      notifications.success($LL.wikiRestored());
      loadPages();
      if (id === pageId) {
        page = saved;
        history = false;
      }
    } catch (error: any) {
      if (error?.[1]?.status === 409) {
        notifications.danger($LL.wikiRestoreChanged());
        loadPage(pageId);
      } else {
        notifications.danger($LL.wikiRestoreError());
      }
    }
  }

  function restored(id: string) {
    loadPages();
    router.route(`${basePath}/${id}`);
  }

  function move(parentId: string | null, position: number) {
    const id = page?.id;
    xfetch(`${pagesPath}/${id}/position`, { method: 'PUT', body: { parentId, position } })
      .then(() => {
        if (page && page.id === id) {
          page.parentId = parentId;
        }
        loadPages();
      })
      .catch(() => notifications.danger($LL.wikiMoveError()));
  }

  function moveOut() {
    const parent = pages?.find(other => other.id === page?.parentId);
    if (!parent) {
      return;
    }
    const beside = pages!.filter(other => other.parentId === parent.parentId);
    move(parent.parentId, beside.findIndex(other => other.id === parent.id) + 1);
  }

  function moveIn() {
    const above = siblings[index - 1];
    move(above.id, pages?.filter(other => other.parentId === above.id).length ?? 0);
  }

  function remove() {
    deleting = false;
    xfetch(`${pagesPath}/${page?.id}`, { method: 'DELETE' })
      .then(() => {
        loadPages();
        router.route(basePath);
      })
      .catch(error =>
        notifications.danger(error?.[1]?.status === 403 ? $LL.wikiDeleteForbidden() : $LL.wikiDeleteError()),
      );
  }

  onMount(() => {
    loadPages();

    return guardLeaving({
      holds: to => dirty() && (!to || to.pathname !== window.location.pathname),
      ask: proceed => (leaving = proceed),
    });
  });

  const moveClass =
    'rounded p-1.5 hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-40 dark:hover:bg-gray-700';
</script>

<div class="flex flex-col gap-6 md:flex-row">
  <nav class="shrink-0 md:w-64" aria-label={$LL.wikiPages()}>
    {#if canWrite}
      <button
        type="button"
        class="mb-2 flex items-center gap-1 px-2 text-blue-600 hover:underline dark:text-sky-400"
        data-testid="wiki-add-page"
        onclick={() => addPage(null)}
      >
        <Plus class="h-4 w-4" aria-hidden="true" />
        {$LL.wikiAddPage()}
      </button>
    {/if}
    {#if pages}
      {#if pages.length}
        <WikiTree {pages} {basePath} selected={pageId} />
      {:else}
        <p class="px-2 text-gray-500 dark:text-gray-400">{$LL.wikiNone()}</p>
      {/if}
    {/if}
    {#if canWrite}
      <a
        class="mt-4 flex items-center gap-1 rounded px-2 py-1 {inTrash
          ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
          : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
        href="{basePath}/trash"
        aria-current={inTrash ? 'page' : undefined}
      >
        <Trash2 class="h-4 w-4" aria-hidden="true" />
        {$LL.wikiTrash()}
      </a>
    {/if}
  </nav>

  <article class="min-w-0 flex-1">
    {#if inTrash && canWrite && !form}
      <WikiTrash
        trashPath="{apiPrefix}/wiki/trash"
        {isAdmin}
        {xfetch}
        {notifications}
        onRestored={restored}
      />
    {:else if form && editor}
      <form
        class="space-y-3"
        onsubmit={event => {
          event.preventDefault();
          save();
        }}
      >
        <TextInput
          bind:value={title}
          aria-label={$LL.wikiPageTitle()}
          placeholder={$LL.wikiPageTitle()}
          maxlength={200}
          required
          data-testid="wiki-title"
        />
        {#await editor}
          <div class="min-h-[50vh]"></div>
        {:then { default: RichTextEditor }}
          <RichTextEditor
            content={form.body}
            label={$LL.wikiPageBody()}
            fullPage={true}
            {uploadImage}
            onBusy={(busy: boolean) => (uploading = busy)}
            onChange={(value: string) => (body = value)}
          />
        {/await}

        {#if theirs}
          <div class="rounded-lg border border-amber-400 p-3" role="alert">
            <p class="mb-2">{$LL.wikiChanged()}</p>
            <SolidButton onClick={() => save(theirs!.version)} disabled={saving || uploading} testid="wiki-save-over">
              {$LL.wikiSaveOver()}
            </SolidButton>
          </div>
          <section
            class="rounded-lg bg-white p-4 shadow dark:bg-gray-800"
            aria-label={$LL.wikiTheirVersion()}
            data-testid="wiki-their-version"
          >
            <h2 class="text-xl font-semibold">{theirs.title}</h2>
            <RichText html={theirs.bodyHtml} />
          </section>
        {/if}

        <div class="flex justify-end gap-2">
          <HollowButton onClick={cancel} testid="wiki-cancel">{$LL.cancel()}</HollowButton>
          {#if !theirs}
            <SolidButton type="submit" disabled={saving || uploading || !title.trim()} testid="wiki-save">{$LL.save()}</SolidButton>
          {/if}
        </div>
      </form>
    {:else if page && history}
      <WikiHistory
        pagePath="{pagesPath}/{page.id}"
        current={page}
        canRestore={canWrite}
        {xfetch}
        {notifications}
        onRestore={restore}
        onClose={() => (history = false)}
      />
    {:else if page}
      <div class="mb-2 flex flex-wrap items-start justify-between gap-2">
        <h2 class="min-w-0 break-words text-3xl font-semibold dark:text-white" data-testid="wiki-page-title">
          {page.title}
        </h2>
        <div class="flex flex-wrap items-center gap-1">
          {#if canWrite}
            <button
              type="button"
              class={moveClass}
              aria-label={$LL.wikiMoveUp()}
              title={$LL.wikiMoveUp()}
              disabled={index < 1}
              onclick={() => move(page!.parentId, index - 1)}
            >
              <ArrowUp class="h-4 w-4" aria-hidden="true" />
            </button>
            <button
              type="button"
              class={moveClass}
              aria-label={$LL.wikiMoveDown()}
              title={$LL.wikiMoveDown()}
              disabled={index < 0 || index >= siblings.length - 1}
              onclick={() => move(page!.parentId, index + 1)}
            >
              <ArrowDown class="h-4 w-4" aria-hidden="true" />
            </button>
            <button
              type="button"
              class={moveClass}
              aria-label={$LL.wikiMoveIn()}
              title={$LL.wikiMoveIn()}
              disabled={index < 1}
              onclick={moveIn}
            >
              <IndentIncrease class="h-4 w-4 rtl:-scale-x-100" aria-hidden="true" />
            </button>
            <button
              type="button"
              class={moveClass}
              aria-label={$LL.wikiMoveOut()}
              title={$LL.wikiMoveOut()}
              disabled={!page.parentId}
              onclick={moveOut}
            >
              <IndentDecrease class="h-4 w-4 rtl:-scale-x-100" aria-hidden="true" />
            </button>
            <HollowButton onClick={() => addPage(page!.id)} testid="wiki-add-subpage">
              {$LL.wikiAddSubpage()}
            </HollowButton>
            {#if canDelete}
              <HollowButton color="red" onClick={() => (deleting = true)} testid="wiki-delete">
                {$LL.delete()}
              </HollowButton>
            {/if}
          {/if}
          <HollowButton onClick={() => (history = true)} testid="wiki-history-open">{$LL.wikiHistory()}</HollowButton>
          {#if canWrite}
            <SolidButton onClick={edit} testid="wiki-edit">{$LL.edit()}</SolidButton>
          {/if}
        </div>
      </div>
      <p class="mb-4 text-sm text-gray-500 dark:text-gray-400">
        {$LL.wikiSavedBy({ name: page.updatedByName || '?', date: new Date(page.updatedAt).toLocaleString() })}
      </p>
      {#if page.bodyHtml}
        <RichText html={page.bodyHtml} testid="wiki-body" />
      {:else}
        <p class="text-gray-500 dark:text-gray-400">{$LL.wikiPageEmpty()}</p>
      {/if}
    {:else if missing || inTrash}
      <p data-testid="wiki-missing">{$LL.wikiPageMissing()}</p>
    {:else if !pageId && pages?.length}
      <p class="text-gray-500 dark:text-gray-400">{$LL.wikiChoosePage()}</p>
    {/if}
  </article>
</div>

{#if leaving}
  <DiscardConfirmation onKeep={() => (leaving = null)} onDiscard={discard} />
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = false)}
    handleDelete={remove}
    confirmText={$LL.wikiDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    permanent={false}
  />
{/if}
