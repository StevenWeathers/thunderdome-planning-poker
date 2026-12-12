<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { dir } from '../../stores';
  import PointCard from './PointCard.svelte';
  import { keyForCardIndex } from './pokerShortcuts';

  interface Props {
    points: string[];
    vote?: string;
    isLocked?: boolean;
    onVote: (point: string) => void;
    onRetract: () => void;
  }

  let { points, vote = '', isLocked = true, onVote, onRetract }: Props = $props();

  let elements: HTMLButtonElement[] = $state([]);
  let focusedIndex = $state(0);

  // the voted card is the tab stop, otherwise the one last focused
  let tabStop = $derived.by(() => {
    const voted = points.indexOf(vote);
    return voted >= 0 ? voted : Math.min(focusedIndex, points.length - 1);
  });

  export function focusFirst() {
    focusedIndex = 0;
    elements[0]?.focus();
  }

  function move(index: number) {
    const next = (index + points.length) % points.length;
    focusedIndex = next;
    elements[next]?.focus();
  }

  function handleKeydown(event: KeyboardEvent, index: number) {
    const forward = $dir === 'rtl' ? 'ArrowLeft' : 'ArrowRight';
    const backward = $dir === 'rtl' ? 'ArrowRight' : 'ArrowLeft';
    switch (event.key) {
      case forward:
      case 'ArrowDown':
        event.preventDefault();
        move(index + 1);
        break;
      case backward:
      case 'ArrowUp':
        event.preventDefault();
        move(index - 1);
        break;
      case 'Home':
        event.preventDefault();
        move(0);
        break;
      case 'End':
        event.preventDefault();
        move(points.length - 1);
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
  role="radiogroup"
  aria-label={$LL.pointCardsLabel()}
  class="flex flex-wrap mb-4 -mx-2 lg:mb-6"
  data-testid="pointCardGroup"
>
  {#each points as point, index (point)}
    <div class="w-1/4 md:w-1/6 px-2 mb-4" onfocusin={() => (focusedIndex = index)}>
      <PointCard
        {point}
        active={vote === point}
        {isLocked}
        shortcut={keyForCardIndex(index)}
        tabindex={index === tabStop ? 0 : -1}
        bind:element={elements[index]}
        {onVote}
        {onRetract}
        onKeydown={event => handleKeydown(event, index)}
      />
    </div>
  {/each}
</div>
