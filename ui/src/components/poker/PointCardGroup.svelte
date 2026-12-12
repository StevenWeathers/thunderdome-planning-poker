<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { dir } from '../../stores';
  import PointCard from './PointCard.svelte';

  interface Props {
    points: string[];
    vote?: string;
    isLocked?: boolean;
    onVote: (point: string) => void;
    onRetract: () => void;
  }

  let { points, vote = '', isLocked = true, onVote, onRetract }: Props = $props();

  let group: HTMLDivElement | undefined = $state();
  let focusedIndex = $state(0);

  // the voted card is the tab stop, otherwise the one last focused
  let tabStop = $derived.by(() => {
    const voted = points.indexOf(vote);
    return voted >= 0 ? voted : Math.min(focusedIndex, points.length - 1);
  });

  // read from the page when needed: a list kept by position goes stale when the deck changes after the cards show
  function cards() {
    return Array.from(group?.querySelectorAll<HTMLButtonElement>('[role="radio"]') ?? []);
  }

  export function focusFirst() {
    focusedIndex = 0;
    cards()[0]?.focus();
  }

  function move(index: number) {
    const all = cards();
    const next = (index + all.length) % all.length;
    focusedIndex = next;
    all[next]?.focus();
  }

  // the cards wrap into rows, so up and down go to the card above or below, which is the nearest across in the next row
  function moveRow(index: number, direction: 1 | -1) {
    const all = cards();
    const from = all[index]?.getBoundingClientRect();
    if (!from) {
      return;
    }

    const others = all
      .map((element, position) => ({ position, rect: element.getBoundingClientRect() }))
      .filter(({ rect }) => (direction === 1 ? rect.top > from.top + 1 : rect.top < from.top - 1));
    if (others.length === 0) {
      return;
    }

    const rowTop = direction === 1 ? Math.min(...others.map(o => o.rect.top)) : Math.max(...others.map(o => o.rect.top));
    const row = others.filter(({ rect }) => Math.abs(rect.top - rowTop) <= 1);
    const nearest = row.reduce((best, o) =>
      Math.abs(o.rect.left - from.left) < Math.abs(best.rect.left - from.left) ? o : best,
    );
    move(nearest.position);
  }

  function handleKeydown(event: KeyboardEvent, index: number) {
    const forward = $dir === 'rtl' ? 'ArrowLeft' : 'ArrowRight';
    const backward = $dir === 'rtl' ? 'ArrowRight' : 'ArrowLeft';
    switch (event.key) {
      case forward:
        event.preventDefault();
        move(index + 1);
        break;
      case backward:
        event.preventDefault();
        move(index - 1);
        break;
      case 'ArrowDown':
        event.preventDefault();
        moveRow(index, 1);
        break;
      case 'ArrowUp':
        event.preventDefault();
        moveRow(index, -1);
        break;
      case 'Home':
        event.preventDefault();
        move(0);
        break;
      case 'End':
        event.preventDefault();
        move(cards().length - 1);
        break;
      case 'Escape':
        if (!isLocked && vote !== '') {
          event.preventDefault();
          onRetract();
        }
        break;
    }
  }
</script>

<div
  bind:this={group}
  role="radiogroup"
  aria-label={$LL.pointCardsLabel()}
  class="fixed inset-x-0 bottom-0 z-30 flex flex-nowrap overflow-x-auto bg-white px-2 pt-3 shadow-[0_-2px_8px_rgba(0,0,0,0.2)] dark:bg-gray-800 md:static md:z-auto md:-mx-2 md:mb-4 md:flex-wrap md:overflow-visible md:bg-transparent md:px-0 md:pt-0 md:shadow-none lg:mb-6 dark:md:bg-transparent"
  data-testid="pointCardGroup"
>
  {#each points as point, index (point)}
    <div class="w-16 shrink-0 px-1 mb-3 md:w-[12.5%] md:shrink md:px-2 md:mb-4" onfocusin={() => (focusedIndex = index)}>
      <PointCard
        {point}
        active={vote === point}
        {isLocked}
        tabindex={index === tabStop ? 0 : -1}
        {onVote}
        {onRetract}
        onKeydown={event => handleKeydown(event, index)}
      />
    </div>
  {/each}
</div>
