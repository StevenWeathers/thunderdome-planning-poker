<script lang="ts">
  import { Check } from '@lucide/svelte';
  import { appRoutes } from '../../config';
  import ProductShot from './ProductShot.svelte';
  import type { Shot } from './previews';

  interface Props {
    // trusted markup, written in the page
    title: string;
    subtitle: string;
    primaryCta?: string;
    secondaryCta?: string;
    primaryHref?: string;
    secondaryHref?: string;
    // short claims shown under the buttons
    highlights?: string[];
    shot?: Shot;
  }

  let {
    title,
    subtitle,
    primaryCta = 'Get Started',
    secondaryCta = 'Learn More',
    primaryHref = appRoutes.register,
    secondaryHref = '#features',
    highlights = [],
    shot,
  }: Props = $props();
</script>

<section class="bg-gradient-to-r from-blue-600 to-indigo-700 text-white">
  <div class="container mx-auto px-4 pt-12 {shot ? 'pb-40 sm:pb-56' : 'pb-12'}">
    <div class="max-w-4xl mx-auto text-center">
      <h1 class="text-4xl sm:text-5xl lg:text-6xl font-bold mb-6 leading-tight">
        {@html title}
      </h1>
      <p class="text-xl sm:text-2xl text-blue-100 mb-8">
        {subtitle}
      </p>
      <div class="flex flex-col sm:flex-row items-center justify-center gap-4 sm:gap-6">
        <a
          href={primaryHref}
          class="bg-white text-indigo-700 hover:bg-gray-100 font-semibold py-3 px-8 rounded-full transition duration-300 shadow-lg"
        >
          {primaryCta}
        </a>
        <a
          href={secondaryHref}
          class="bg-transparent text-white hover:bg-white/10 border border-white font-semibold py-3 px-8 rounded-full transition duration-300"
        >
          {secondaryCta}
        </a>
      </div>
      {#if highlights.length}
        <ul class="mt-8 flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-blue-100">
          {#each highlights as highlight (highlight)}
            <li class="flex items-center gap-2">
              <Check class="w-4 h-4 text-yellow-thunder" />
              {highlight}
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </div>
</section>

{#if shot}
  <div class="container mx-auto px-4 -mt-32 sm:-mt-48 relative">
    <div class="max-w-5xl mx-auto">
      <ProductShot {...shot} eager />
    </div>
  </div>
{/if}
