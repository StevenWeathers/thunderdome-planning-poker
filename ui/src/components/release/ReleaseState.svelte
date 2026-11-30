<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { formatReleaseDate, isOverdue } from './releases';
  import type { Release } from '../../types/release';

  interface Props {
    release: Release;
  }

  let { release }: Props = $props();
</script>

<span class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
  {#if release.releasedAt}
    <span class="rounded bg-green-100 px-1.5 font-semibold text-green-800 dark:bg-green-900 dark:text-green-200">
      {$LL.releaseReleasedOn({ date: new Date(release.releasedAt).toLocaleDateString() })}
    </span>
  {:else if isOverdue(release)}
    <span class="rounded bg-red-100 px-1.5 font-semibold text-red-800 dark:bg-red-900 dark:text-red-200">
      {$LL.releaseOverdue()}
    </span>
  {/if}
  {#if release.startDate}
    <span>{$LL.workItemStartDate()}: {formatReleaseDate(release.startDate)}</span>
  {/if}
  {#if release.targetDate}
    <span>{$LL.releaseTargetDate()}: {formatReleaseDate(release.targetDate)}</span>
  {/if}
</span>
