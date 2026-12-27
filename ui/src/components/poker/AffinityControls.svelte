<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { affinityColumns, boardCards, UNSIZED } from './affinity';

  import type { AffinityTurn, PokerGame, PokerStory } from '../../types/poker';

  interface Props {
    phase: PokerGame['affinityPhase'];
    plans: Array<PokerStory>;
    turn?: AffinityTurn;
    /** counts refused changes of style, so the choice shown goes back to the game's */
    refused?: number;
    /** a card is being voted on, which confirming and going back wait for */
    voting?: boolean;
    points: Array<string>;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { phase, plans, turn, refused = 0, voting = false, points, sendSocketEvent }: Props = $props();

  let style = $derived(turn?.style ?? 'free');
  // turn taking is done once everyone has also passed in a row
  let done = $derived(unsized === 0 && plans.length > 0 && (style === 'free' || !!turn?.allPassed));
  const styles = $derived([
    { value: 'free', label: $LL.affinityStyleFree() },
    { value: 'turns', label: $LL.affinityStyleTurns() },
  ]);

  let unsized = $derived(boardCards(plans, affinityColumns(points))[UNSIZED].length);

  const moveTo = (next: PokerGame['affinityPhase']) => sendSocketEvent('affinity_phase', JSON.stringify({ phase: next }));
</script>

{#snippet styleChoice()}
  {#key refused}
  <fieldset>
    <legend class="mb-1 text-sm font-bold">{$LL.affinityStyle()}</legend>
    {#each styles as option (option.value)}
      <label class="flex items-center gap-2 text-sm">
        <input
          type="radio"
          name="affinity-style"
          value={option.value}
          checked={style === option.value}
          onchange={() => sendSocketEvent('affinity_style', JSON.stringify({ style: option.value }))}
          data-testid="affinity-style-{option.value}"
        />
        {option.label}
      </label>
    {/each}
  </fieldset>
  {/key}
{/snippet}

<div class="space-y-3 p-4 dark:text-gray-300" data-testid="affinity-controls">
  {#if phase === 'setup'}
    {@render styleChoice()}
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
    {@render styleChoice()}
    {#if done}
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
      disabled={voting}
      onClick={() => sendSocketEvent('affinity_confirm', '')}
      testid="affinity-confirm"
    >
      {$LL.affinityConfirm()}
    </SolidButton>
    <SolidButton
      additionalClasses="w-full"
      color="blue"
      disabled={voting}
      onClick={() => moveTo('sorting')}
      testid="affinity-back-to-sorting"
    >
      {$LL.affinityBackToSorting()}
    </SolidButton>
  {:else if phase === 'confirmed'}
    <SolidButton additionalClasses="w-full" onClick={() => moveTo('review')} testid="affinity-reopen">
      {$LL.affinityReopen()}
    </SolidButton>
  {/if}
</div>
