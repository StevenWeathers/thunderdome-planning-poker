<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { rollupStories } from './releases';
  import type { StoryboardStory } from '../../types/storyboard';

  interface Props {
    stories: StoryboardStory[];
    /** a goal's heading already shows its points */
    showPoints?: boolean;
  }

  let { stories, showPoints = true }: Props = $props();

  const rollup = $derived(rollupStories(stories));
</script>

<span class="inline-flex flex-wrap items-center gap-x-2 gap-y-1 text-sm" data-testid="story-rollup">
  {#if showPoints}
    <span
      class="px-2 py-0.5 rounded-full bg-purple-100 dark:bg-purple-900/40 text-purple-800 dark:text-purple-200 font-semibold"
      data-testid="rollup-points"
    >
      {$LL.storyboardRollupPoints({ points: rollup.points })}
    </span>
  {/if}
  <span class="text-gray-700 dark:text-gray-300" data-testid="rollup-open">
    {$LL.storyboardRollupOpen({ count: rollup.open })}
  </span>
  <span class="text-gray-700 dark:text-gray-300" data-testid="rollup-closed">
    {$LL.storyboardRollupClosed({ count: rollup.closed })}
  </span>
</span>
