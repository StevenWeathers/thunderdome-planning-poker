<script lang="ts">
  import { onMount } from 'svelte';
  import type { Snippet } from 'svelte';
  import PageLayout from '../PageLayout.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { guidePath, guides } from './guides';

  // every guide has the same sections, in the same order
  interface Props {
    slug: string;
    title: string;
    intro: string;
    // a guide stays readable with its feature off, but offers no way into it
    featureEnabled: boolean;
    cta: { title: string; text: string; label: string; href: string };
    whatItIs: Snippet;
    whenAndWho: Snippet;
    process: Snippet;
    example?: { title: string; content: Snippet };
    why: Snippet;
    bestPractices: Snippet;
    pitfalls: Snippet;
    inThunderdome: Snippet;
  }

  let {
    slug,
    title,
    intro,
    featureEnabled,
    cta,
    whatItIs,
    whenAndWho,
    process,
    example,
    why,
    bestPractices,
    pitfalls,
    inThunderdome,
  }: Props = $props();

  const sections = $derived(
    [
      { id: 'what-it-is', title: 'What it is', content: whatItIs },
      { id: 'when-and-who', title: 'When to use it, and who to invite', content: whenAndWho },
      { id: 'process', title: 'The process, step by step', content: process },
      example && { id: 'example', title: example.title, content: example.content },
      { id: 'why', title: 'Why teams do it', content: why },
      { id: 'best-practices', title: 'Best practices', content: bestPractices },
      { id: 'pitfalls', title: 'Common pitfalls', content: pitfalls },
      featureEnabled && { id: 'in-thunderdome', title: 'Running it in Thunderdome', content: inThunderdome },
    ].filter(section => !!section),
  );

  // the others of its category, as all of them would be a long list
  const related = $derived.by(() => {
    const category = guides.find(guide => guide.slug === slug)?.category;
    return guides.filter(guide => guide.category === category && guide.slug !== slug);
  });

  const linkClasses = 'text-indigo-600 dark:text-indigo-400 hover:underline';
  const proseClasses = [
    'text-lg leading-relaxed text-gray-700 dark:text-gray-300',
    '[&_p]:my-4 [&_li]:my-2 [&_ul]:my-4 [&_ul]:list-disc [&_ul]:ps-6 [&_ol]:my-4 [&_ol]:list-decimal [&_ol]:ps-6',
    '[&_h3]:mt-8 [&_h3]:mb-2 [&_h3]:text-xl [&_h3]:font-semibold [&_h3]:text-gray-900 dark:[&_h3]:text-white',
    '[&_strong]:text-gray-900 dark:[&_strong]:text-white',
    // text keeps a readable width, while a diagram may use the whole column
    '[&>:not(figure)]:max-w-3xl',
  ].join(' ');

  // the page loads after the browser has looked for the section a link names
  onMount(() => {
    const section = document.getElementById(window.location.hash.slice(1));
    if (section) {
      section.scrollIntoView();
    } else {
      window.scrollTo(0, 0);
    }
  });
</script>

<svelte:head>
  <title>{title} Guide | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <article lang="en" dir="ltr" class="mx-auto max-w-6xl">
    <header class="mb-8 max-w-3xl">
      <a href={appRoutes.guides} class={linkClasses}>Guides</a>
      <h1 class="mt-2 text-4xl md:text-5xl font-semibold font-rajdhani uppercase text-gray-900 dark:text-white">
        {title}
      </h1>
      <p class="mt-4 text-xl text-gray-600 dark:text-gray-400">{intro}</p>
    </header>

    <div class="lg:grid lg:grid-cols-[16rem_minmax(0,1fr)] lg:gap-12">
      <aside class="mb-8 lg:mb-0">
        <nav
          aria-labelledby="guide-contents"
          class="rounded-lg border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 p-4 lg:sticky lg:top-4"
        >
          <p id="guide-contents" class="mb-2 font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
            On this page
          </p>
          <ol class="space-y-1">
            {#each sections as section (section.id)}
              <li><a href="#{section.id}" class={linkClasses}>{section.title}</a></li>
            {/each}
          </ol>
        </nav>
      </aside>

      <div class="min-w-0">
        {#each sections as section (section.id)}
          <section class="mb-10" aria-labelledby={section.id}>
            <h2
              id={section.id}
              class="scroll-mt-4 text-3xl font-semibold font-rajdhani uppercase text-gray-900 dark:text-white"
            >
              {section.title}
            </h2>
            <div class={proseClasses}>
              {@render section.content()}
            </div>
          </section>
        {/each}

        {#if related.length > 0}
          <section class="mb-10 max-w-3xl" aria-labelledby="related-guides">
            <h2 id="related-guides" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
              Related guides
            </h2>
            <ul class="mt-2 space-y-1">
              {#each related as guide (guide.slug)}
                <li><a href={guidePath(guide.slug)} class={linkClasses}>{guide.title}</a></li>
              {/each}
            </ul>
          </section>
        {/if}

        {#if featureEnabled}
          <div class="max-w-3xl rounded-2xl bg-gradient-to-r from-indigo-600 to-blue-700 p-8 text-center text-white">
            <p class="text-3xl font-semibold font-rajdhani uppercase">{cta.title}</p>
            <p class="mt-2 text-lg text-indigo-100">{cta.text}</p>
            <a
              href={cta.href}
              class="mt-6 inline-block rounded-full bg-white px-8 py-3 font-semibold text-indigo-700 shadow-lg hover:bg-gray-100"
            >
              {cta.label}
            </a>
          </div>
        {/if}
      </div>
    </div>
  </article>
</PageLayout>
