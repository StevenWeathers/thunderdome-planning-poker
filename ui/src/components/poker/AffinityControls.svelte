<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { affinityColumns, boardCards, UNSIZED } from './affinity';

  import type { PokerGame, PokerStory } from '../../types/poker';

  interface Props {
    phase: PokerGame['affinityPhase'];
    plans: Array<PokerStory>;
    points: Array<string>;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { phase, plans, points, sendSocketEvent }: Props = $props();

  let unsized = $derived(boardCards(plans, affinityColumns(points))[UNSIZED].length);

  const moveTo = (next: PokerGame['affinityPhase']) => sendSocketEvent('affinity_phase', JSON.stringify({ phase: next }));
</script>

<div class="space-y-3 p-4 dark:text-gray-300" data-testid="affinity-controls">
  {#if phase === 'setup'}
    <SolidButton
      additionalClasses="w-full"
      color="green"
      disabled={plans.length === 0}
      onClick={() => moveTo('sorting')}
      testid="affinity-start-sorting"
    >
      {$LL.affinityStartSorting()}
    </SolidButton>
    {#if plans.length === 0}
      <p class="text-sm">{$LL.affinityNoStories()}</p>
    {/if}
  {:else if phase === 'sorting'}
    {#if unsized === 0 && plans.length > 0}
      <p class="text-sm font-semibold text-green-700 dark:text-lime-400" role="status" data-testid="affinity-all-sized">
        {$LL.affinityAllSized()}
      </p>
    {/if}
    <SolidButton additionalClasses="w-full" onClick={() => moveTo('review')} testid="affinity-start-review">
      {$LL.affinityStartReview()}
    </SolidButton>
  {:else if phase === 'review'}
    {#if unsized > 0}
      <p class="text-sm" data-testid="affinity-unsized-warning">{$LL.affinityUnsizedUnpointed({ count: unsized })}</p>
    {/if}
    <SolidButton
      additionalClasses="w-full"
      color="green"
      onClick={() => sendSocketEvent('affinity_confirm', '')}
      testid="affinity-confirm"
    >
      {$LL.affinityConfirm()}
    </SolidButton>
  {:else if phase === 'confirmed'}
    <SolidButton additionalClasses="w-full" onClick={() => moveTo('review')} testid="affinity-reopen">
      {$LL.affinityReopen()}
    </SolidButton>
  {/if}
</div>
