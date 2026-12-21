<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import { guidePath, guides } from '../../components/guides/guides';
  import { previewSources } from '../../components/landing/previews';
  import LL from '../../i18n/i18n-svelte';

  onMount(() => window.scrollTo(0, 0));
</script>

<svelte:head>
  <title>Agile Guides | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div lang="en" dir="ltr" class="mx-auto max-w-4xl" data-testid="guide-index">
    <h1 class="text-4xl md:text-5xl font-semibold font-rajdhani uppercase text-gray-900 dark:text-white">
      Agile Guides
    </h1>
    <p class="mt-4 text-xl text-gray-600 dark:text-gray-400">
      What each practice is, when to use it, how to run it step by step, and the pitfalls to avoid.
    </p>
    <ul class="mt-8 grid gap-4 sm:grid-cols-2">
      {#each guides as guide (guide.slug)}
        {@const picture = previewSources(guide.picture)}
        <li>
          <a
            href={guidePath(guide.slug)}
            class="block h-full rounded-2xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 overflow-hidden shadow-sm transition hover:border-indigo-300 hover:shadow-md dark:hover:border-indigo-500"
          >
            <img class="aspect-video w-full object-cover object-left-top dark:hidden" src={picture.light} alt="" />
            <img class="aspect-video w-full object-cover object-left-top hidden dark:block" src={picture.dark} alt="" />
            <span class="block px-5 pt-4 text-2xl font-semibold font-rajdhani uppercase text-gray-900 dark:text-white">
              {guide.title}
            </span>
            <span class="mt-2 block px-5 pb-5 text-gray-600 dark:text-gray-400">{guide.summary}</span>
          </a>
        </li>
      {/each}
    </ul>
  </div>
</PageLayout>
