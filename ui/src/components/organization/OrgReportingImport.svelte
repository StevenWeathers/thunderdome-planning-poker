<script lang="ts">
  import { Download } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { PathPrefix } from '../../config';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationImportResult } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    toggleClose?: () => void;
    handleImported?: () => void;
  }

  let { xfetch, notifications, apiPrefix, toggleClose = () => {}, handleImported = () => {} }: Props = $props();

  let file = $state<Blob>();
  let result = $state<OrganizationImportResult>();
  let busy = $state(false);

  const errorLabels = $derived<Record<string, string>>({
    UNKNOWN_PERSON: $LL.orgImportUnknownPerson(),
    UNKNOWN_ROLE: $LL.orgImportUnknownRole(),
    LEAD_WITHOUT_ROLE: $LL.orgImportLeadWithoutRole(),
    MISSING_LEAD: $LL.orgImportMissingLead(),
    MISSING_LEAD_ROLE: $LL.orgImportMissingLeadRole(),
    SELF: $LL.orgImportSelf(),
    LOOP: $LL.orgReportingLoopError(),
    SECOND_PRIMARY: $LL.orgImportSecondPrimary(),
    NOT_IN_DEPARTMENT: $LL.orgImportNotInDepartment(),
    AMBIGUOUS_ROLE: $LL.orgImportAmbiguousRole(),
    MISMATCH: $LL.orgImportMismatch(),
    INVALID_VALUE: $LL.orgImportInvalidValue(),
    CONFLICTING_VALUE: $LL.orgImportConflictingValue(),
  });

  const changes = $derived(
    result ? result.roleChanges + result.linksAdded + result.primaryChanged + (result.contactChanges ?? 0) : 0,
  );

  function fileError(code: string) {
    if (code === 'ORGANIZATION_IMPORT_INVALID_FILE') return $LL.orgImportInvalidFile();
    if (code === 'ORGANIZATION_IMPORT_TOO_MANY_ROWS' || code === 'REQUEST_TOO_LARGE') return $LL.orgImportTooLarge();
    return $LL.orgReportingSaveError();
  }

  function send(preview: boolean) {
    const sent = file;
    busy = true;

    xfetch(`${apiPrefix}/reporting-links/import${preview ? '?preview=true' : ''}`, { method: 'POST', body: sent })
      .then(res => res.json())
      .then(response => {
        if (sent !== file) return;
        result = response.data;
        if (response.data.applied) {
          notifications.success($LL.orgImportSuccess());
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
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.orgImportTitle()}>
  <div class="space-y-4" data-testid="org-reporting-import">
    <div>
      <h3 class="text-lg font-bold text-gray-800 dark:text-gray-100">{$LL.orgImportTitle()}</h3>
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.orgImportHelp()}</p>
      <a
        href="{PathPrefix}{apiPrefix}/reporting-links/export"
        download
        target="_blank"
        class="mt-2 inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
      >
        <Download class="h-4 w-4" />
        {$LL.orgImportDownload()}
      </a>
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

    {#if result}
      <div class="text-sm text-gray-700 dark:text-gray-300" aria-live="polite">
        <p>
          {$LL.orgImportSummary({
            roles: result.roleChanges,
            links: result.linksAdded,
            primary: result.primaryChanged,
          })}
        </p>
        <p>{$LL.orgImportContacts({ count: result.contactChanges ?? 0 })}</p>
        {#if result.ignoredColumns?.length}
          <p class="text-amber-700 dark:text-amber-400" data-testid="org-import-ignored">
            {$LL.orgImportIgnored({ columns: result.ignoredColumns.join(', ') })}
          </p>
        {/if}
        {#if result.errors.length > 0}
          <p class="mt-2 font-semibold text-red-600 dark:text-red-400">
            {$LL.orgImportErrors({ count: result.errors.length })}
          </p>
          <ul class="mt-1 max-h-60 overflow-y-auto">
            {#each result.errors as error, i (i)}
              <li data-testid="org-import-error">
                <span class="font-medium">{$LL.orgImportRow({ row: error.row })}</span>
                {errorLabels[error.code] ?? error.code}
                {#if error.value}<span class="text-gray-500 dark:text-gray-400">({error.value})</span>{/if}
              </li>
            {/each}
          </ul>
        {:else if changes === 0}
          <p class="mt-2">{$LL.orgImportNothing()}</p>
        {/if}
      </div>
    {/if}

    <div class="text-right">
      <SolidButton
        onClick={() => send(false)}
        disabled={busy || !result || result.errors.length > 0 || changes === 0}
        testid="org-reporting-import-save"
      >
        {$LL.orgImportConfirm()}
      </SolidButton>
    </div>
  </div>
</Modal>
