<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RiskImportResult } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    onClose: () => void;
    /** after risks are added */
    onImported: () => void;
  }

  let { xfetch, notifications, apiPrefix, onClose, onImported }: Props = $props();

  let file = $state.raw<Blob>();
  let result = $state.raw<RiskImportResult>();
  let busy = $state(false);

  const reasons: Record<string, () => string> = $derived({
    MISSING_TITLE: $LL.riskImportMissingTitle,
    INVALID_VALUE: $LL.riskImportInvalidValue,
    UNKNOWN_OWNER: $LL.riskImportUnknownOwner,
    AMBIGUOUS_OWNER: $LL.riskImportAmbiguousOwner,
    UNKNOWN_LABEL: $LL.riskImportUnknownLabel,
    LIMIT_REACHED: $LL.riskImportFull,
  });

  function onFile(event: Event) {
    const chosen = (event.currentTarget as HTMLInputElement).files?.[0];
    result = undefined;
    // spreadsheets give CSV files many types, the server reads only the text
    file = chosen && new Blob([chosen], { type: 'text/csv' });
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    busy = true;

    xfetch(`${apiPrefix}/risks/import`, { method: 'POST', body: file })
      .then(res => res.json())
      .then(response => {
        result = response.data;
        // the same file isn't added twice by pressing again
        file = undefined;
        onImported();
      })
      .catch(() => notifications.danger($LL.riskImportError()))
      .finally(() => (busy = false));
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.riskImport()} widthClasses="md:w-1/2 lg:w-1/3">
  <form onsubmit={onSubmit} name="riskImport" class="space-y-4 text-gray-800 dark:text-gray-200">
    <h2 class="text-2xl font-semibold font-rajdhani">{$LL.riskImport()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.riskImportHelp()}</p>
    <label class="block font-bold text-gray-700 dark:text-gray-400">
      {$LL.orgImportFile()}
      <input
        type="file"
        accept=".csv,text/csv"
        onchange={onFile}
        class="mt-2 block w-full text-sm font-normal text-gray-700 dark:text-gray-300"
      />
    </label>
    <div aria-live="polite">
      {#if result}
        <p>{$LL.riskImportDone({ count: result.imported })}</p>
        {#if result.errors.length > 0}
          <p class="mt-2 font-semibold text-red-700 dark:text-red-400">
            {$LL.riskImportSkipped({ count: result.errors.length })}
          </p>
          <ul class="mt-1 max-h-60 overflow-y-auto text-sm">
            {#each result.errors as error (error.row)}
              <li data-testid="risk-import-error">
                <span class="font-medium">{$LL.orgImportRow({ row: error.row })}</span>
                {reasons[error.code]?.() ?? error.code}
                {#if error.value}<span class="text-gray-500 dark:text-gray-400">(<bdi>{error.value}</bdi>)</span>{/if}
              </li>
            {/each}
          </ul>
        {/if}
      {/if}
    </div>
    <div class="text-end">
      <SolidButton type="submit" disabled={busy || !file} testid="risk-import-confirm">
        {$LL.orgImportButton()}
      </SolidButton>
    </div>
  </form>
</Modal>
