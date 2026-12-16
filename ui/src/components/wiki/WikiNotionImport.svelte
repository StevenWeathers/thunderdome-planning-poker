<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiPageSummary } from '../../types/wiki';

  interface Props {
    // the wiki's import API
    path: string;
    // the pages the wiki has, to choose which to import under
    pages: WikiPageSummary[];
    // the page the person is on, which is offered first
    pageId?: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    onImported: () => void;
    toggleClose: () => void;
  }

  type Result = {
    pages: number;
    images: number;
    files: number;
    skippedImages: number;
    skippedFiles: number;
    emptiedPages: number;
    skippedDatabases: string[];
    skippedBlocks: number;
  };

  type NotionPage = { id: string; title: string; parentId: string };

  let { path, pages, pageId = '', xfetch, notifications, onImported, toggleClose }: Props = $props();

  let from = $state<'file' | 'api'>('file');
  // starts under the page being read, which the person may then change
  let parentId = $state(untrack(() => (pages.some(other => other.id === pageId) ? pageId : '')));
  let file = $state.raw<File | null>(null);
  let token = $state('');
  let found = $state.raw<NotionPage[] | null>(null);
  let chosen = $state.raw<Set<string>>(new Set());
  let working = $state(false);
  let result = $state.raw<Result | null>(null);

  // the pages in reading order, to choose which to import under
  const places = $derived.by(() => {
    const list: { page: WikiPageSummary; depth: number }[] = [];
    const walk = (under: string | null, depth: number) => {
      for (const page of pages.filter(other => other.parentId === under)) {
        list.push({ page, depth });
        walk(page.id, depth + 1);
      }
    };
    walk(null, 0);

    return list;
  });

  // Notion's pages with those under them, as a tree
  const tree = $derived.by(() => {
    const list: { page: NotionPage; depth: number }[] = [];
    const ids = new Set((found ?? []).map(page => page.id));
    const walk = (under: string, depth: number, seen: Set<string>) => {
      for (const page of (found ?? []).filter(other => (ids.has(other.parentId) ? other.parentId : '') === under)) {
        if (seen.has(page.id)) {
          continue;
        }
        seen.add(page.id);
        list.push({ page, depth });
        walk(page.id, depth + 1, seen);
      }
    };
    walk('', 0, new Set());

    return list;
  });

  const parentOf = (id: string) => found?.find(page => page.id === id)?.parentId ?? '';

  // a page is brought with those under it, so one under a page that is chosen is already
  function covered(id: string): boolean {
    for (let above = parentOf(id), steps = 0; above && steps < 1000; above = parentOf(above), steps++) {
      if (chosen.has(above)) {
        return true;
      }
    }

    return false;
  }

  function choose(id: string, on: boolean) {
    const next = new Set(chosen);
    if (on) {
      next.add(id);
    } else {
      next.delete(id);
    }
    chosen = next;
  }

  const roots = $derived(tree.filter(({ page }) => chosen.has(page.id) && !covered(page.id)).map(({ page }) => page.id));
  const ready = $derived(from === 'file' ? file !== null : roots.length > 0);

  async function fail(error: any) {
    const messages: Record<string, () => string> = {
      NOTION_EXPORT_INVALID: $LL.wikiNotionInvalid,
      NOTION_TOKEN_INVALID: $LL.wikiNotionTokenInvalid,
      NOTION_PAGE_NOT_FOUND: $LL.wikiNotionPageMissing,
      CONFLUENCE_EXPORT_TOO_LARGE: $LL.wikiImportExportTooLarge,
      WIKI_FULL: $LL.wikiImportFull,
      WIKI_PARENT_INVALID: $LL.wikiNotionParentInvalid,
      WIKI_PAGE_FORBIDDEN: $LL.wikiNotionForbidden,
      IMPORT_SOURCE_UNAVAILABLE: $LL.wikiNotionUnavailable,
      ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED: $LL.wikiNotionSubscription,
    };
    const body = await error?.[1]?.json?.().catch(() => null);
    const message = messages[body?.error ?? ''];
    notifications.danger(message ? message() : $LL.wikiImportFailed());
  }

  function find() {
    if (token.trim() === '' || working) {
      return;
    }
    working = true;
    xfetch(`${path}/notion/pages`, { body: { token: token.trim() } })
      .then(res => res.json())
      .then(answer => {
        found = answer.data;
        chosen = new Set();
      })
      .catch(fail)
      .finally(() => (working = false));
  }

  function start(event: SubmitEvent) {
    event.preventDefault();
    if (!ready || working) {
      return;
    }
    working = true;
    const request =
      from === 'file'
        ? xfetch(`${path}/notion${parentId ? `?parentId=${encodeURIComponent(parentId)}` : ''}`, {
            method: 'POST',
            body: file!,
            headers: { 'content-type': 'application/zip' },
          })
        : xfetch(`${path}/notion/api`, { body: { token: token.trim(), pageIds: roots, parentId } });
    request
      .then(res => res.json())
      .then(answer => {
        result = answer.data;
        // the token is not kept once it has been used
        token = '';
        onImported();
      })
      .catch(fail)
      .finally(() => (working = false));
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.wikiImportNotion()} widthClasses="md:w-1/2">
  <div class="space-y-4 text-gray-800 dark:text-gray-200">
    <h2 class="text-xl font-semibold">{$LL.wikiImportNotion()}</h2>

    {#if result}
      <div role="status" class="space-y-1" data-testid="wiki-notion-result">
        <p>{$LL.wikiImportDone({ pages: result.pages, images: result.images, files: result.files })}</p>
        {#if result.skippedImages || result.skippedFiles}
          <p class="text-sm text-yellow-700 dark:text-yellow-400">
            {$LL.wikiImportSkipped({ images: result.skippedImages, files: result.skippedFiles })}
          </p>
        {/if}
        {#if result.emptiedPages}
          <p class="text-sm text-yellow-700 dark:text-yellow-400">
            {$LL.wikiImportEmptied({ pages: result.emptiedPages })}
          </p>
        {/if}
        {#if result.skippedDatabases?.length}
          <p class="text-sm text-yellow-700 dark:text-yellow-400">
            {$LL.wikiNotionDatabases({ names: result.skippedDatabases.join(', ') })}
          </p>
        {/if}
        {#if result.skippedBlocks}
          <p class="text-sm text-yellow-700 dark:text-yellow-400">
            {$LL.wikiNotionBlocks({ count: result.skippedBlocks })}
          </p>
        {/if}
      </div>
      <SolidButton onClick={toggleClose}>{$LL.close()}</SolidButton>
    {:else}
      <form class="space-y-4" onsubmit={start}>
        <fieldset class="flex flex-wrap gap-4" disabled={working}>
          <legend class="sr-only">{$LL.wikiImportNotion()}</legend>
          <label class="flex items-center gap-2">
            <input type="radio" value="file" bind:group={from} />
            {$LL.wikiNotionFromFile()}
          </label>
          <label class="flex items-center gap-2">
            <input type="radio" value="api" bind:group={from} />
            {$LL.wikiNotionFromApi()}
          </label>
        </fieldset>

        <div>
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiNotionParent">
            {$LL.wikiNotionParent()}
          </label>
          <SelectInput id="wikiNotionParent" bind:value={parentId} disabled={working}>
            <option value="">{$LL.wikiNotionParentTop()}</option>
            {#each places as place (place.page.id)}
              <option value={place.page.id}>{'\u00a0\u00a0'.repeat(place.depth)}{place.page.title}</option>
            {/each}
          </SelectInput>
        </div>

        {#if from === 'file'}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiNotionFileHint()}</p>
          <label class="block">
            <span class="mb-2 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiImportFile()}</span>
            <input
              type="file"
              accept=".zip,application/zip"
              disabled={working}
              onchange={event => (file = event.currentTarget.files?.[0] ?? null)}
            />
          </label>
        {:else}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiNotionApiHint()}</p>
          <div>
            <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiNotionToken">
              {$LL.wikiNotionToken()}
            </label>
            <div class="flex gap-2">
              <TextInput
                id="wikiNotionToken"
                type="password"
                autocomplete="off"
                spellcheck="false"
                bind:value={token}
                disabled={working}
              />
              <HollowButton type="button" onClick={find} disabled={working || token.trim() === ''}>
                {working && !found ? $LL.wikiNotionFinding() : $LL.wikiNotionFind()}
              </HollowButton>
            </div>
          </div>
          {#if found}
            {#if tree.length === 0}
              <p class="text-sm">{$LL.wikiNotionNoPages()}</p>
            {:else}
              <fieldset class="max-h-64 space-y-1 overflow-y-auto" disabled={working} data-testid="wiki-notion-pages">
                <legend class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.wikiNotionChoose()}</legend>
                {#each tree as { page, depth } (page.id)}
                  <label class="flex items-center gap-2" style="padding-inline-start: {depth * 1.25}rem">
                    <input
                      type="checkbox"
                      checked={chosen.has(page.id) || covered(page.id)}
                      disabled={covered(page.id)}
                      onchange={event => choose(page.id, event.currentTarget.checked)}
                    />
                    {page.title || page.id}
                  </label>
                {/each}
              </fieldset>
            {/if}
          {/if}
        {/if}

        <SolidButton type="submit" disabled={!ready || working}>
          {working ? $LL.wikiImporting() : $LL.wikiImportStart()}
        </SolidButton>
      </form>
    {/if}
  </div>
</Modal>
