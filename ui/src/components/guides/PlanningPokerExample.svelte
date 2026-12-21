<script lang="ts">
  import FullSizeLink from './FullSizeLink.svelte';
  import ProductShot from '../landing/ProductShot.svelte';

  // the first round of the worked example in a game, taken by e2e/screenshots
  const picture = 'planning_poker_guide';
</script>

<figure aria-labelledby="poker-example-caption" class="my-6">
  <ProductShot
    name={picture}
    alt="A Planning Poker game with the votes revealed: a chart of the votes, low agreement, and the lowest and highest voters named to explain first"
  />
  <figcaption id="poker-example-caption" class="mt-2 text-base text-gray-600 dark:text-gray-400">
    The revealed votes of the first round in Thunderdome. Three people chose 5, and the others range from 3 to 13.
    <FullSizeLink name={picture} />
  </figcaption>
</figure>
