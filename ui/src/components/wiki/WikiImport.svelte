<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import WikiImportSpace from './WikiImportSpace.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    // the wiki's import API
    path: string;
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
  };

  let { path, xfetch, notifications, onImported, toggleClose }: Props = $props();

  let from = $state<'file' | 'connection'>('file');
  let file = $state.raw<File | null>(null);
  let space = $state.raw<{ connectionId: string; spaceKey: string } | null>(null);
  let importing = $state(false);
  let result = $state.raw<Result | null>(null);

  const ready = $derived(from === 'file' ? file !== null : space !== null);

  function start(event: SubmitEvent) {
    event.preventDefault();
    if (!ready || importing) {
      return;
    }
    importing = true;
    const request =
      from === 'file'
        ? xfetch(`${path}/confluence`, { method: 'POST', body: file!, headers: { 'content-type': 'application/zip' } })
        : xfetch(`${path}/connection`, { body: space });
    request
      .then(res => res.json())
      .then(answer => {
        result = answer.data;
        onImported();
      })
      .catch(async error => {
        const messages: Record<string, () => string> = {
          CONFLUENCE_EXPORT_INVALID: $LL.wikiImportInvalid,
          CONFLUENCE_EXPORT_TOO_LARGE: $LL.wikiImportExportTooLarge,
          WIKI_FULL: $LL.wikiImportFull,
          IMPORT_SOURCE_UNAVAILABLE: $LL.wikiImportUnavailable,
          ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED: $LL.wikiImportSubscription,
        };
        // the answer can be read only once, and what isn't the import's own is the connection's
        const body = await error?.[1]?.json?.().catch(() => null);
        const code: string = body?.error ?? '';
        const message = messages[code];
        if (message) {
          notifications.danger(message());
        } else if (code.startsWith('CONNECTION_')) {
          notifications.danger(await connectionErrorMessage([error[0], { json: async () => body }], $LL));
        } else {
          notifications.danger($LL.wikiImportFailed());
        }
      })
      .finally(() => (importing = false));
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.wikiImportConfluence()} widthClasses="md:w-1/2">
  <div class="space-y-4 text-gray-800 dark:text-gray-200">
    <h2 class="text-xl font-semibold">{$LL.wikiImportConfluence()}</h2>

    {#if result}
      <div role="status" class="space-y-1">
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
      </div>
      <SolidButton onClick={toggleClose}>{$LL.close()}</SolidButton>
    {:else}
      <form class="space-y-4" onsubmit={start}>
        <fieldset class="flex flex-wrap gap-4" disabled={importing}>
          <legend class="sr-only">{$LL.wikiImportConfluence()}</legend>
          <label class="flex items-center gap-2">
            <input type="radio" value="file" bind:group={from} />
            {$LL.wikiImportFromFile()}
          </label>
          <label class="flex items-center gap-2">
            <input type="radio" value="connection" bind:group={from} />
            {$LL.wikiImportFromConnection()}
          </label>
        </fieldset>
        {#if from === 'file'}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiImportConfluenceHint()}</p>
          <label class="block">
            <span class="mb-2 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiImportFile()}</span>
            <input
              type="file"
              accept=".zip,application/zip"
              disabled={importing}
              onchange={event => (file = event.currentTarget.files?.[0] ?? null)}
            />
          </label>
        {:else}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiImportConnectionHint()}</p>
          <WikiImportSpace {xfetch} disabled={importing} onChoose={chosen => (space = chosen)} />
        {/if}
        <SolidButton type="submit" disabled={!ready || importing}>
          {importing ? $LL.wikiImporting() : $LL.wikiImportStart()}
        </SolidButton>
      </form>
    {/if}
  </div>
</Modal>
