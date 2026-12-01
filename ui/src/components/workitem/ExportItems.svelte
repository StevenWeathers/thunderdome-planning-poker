<script lang="ts">
  import { Download } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    itemIds: string[];
    projectPrefix: string;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { itemIds, projectPrefix, xfetch, notifications }: Props = $props();

  const formats = ['csv', 'xml', 'json'] as const;

  let format = $state<(typeof formats)[number]>('csv');
  let exporting = $state(false);

  function download(file: Blob, name: string) {
    const url = URL.createObjectURL(file);
    const link = document.createElement('a');
    link.href = url;
    link.download = name;
    link.click();
    URL.revokeObjectURL(url);
  }

  async function exportItems() {
    const chosen = format;
    exporting = true;
    try {
      const response = await xfetch(`${projectPrefix}/item-export`, {
        method: 'POST',
        body: { itemIds, format: chosen },
      });
      const name = response.headers.get('Content-Disposition')?.match(/filename="([^"]+)"/)?.[1];
      download(await response.blob(), name ?? `work-items.${chosen}`);
    } catch (error: any) {
      // one of those chosen has since been deleted
      notifications.danger(error?.[1]?.status === 404 ? $LL.workItemsExportGone() : $LL.workItemsExportError());
    } finally {
      exporting = false;
    }
  }
</script>

<div class="flex items-center gap-2">
  <select
    class="rounded-lg border border-gray-300 bg-white py-1.5 ps-3 pe-8 text-gray-800 dark:border-gray-600 dark:bg-gray-700 dark:text-gray-100"
    aria-label={$LL.workItemsExportFormat()}
    data-testid="items-export-format"
    bind:value={format}
  >
    {#each formats as option (option)}
      <option value={option}>{option.toUpperCase()}</option>
    {/each}
  </select>
  <HollowButton color="blue" onClick={exportItems} disabled={exporting} testid="items-export">
    <Download class="me-2 inline-block h-4 w-4" aria-hidden="true" />
    {$LL.workItemsExport()}
  </HollowButton>
</div>
