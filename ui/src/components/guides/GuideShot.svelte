<script lang="ts">
  import type { Snippet } from 'svelte';
  import FullSizeLink from './FullSizeLink.svelte';
  import ProductShot from '../landing/ProductShot.svelte';

  // a worked example on the real screen, taken by e2e/screenshots
  interface Props {
    name: string;
    alt: string;
    children: Snippet;
  }

  let { name, alt, children }: Props = $props();
</script>

<figure aria-labelledby="{name}-caption" class="my-6">
  <ProductShot {name} {alt} />
  <figcaption id="{name}-caption" class="mt-2 text-base text-gray-600 dark:text-gray-400">
    {@render children()}
    <FullSizeLink {name} />
  </figcaption>
</figure>
