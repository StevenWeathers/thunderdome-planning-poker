<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import type { ReleaseProgress } from '../../types/release';

  interface Props {
    progress: ReleaseProgress;
  }

  let { progress }: Props = $props();

  const total = $derived(progress.toDo + progress.inProgress + progress.done);
  const share = (count: number) => (total ? (count / total) * 100 : 0);
  // points are added up as decimals, which can leave a long tail
  const points = (value: number) => Math.round(value * 100) / 100;
</script>

<div data-testid="release-progress">
  <div
    class="flex h-2 overflow-hidden rounded bg-gray-200 dark:bg-gray-700"
    role="progressbar"
    aria-label={$LL.releaseProgressDone({ done: progress.done, total })}
    aria-valuemin={0}
    aria-valuemax={total}
    aria-valuenow={progress.done}
  >
    <div class="bg-green-500" style="width: {share(progress.done)}%"></div>
    <div class="bg-blue-500" style="width: {share(progress.inProgress)}%"></div>
  </div>
  <div class="mt-1 flex flex-wrap gap-x-4 text-sm text-gray-600 dark:text-gray-400">
    <span>{$LL.releaseProgressDone({ done: progress.done, total })}</span>
    {#if progress.points > 0}
      <span>{$LL.releaseProgressPoints({ done: points(progress.donePoints), total: points(progress.points) })}</span>
    {/if}
    {#if progress.unestimated > 0 && progress.points > 0}
      <span>{$LL.releaseUnestimated({ count: progress.unestimated })}</span>
    {/if}
  </div>
</div>
