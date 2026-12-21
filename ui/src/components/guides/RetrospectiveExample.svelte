<script lang="ts">
  import FullSizeLink from './FullSizeLink.svelte';
  import ProductShot from '../landing/ProductShot.svelte';

  // the theme of the worked example in a retro, taken by e2e/screenshots
  const picture = 'retrospective_guide';
</script>

<figure aria-labelledby="retro-example-caption" class="my-6">
  <ProductShot
    name={picture}
    alt="A retrospective in its discuss phase: the most voted theme with its feedback, and action items with their owners and due dates"
  />
  <figcaption id="retro-example-caption" class="mt-2 text-base text-gray-600 dark:text-gray-400">
    The most voted theme in Thunderdome, with the action item that came out of it, its owner and its due date.
    <FullSizeLink name={picture} />
  </figcaption>
</figure>
