<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { rollupStories } from './releases';
  import type { StoryboardStory } from '../../types/storyboard';

  interface Props {
    stories: StoryboardStory[];
    /** a narrower bar, for where the heading has little room */
    compact?: boolean;
  }

  let { stories, compact = false }: Props = $props();

  const rollup = $derived(rollupStories(stories));
  // the points are what is measured where there are any, and the stories where nothing has points
  const byPoints = $derived(rollup.points > 0);
  const total = $derived(byPoints ? rollup.points : rollup.open + rollup.closed);
  const done = $derived(byPoints ? rollup.closedPoints : rollup.closed);
  const percent = $derived(total > 0 ? Math.round((done / total) * 100) : 0);
  const detail = $derived(
    byPoints
      ? $LL.storyboardProgressPoints({ done: rollup.closedPoints, total: rollup.points })
      : $LL.storyboardProgressStories({ done: rollup.closed, total: rollup.open + rollup.closed }),
  );
</script>

{#if total > 0}
  <span
    class="inline-flex items-center gap-2 text-sm font-normal text-gray-700 dark:text-gray-300"
    title={detail}
    data-testid="story-progress"
  >
    <span
      class="inline-block overflow-hidden rounded-full bg-gray-200 dark:bg-gray-600 {compact ? 'h-2 w-16' : 'h-2.5 w-28'}"
      role="progressbar"
      aria-label={$LL.storyboardProgress()}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      aria-valuetext="{percent}% — {detail}"
    >
      <span
        class="block h-full rounded-full bg-green-600 dark:bg-green-400"
        style="width: {percent}%"
        data-testid="story-progress-fill"
      ></span>
    </span>
    <span class="tabular-nums" data-testid="story-progress-percent">{percent}%</span>
  </span>
{/if}
