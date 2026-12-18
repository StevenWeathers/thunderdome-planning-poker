<script lang="ts">
  import { Download } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { PathPrefix } from '../../config';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ProfileImportResult } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    // the API path that has the import and export of the file
    path: string;
    title: string;
    help: string;
    testid: string;
    handleImported?: () => void;
  }

  let { xfetch, notifications, path, title, help, testid, handleImported = () => {} }: Props = $props();

  let open = $state(false);
  let file = $state<Blob>();
  let result = $state<ProfileImportResult>();
  let busy = $state(false);

  const errorLabels = $derived<Record<string, string>>({
    UNKNOWN_PERSON: $LL.orgImportUnknownPerson(),
    MISMATCH: $LL.orgImportMismatch(),
    INVALID_VALUE: $LL.orgImportInvalidValue(),
    CONFLICTING_VALUE: $LL.orgImportConflictingValue(),
    UNKNOWN_SKILL: $LL.profileImportUnknownSkill(),
    LIMIT: $LL.profileImportLimit(),
    MISSING_NAME: $LL.profileImportMissingName(),
  });

  const changes = $derived(result ? result.added + result.updated : 0);

  function fileError(code: string) {
    if (code === 'ORGANIZATION_IMPORT_INVALID_FILE') return $LL.profileImportInvalidFile();
    if (code === 'ORGANIZATION_IMPORT_TOO_MANY_ROWS' || code === 'REQUEST_TOO_LARGE') return $LL.orgImportTooLarge();
    return $LL.skillSaveError();
  }

  function send(preview: boolean) {
    const sent = file;
    busy = true;

    xfetch(`${path}/import${preview ? '?preview=true' : ''}`, { method: 'POST', body: sent })
      .then(res => res.json())
      .then(response => {
        if (sent !== file) return;
        result = response.data;
        if (response.data.applied) {
          notifications.success($LL.profileImportDone());
          open = false;
          handleImported();
        }
      })
      .catch(async error => {
        notifications.danger(fileError(await apiErrorCode(error)));
      })
      .finally(() => {
        busy = false;
      });
  }

  function onFile(event: Event) {
    const chosen = (event.currentTarget as HTMLInputElement).files?.[0];
    result = undefined;
    // spreadsheets give CSV files many types, the server reads only the text
    file = chosen && new Blob([chosen], { type: 'text/csv' });
    if (file) send(true);
  }

  function openImport() {
    file = undefined;
    result = undefined;
    open = true;
  }
</script>

<div class="flex flex-wrap items-center gap-3" data-testid={testid}>
  <a
    href="{PathPrefix}{path}/export"
    download
    target="_blank"
    class="inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
    aria-label="{$LL.profileExport()}: {title}"
  >
    <Download class="h-4 w-4" />
    {$LL.profileExport()}
  </a>
  <HollowButton onClick={openImport} testid="{testid}-import">{$LL.orgImportButton()}</HollowButton>
</div>

{#if open}
  <Modal closeModal={() => (open = false)} ariaLabel={title}>
    <div class="space-y-4 pt-6">
      <div>
        <h3 class="text-lg font-bold text-gray-800 dark:text-gray-100">{title}</h3>
        <p class="text-sm text-gray-500 dark:text-gray-400">{help}</p>
      </div>

      <label class="block font-bold text-gray-700 dark:text-gray-400">
        {$LL.orgImportFile()}
        <input
          type="file"
          accept=".csv,text/csv"
          onchange={onFile}
          class="mt-2 block w-full text-sm font-normal text-gray-700 dark:text-gray-300"
        />
      </label>

      <div class="text-sm text-gray-700 dark:text-gray-300" aria-live="polite">
        {#if result}
          <p data-testid="profile-import-summary">
            {$LL.profileImportSummary({
              added: result.added,
              updated: result.updated,
              unchanged: result.unchanged,
            })}
          </p>
          {#if result.errors.length > 0}
            <p class="mt-2 font-semibold text-red-600 dark:text-red-400">
              {$LL.orgImportErrors({ count: result.errors.length })}
            </p>
            <ul class="mt-1 max-h-60 overflow-y-auto">
              {#each result.errors as error, i (i)}
                <li data-testid="profile-import-error">
                  <span class="font-medium">{$LL.orgImportRow({ row: error.row })}</span>
                  {errorLabels[error.code] ?? error.code}
                  {#if error.value}<span class="text-gray-500 dark:text-gray-400">(<bdi>{error.value}</bdi>)</span>{/if}
                </li>
              {/each}
            </ul>
          {:else if changes === 0}
            <p class="mt-2">{$LL.orgImportNothing()}</p>
          {/if}
        {/if}
      </div>

      <div class="text-end">
        <SolidButton
          onClick={() => send(false)}
          disabled={busy || !result || result.errors.length > 0 || changes === 0}
          testid="profile-import-save"
        >
          {$LL.orgImportConfirm()}
        </SolidButton>
      </div>
    </div>
  </Modal>
{/if}
