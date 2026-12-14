<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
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

  let file = $state.raw<File | null>(null);
  let importing = $state(false);
  let result = $state.raw<Result | null>(null);

  function importExport(event: SubmitEvent) {
    event.preventDefault();
    if (!file || importing) {
      return;
    }
    importing = true;
    xfetch(`${path}/confluence`, { method: 'POST', body: file, headers: { 'content-type': 'application/zip' } })
      .then(res => res.json())
      .then(answer => {
        result = answer.data;
        onImported();
      })
      .catch(async error => {
        const messages: Record<string, () => string> = {
          CONFLUENCE_EXPORT_INVALID: $LL.wikiImportInvalid,
          CONFLUENCE_EXPORT_TOO_LARGE: $LL.wikiImportTooLarge,
          WIKI_FULL: $LL.wikiImportFull,
          ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED: $LL.wikiImportSubscription,
        };
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.wikiImportFailed());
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
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiImportConfluenceHint()}</p>
      <form class="space-y-4" onsubmit={importExport}>
        <label class="block">
          <span class="mb-2 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiImportFile()}</span>
          <input
            type="file"
            accept=".zip,application/zip"
            disabled={importing}
            onchange={event => (file = event.currentTarget.files?.[0] ?? null)}
          />
        </label>
        <SolidButton type="submit" disabled={!file || importing}>
          {importing ? $LL.wikiImporting() : $LL.wikiImportStart()}
        </SolidButton>
      </form>
    {/if}
  </div>
</Modal>
