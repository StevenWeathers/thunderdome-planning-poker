<script lang="ts">
  import { Target } from '@lucide/svelte';
  import { formatScore } from './scoring';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    score?: number | null;
  }

  let { score = null }: Props = $props();
</script>

{#if score !== null && score !== undefined}
  <span
    class="inline-flex items-center gap-1 whitespace-nowrap rounded bg-indigo-100 px-1.5 text-xs font-semibold text-indigo-900 dark:bg-indigo-900 dark:text-indigo-100"
    title={$LL.scoringScore()}
    data-testid="item-score-badge"
  >
    <Target class="h-3 w-3" aria-hidden="true" />
    <span class="sr-only">{$LL.scoringScore()}:</span>
    <span dir="ltr">{formatScore(score)}</span>
  </span>
{/if}
