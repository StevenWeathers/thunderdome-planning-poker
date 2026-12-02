<script lang="ts">
  import HollowButton from '../../global/HollowButton.svelte';
  import LL from '../../../i18n/i18n-svelte';

  import type { ProjectImport } from '../../../types/projectimport';

  interface Props {
    /** an import whose issues are being read, or written */
    projectImport: ProjectImport;
    oncancel: () => void;
  }

  let { projectImport, oncancel }: Props = $props();

  const total = $derived(projectImport.summary?.total ?? 0);
  const progress = $derived(projectImport.progress);
  const done = $derived(progress ? progress.created + progress.skipped + progress.failed : 0);
  const percent = $derived(total > 0 ? Math.min(100, Math.round((done / total) * 100)) : 0);
  const reading = $derived(projectImport.state === 'scanning');
  const copying = $derived(Boolean(progress?.copyingFiles));
  const filesDone = $derived((progress?.filesCopied ?? 0) + (progress?.filesSkipped ?? 0) + (progress?.filesFailed ?? 0));
</script>

<div class="space-y-4" data-testid="import-progress">
  <h2 class="text-2xl font-semibold font-rajdhani dark:text-white">
    {reading ? $LL.projectImportReading() : copying ? $LL.projectImportCopyingFiles() : $LL.projectImportWriting()}
  </h2>

  {#if reading}
    <p class="text-gray-700 dark:text-gray-300" role="status">
      {$LL.projectImportReadCount({ count: projectImport.scanned })}
    </p>
  {:else if copying}
    <!-- the work items are made, what is left is their files, which are not counted beforehand -->
    <p class="text-gray-700 dark:text-gray-300" role="status" data-testid="import-files-progress">
      {$LL.projectImportCopiedCount({ count: filesDone })}
    </p>
  {:else}
    <div
      class="w-full h-3 rounded bg-gray-200 dark:bg-gray-700 overflow-hidden"
      role="progressbar"
      aria-valuemin="0"
      aria-valuemax="100"
      aria-valuenow={percent}
      aria-label={$LL.projectImportWriting()}
    >
      <div class="h-3 bg-green-500" style="width: {percent}%"></div>
    </div>
    <p class="text-gray-700 dark:text-gray-300" role="status">
      {$LL.projectImportWriteCount({ done, total })}
    </p>
  {/if}

  <div>
    <HollowButton color="red" onClick={oncancel} testid="import-cancel">{$LL.projectImportCancel()}</HollowButton>
  </div>
</div>
