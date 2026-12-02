<script lang="ts">
  import SolidButton from '../../global/SolidButton.svelte';
  import HollowButton from '../../global/HollowButton.svelte';
  import { appRoutes } from '../../../config';
  import LL from '../../../i18n/i18n-svelte';

  import type { ProjectImport } from '../../../types/projectimport';

  interface Props {
    /** an import that has ended */
    projectImport: ProjectImport;
    projectId: string;
    onagain: () => void;
    /** whether another import may be started, which needs the project's owner to be subscribed */
    canStart?: boolean;
  }

  let { projectImport, projectId, onagain, canStart = true }: Props = $props();

  const progress = $derived(projectImport.progress);

  const failure = $derived.by(() => {
    switch (projectImport.reason) {
      case 'CONNECTION_UNAUTHORIZED':
        return $LL.projectImportFailedUnauthorized();
      case 'CONNECTION_UNAVAILABLE':
        return $LL.projectImportFailedUnavailable();
      case 'REQUIRES_SUBSCRIBED_USER':
        return $LL.projectImportFailedSubscription();
      default:
        return $LL.projectImportFailed();
    }
  });
</script>

<div class="space-y-4 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="import-report">
  {#if projectImport.state === 'done'}
    <h2 class="text-2xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportDone()}</h2>
  {:else if projectImport.state === 'failed'}
    <h2 class="text-2xl font-semibold font-rajdhani text-red-700 dark:text-red-400">{$LL.projectImportFailedTitle()}</h2>
    <p class="text-gray-700 dark:text-gray-300" role="alert">{failure}</p>
  {:else}
    <h2 class="text-2xl font-semibold font-rajdhani dark:text-white">{$LL.projectImportCancelled()}</h2>
  {/if}

  {#if progress && projectImport.state !== 'cancelled'}
    <p class="text-gray-700 dark:text-gray-300">
      {$LL.projectImportReportCounts({
        created: progress.created,
        skipped: progress.skipped,
        failed: progress.failed,
      })}
    </p>
  {/if}

  {#if progress && projectImport.state === 'done' && (progress.filesCopied ?? 0) + (progress.filesSkipped ?? 0) + (progress.filesFailed ?? 0) > 0}
    <p class="text-gray-700 dark:text-gray-300" data-testid="import-report-files">
      {$LL.projectImportReportFiles({
        copied: progress.filesCopied ?? 0,
        skipped: progress.filesSkipped ?? 0,
        failed: progress.filesFailed ?? 0,
      })}
    </p>
  {/if}

  <div class="flex flex-wrap gap-2">
    <SolidButton href="{appRoutes.projects}/{projectId}/items" testid="import-view-items">
      {$LL.projectImportViewItems()}
    </SolidButton>
    {#if canStart}
      <HollowButton onClick={onagain} testid="import-again">{$LL.projectImportAgain()}</HollowButton>
    {/if}
  </div>
</div>
