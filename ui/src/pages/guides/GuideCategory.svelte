<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import GuideTiles from '../../components/guides/GuideTiles.svelte';
  import { categories, guidesIn } from '../../components/guides/guides';
  import type { CategorySlug } from '../../components/guides/guides';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    slug: CategorySlug;
  }

  let { slug }: Props = $props();

  const category = $derived(categories.find(c => c.slug === slug)!);

  // going from one category to another keeps this page, so reading the slug here goes back to the top on each
  $effect(() => {
    if (slug) window.scrollTo(0, 0);
  });
</script>

<svelte:head>
  <title>{category.title} Guides | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div lang="en" dir="ltr" class="mx-auto max-w-4xl" data-testid="guide-category">
    <a href={appRoutes.guides} class="text-indigo-600 dark:text-indigo-400 hover:underline">Guides</a>
    <h1 class="mt-2 text-4xl md:text-5xl font-semibold font-rajdhani uppercase text-gray-900 dark:text-white">
      {category.title}
    </h1>
    <p class="mt-4 text-xl text-gray-600 dark:text-gray-400">{category.intro}</p>
    <div class="mt-8">
      <GuideTiles guides={guidesIn(slug)} />
    </div>
  </div>
</PageLayout>
