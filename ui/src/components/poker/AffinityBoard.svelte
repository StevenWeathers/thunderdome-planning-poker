<script lang="ts">
  import { dndzone, SHADOW_ITEM_MARKER_PROPERTY_NAME, SOURCES, TRIGGERS } from 'svelte-dnd-action';
  import { onDestroy, onMount } from 'svelte';
  import { ExternalLink } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import Badge from '../global/Badge.svelte';
  import ViewStory from './ViewStory.svelte';
  import { createClaimSender, type ClaimHolder } from '../../claims.svelte';
  import { affinityColumns, boardCards, columnOf, UNSIZED } from './affinity';
  import { localizeDndAria } from '../storyboard/dndAria';

  import type { PokerStory, PokerUser } from '../../types/poker';

  interface Props {
    plans: Array<PokerStory>;
    points: Array<string>;
    users?: Array<PokerUser>;
    /** whether the person may move cards in this phase */
    canMove?: boolean;
    /** who else is moving which card */
    holders?: Record<string, ClaimHolder>;
    onMove: (storyId: string, column: string) => void;
    onHold: (storyId: string, holding: boolean) => void;
  }

  let { plans, points, users = [], canMove = false, holders = {}, onMove, onHold }: Props = $props();

  let columns = $derived(affinityColumns(points));
  // a copy the drag and drop library rearranges while a card is dragged, redone when the stories change
  let cards = $derived(boardCards(plans, columns));
  let viewing: PokerStory | null = $state(null);

  const columnLabel = (column: string) => (column === UNSIZED ? $LL.affinityUnsized() : column);

  const holderName = (storyId: string) => users.find(u => u.id === holders[storyId]?.userId)?.name;

  // the card is claimed for as long as it is dragged, so others see it held and can't move it
  const claim = createClaimSender((storyId, holding) => onHold(storyId, holding));
  onDestroy(() => claim.end());
  onMount(() => localizeDndAria($LL));

  function consider(column: string, e: CustomEvent) {
    cards = { ...cards, [column]: e.detail.items };
    // keyboard drags end with a consider event rather than a finalize
    if (e.detail.info.trigger === TRIGGERS.DRAG_STOPPED) {
      claim.end();
    } else if (e.detail.info.trigger === TRIGGERS.DRAG_STARTED && !holders[e.detail.info.id]) {
      claim.start(e.detail.info.id);
    }
  }

  function finalize(column: string, e: CustomEvent) {
    const storyId = e.detail.info.id;
    cards = { ...cards, [column]: e.detail.items };

    const story = plans.find(p => p.id === storyId);
    if (story && e.detail.items.some((s: PokerStory) => s.id === storyId) && columnOf(story, columns) !== column) {
      onMove(storyId, column);
    }
    // keyboard drags finalize on every move and carry on afterwards
    if (e.detail.info.source !== SOURCES.KEYBOARD) {
      claim.end();
    }
  }
</script>

{#snippet card(story: PokerStory, column: string)}
  {@const held = !!holders[story.id]}
  <div
    class="rounded border bg-white p-2 text-sm shadow dark:bg-gray-700 dark:text-white {held
      ? 'border-amber-500 opacity-70'
      : 'border-gray-200 dark:border-gray-600'} {canMove && !held ? 'cursor-grab' : ''}"
  >
    <div class="mb-1 flex flex-wrap items-center gap-1">
      <Badge label={story.type} />
      {#if story.referenceId}<span class="font-semibold">[{story.referenceId}]</span>{/if}
      {#if story.link}
        <a href={story.link} target="_blank" class="text-blue-800 dark:text-sky-400" aria-label={$LL.planLink()} onkeydown={e => e.stopPropagation()}>
          <ExternalLink class="h-4 w-4" />
        </a>
      {/if}
    </div>
    <button
      type="button"
      class="block w-full break-words text-start font-semibold hover:underline"
      onclick={() => (viewing = story)}
      onkeydown={e => e.stopPropagation()}
      data-testid="affinity-card-name"
    >
      {story.name}
    </button>
    {#if held}
      <p class="mt-1 text-xs text-amber-700 dark:text-amber-400" data-testid="affinity-card-held">
        {holderName(story.id) ? $LL.affinityHeldBy({ name: holderName(story.id)! }) : $LL.affinityHeld()}
      </p>
    {/if}
    {#if canMove}
      <!-- moving without dragging, which is easier on a phone and across a wide scale -->
      <select
        class="mt-2 w-full rounded border border-gray-300 bg-white py-1 ps-1 text-sm text-gray-700 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200"
        aria-label={$LL.affinityMoveCard({ name: story.name })}
        data-testid="affinity-card-move"
        disabled={held}
        value={column}
        onmousedown={e => e.stopPropagation()}
        ontouchstart={e => e.stopPropagation()}
        onkeydown={e => e.stopPropagation()}
        onchange={e => onMove(story.id, e.currentTarget.value)}
      >
        {#each [UNSIZED, ...columns] as target (target)}
          <option value={target}>{columnLabel(target)}</option>
        {/each}
      </select>
    {/if}
  </div>
{/snippet}

{#snippet zone(column: string, classes: string)}
  <div
    class={classes}
    use:dndzone={{
      items: cards[column] ?? [],
      type: 'affinity',
      dragDisabled: !canMove,
      delayTouchStart: 250,
      dropTargetStyle: {},
      dropTargetClasses: ['outline', 'outline-2', 'outline-indigo-500', 'dark:outline-yellow-400'],
    }}
    onconsider={e => consider(column, e)}
    onfinalize={e => finalize(column, e)}
    aria-label={columnLabel(column)}
    data-testid="affinity-zone"
    data-column={column}
  >
    {#each cards[column] ?? [] as story (story.id)}
      <div
        class={column === UNSIZED ? 'w-48' : ''}
        aria-label={story.name}
        data-testid="affinity-card"
        data-storyid={story.id}
        data-shadow={(story as any)[SHADOW_ITEM_MARKER_PROPERTY_NAME]}
      >
        {@render card(story, column)}
      </div>
    {/each}
  </div>
{/snippet}

<div class="mb-4" data-testid="affinity-board">
  <section class="mb-4 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800">
    <h3 class="mb-2 font-rajdhani text-2xl font-semibold uppercase dark:text-white">
      {$LL.affinityUnsized()}
      <span class="text-gray-500 dark:text-gray-400" data-testid="affinity-unsized-count">
        {cards[UNSIZED]?.length ?? 0}
      </span>
    </h3>
    {@render zone(UNSIZED, 'flex min-h-24 flex-wrap items-start gap-2 rounded')}
  </section>

  <!-- wide scales scroll sideways -->
  <div class="flex gap-3 overflow-x-auto pb-2">
    {#each columns as column (column)}
      <section class="flex w-48 shrink-0 flex-col rounded-lg bg-gray-200 p-2 dark:bg-gray-800">
        <h3 class="mb-2 text-center font-rajdhani text-2xl font-semibold dark:text-white">{column}</h3>
        {@render zone(column, 'flex min-h-40 flex-1 flex-col gap-2 rounded')}
      </section>
    {/each}
  </div>
</div>

{#if viewing}
  <ViewStory
    togglePlanView={() => (viewing = null)}
    planName={viewing.name}
    planType={viewing.type}
    referenceId={viewing.referenceId}
    planLink={viewing.link}
    description={viewing.description}
    acceptanceCriteria={viewing.acceptanceCriteria}
    priority={viewing.priority}
  />
{/if}
