<script lang="ts">
  import { Check, Sparkles } from '@lucide/svelte';
  import ProductShot from './ProductShot.svelte';
  import type { Shot } from './previews';

  interface Props {
    title: string;
    description: string;
    // trusted markup, written in the page
    features: string[];
    shot: Shot;
    // alternates the side the picture is on
    index?: number;
    // a short note shown above the title, such as the plans that include the feature
    badge?: string;
    badgeHref?: string;
    cta?: { label: string; href: string };
  }

  let { title, description, features, shot, index = 0, badge, badgeHref, cta }: Props = $props();

  const reverse = $derived(index % 2 === 1);
</script>

<section class="flex flex-col items-center gap-10 lg:gap-16 {reverse ? 'md:flex-row-reverse' : 'md:flex-row'}">
  <div class="md:w-5/12">
    <div class="title-line bg-yellow-thunder"></div>
    {#if badge}
      <svelte:element
        this={badgeHref ? 'a' : 'p'}
        href={badgeHref}
        class="inline-flex items-center gap-1 mb-3 rounded-full bg-indigo-100 px-3 py-1 text-sm font-semibold text-indigo-700 dark:bg-indigo-900/50 dark:text-indigo-200 {badgeHref
          ? 'hover:underline'
          : ''}"
      >
        <Sparkles class="w-4 h-4" />
        {badge}
      </svelte:element>
    {/if}
    <h3 class="text-4xl font-semibold font-rajdhani uppercase dark:text-white mb-4">
      {title}
    </h3>
    <p class="text-lg text-gray-600 dark:text-gray-400 mb-6">
      {description}
    </p>
    <ul class="space-y-3 text-gray-700 dark:text-gray-300">
      {#each features as feature (feature)}
        <li class="flex items-start gap-3">
          <span
            class="mt-0.5 flex-shrink-0 w-5 h-5 flex items-center justify-center rounded-full bg-indigo-100 text-indigo-600 dark:bg-indigo-900/60 dark:text-indigo-300"
          >
            <Check class="w-3.5 h-3.5" />
          </span>
          <span>{@html feature}</span>
        </li>
      {/each}
    </ul>
    {#if cta}
      <a
        href={cta.href}
        class="mt-8 inline-flex items-center rounded-full bg-indigo-600 px-6 py-2.5 font-semibold text-white shadow hover:bg-indigo-700 transition duration-300"
      >
        {cta.label}
      </a>
    {/if}
  </div>
  <div class="w-full md:w-7/12">
    <ProductShot {...shot} />
  </div>
</section>
