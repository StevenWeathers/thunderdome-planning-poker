<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import GuideTiles from '../../components/guides/GuideTiles.svelte';
  import { guidePath, guidesIn, listedCategories } from '../../components/guides/guides';
  import LL from '../../i18n/i18n-svelte';

  onMount(() => window.scrollTo(0, 0));
</script>

<svelte:head>
  <title>Guides | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div lang="en" dir="ltr" class="mx-auto max-w-4xl" data-testid="guide-index">
    <h1 class="text-4xl md:text-5xl font-semibold font-rajdhani uppercase text-gray-900 dark:text-white">
      Guides
    </h1>
    <p class="mt-4 text-xl text-gray-600 dark:text-gray-400">
      What each practice is, when to use it, how to run it step by step, and the pitfalls to avoid.
    </p>
    {#each listedCategories as category (category.slug)}
      <section class="mt-10" aria-labelledby="category-{category.slug}">
        <h2 id="category-{category.slug}" class="text-3xl font-semibold font-rajdhani uppercase">
          <a href={guidePath(category.slug)} class="text-gray-900 dark:text-white hover:underline">{category.title}</a>
        </h2>
        <GuideTiles guides={guidesIn(category.slug)} />
      </section>
    {/each}
  </div>
</PageLayout>
