<script lang="ts">
  import { Check, Plug, Sparkles } from '@lucide/svelte';
  import { AppConfig, appRoutes } from '../../config';
  import ProductShot from './ProductShot.svelte';
  import type { Shot } from './previews';

  interface Props {
    title: string;
    description: string;
    // the tools named, as text: their logos are their owners' marks
    tools: string[];
    // trusted markup, written in the page
    features: string[];
    shot: Shot;
  }

  let { title, description, tools, features, shot }: Props = $props();

  // self-hosted instances without subscriptions include everything
  const { SubscriptionsEnabled } = AppConfig;
</script>

<section
  class="rounded-3xl bg-gradient-to-br from-slate-900 to-indigo-950 text-white p-8 md:p-12 shadow-xl"
  aria-labelledby="integrations-title"
>
  <div class="flex flex-col lg:flex-row items-center gap-10 lg:gap-16">
    <div class="lg:w-5/12">
      <p class="inline-flex items-center gap-2 mb-4 text-sm font-semibold uppercase tracking-wider text-yellow-thunder">
        <Plug class="w-4 h-4" />
        Integrations
      </p>
      <h2 id="integrations-title" class="text-4xl font-semibold font-rajdhani uppercase mb-4">{title}</h2>
      <p class="text-lg text-indigo-100 mb-6">{description}</p>
      <ul class="flex flex-wrap gap-2 mb-6" aria-label="Connected tools">
        {#each tools as tool (tool)}
          <li class="rounded-full border border-white/20 bg-white/10 px-3 py-1 text-sm font-semibold">{tool}</li>
        {/each}
      </ul>
      <ul class="space-y-3 text-indigo-50">
        {#each features as feature (feature)}
          <li class="flex items-start gap-3">
            <Check class="mt-0.5 w-5 h-5 flex-shrink-0 text-green-300" />
            <span>{@html feature}</span>
          </li>
        {/each}
      </ul>
      {#if SubscriptionsEnabled}
        <a
          href={appRoutes.subscriptionPricing}
          class="mt-6 inline-flex items-center gap-1 rounded-full bg-white/15 px-3 py-1 text-sm font-semibold hover:bg-white/25"
        >
          <Sparkles class="w-4 h-4" />
          Included with every paid plan
        </a>
      {/if}
    </div>
    <div class="w-full lg:w-7/12">
      <ProductShot {...shot} />
    </div>
  </div>
</section>
