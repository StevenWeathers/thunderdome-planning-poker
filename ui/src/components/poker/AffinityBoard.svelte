<script lang="ts">
  import { dndzone, SHADOW_ITEM_MARKER_PROPERTY_NAME, SOURCES, TRIGGERS } from 'svelte-dnd-action';
  import { onDestroy, onMount, tick } from 'svelte';
  import { ExternalLink, Swords } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import Badge from '../global/Badge.svelte';
  import ViewStory from './ViewStory.svelte';
  import { createClaimSender, type ClaimHolder } from '../../claims.svelte';
  import { affinityColumns, boardCards, columnOf, UNSIZED } from './affinity';
  import { announceStoryMove, localizeDndAria } from '../storyboard/dndAria';

  import type { PokerStory, PokerUser } from '../../types/poker';

  interface Props {
    plans: Array<PokerStory>;
    points: Array<string>;
    users?: Array<PokerUser>;
    /** whether the person may move cards in this phase */
    canMove?: boolean;
    /** false while sorting in turns, which can't take a card back */
    canUnsize?: boolean;
    /** set while the facilitator may put a card to a vote */
    onVote?: (storyId: string) => void;
    /** who else is moving which card */
    holders?: Record<string, ClaimHolder>;
    onMove: (storyId: string, column: string) => void;
    onHold: (storyId: string, holding: boolean) => void;
  }

  let { plans, points, users = [], canMove = false, canUnsize = true, onVote, holders = {}, onMove, onHold }: Props = $props();

  let columns = $derived(affinityColumns(points));
  // what the drag and drop library has arranged during a drag, which moves by others must not rebuild under it
  let dragged: Record<string, PokerStory[]> | null = $state(null);
  let cards = $derived(dragged ?? boardCards(plans, columns));
  let board: HTMLElement | undefined = $state();
  let viewing: PokerStory | null = $state(null);

  const columnLabel = (column: string) => (column === UNSIZED ? $LL.affinityUnsized() : column);

  const holderName = (storyId: string) => users.find(u => u.id === holders[storyId]?.userId)?.name;

  // the card is claimed for as long as it is dragged, so others see it held and can't move it
  const claim = createClaimSender((storyId, holding) => onHold(storyId, holding));
  onDestroy(() => claim.end());
  onMount(() => localizeDndAria($LL));

  // the column a keyboard drag has reached, sent only once the card is dropped so that those passed on the way don't
  // count as moves
  let reached: string | null = null;

  /** sends where a card was dropped, unless it is where it started or someone else took hold of it */
  function drop(storyId: string, column: string) {
    const story = plans.find(p => p.id === storyId);
    if (story && !holders[storyId] && columnOf(story, columns) !== column && (canUnsize || column !== UNSIZED)) {
      onMove(storyId, column);
    }
  }

  function endDrag() {
    dragged = null;
    reached = null;
    claim.end();
  }

  function consider(column: string, e: CustomEvent) {
    const { id, trigger } = e.detail.info;
    // keyboard drags end with a consider event rather than a finalize
    if (trigger === TRIGGERS.DRAG_STOPPED) {
      if (reached !== null) {
        drop(id, reached);
      }
      endDrag();
      return;
    }
    dragged = { ...cards, [column]: e.detail.items };
    if (trigger === TRIGGERS.DRAG_STARTED && !holders[id]) {
      claim.start(id);
    }
  }

  function finalize(column: string, e: CustomEvent) {
    const storyId = e.detail.info.id;
    const landed = e.detail.items.some((s: PokerStory) => s.id === storyId);
    dragged = { ...cards, [column]: e.detail.items };
    // keyboard drags finalize on every move and carry on afterwards
    if (e.detail.info.source === SOURCES.KEYBOARD) {
      if (landed) {
        reached = column;
      }
      return;
    }
    if (landed) {
      drop(storyId, column);
    }
    endDrag();
  }

  // the card's list is in another column after a move, so focus follows it and the move is said aloud
  async function moveFromList(story: PokerStory, column: string) {
    onMove(story.id, column);
    announceStoryMove($LL.storyboardDndMovedToEnd({ item: story.name, zone: columnLabel(column) }));
    await tick();
    board?.querySelector<HTMLSelectElement>(`[data-storyid="${story.id}"] select`)?.focus();
  }

  // the drag library can't leave out single cards, so a held one keeps the press to itself
  const keepHeld = (held: boolean) => (e: Event) => {
    if (held) {
      e.stopPropagation();
    }
  };
</script>

{#snippet card(story: PokerStory, column: string)}
  {@const held = !!holders[story.id]}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    onmousedown={keepHeld(held)}
    ontouchstart={keepHeld(held)}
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
    {#if story.contested}
      <p
        class="mt-1 flex items-center gap-1 text-xs font-semibold text-purple-700 dark:text-purple-300"
        data-testid="affinity-card-contested"
      >
        <Swords class="h-3 w-3" aria-hidden="true" />
        {$LL.affinityContested()}
      </p>
    {/if}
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
        onchange={e => moveFromList(story, e.currentTarget.value)}
      >
        {#each [UNSIZED, ...columns] as target (target)}
          <option value={target} disabled={!canUnsize && target === UNSIZED}>{columnLabel(target)}</option>
        {/each}
      </select>
    {/if}
    {#if onVote}
      <button
        type="button"
        class="mt-2 text-sm font-semibold text-blue-700 underline dark:text-sky-400"
        aria-label={$LL.affinityVoteOnCard({ name: story.name })}
        onmousedown={e => e.stopPropagation()}
        ontouchstart={e => e.stopPropagation()}
        onkeydown={e => e.stopPropagation()}
        onclick={() => onVote(story.id)}
        data-testid="affinity-card-vote"
      >
        {$LL.affinityVote()}
      </button>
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
        data-shadow={(story as PokerStory & Record<string, unknown>)[SHADOW_ITEM_MARKER_PROPERTY_NAME]}
      >
        {@render card(story, column)}
      </div>
    {/each}
  </div>
{/snippet}

<div class="mb-4" bind:this={board} data-testid="affinity-board">
  <section class="mb-4 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800">
    <h3 class="mb-2 font-rajdhani text-2xl font-semibold uppercase dark:text-white">
      {$LL.affinityUnsized()}
      <span class="text-gray-500 dark:text-gray-400" data-testid="affinity-unsized-count">
        {cards[UNSIZED]?.length ?? 0}
      </span>
    </h3>
    {@render zone(UNSIZED, 'flex min-h-24 flex-wrap items-start gap-2 rounded')}
  </section>

  <!-- wide scales wrap onto more rows, so every column is in view -->
  <div class="grid grid-cols-[repeat(auto-fill,minmax(10rem,1fr))] gap-3">
    {#each columns as column (column)}
      <section class="flex min-w-0 flex-col rounded-lg bg-gray-200 p-2 dark:bg-gray-800">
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
    storyId={viewing.id}
  />
{/if}
