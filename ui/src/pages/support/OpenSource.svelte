<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import HeroSection from '../../components/landing/HeroSection.svelte';
  import FinalCTA from '../../components/landing/FinalCTA.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { onMount } from 'svelte';

  const { PathPrefix, RepoURL } = AppConfig;
  let htmlContent = $state('');

  const stats = [
    { value: '100%', label: 'of features, no paywalled edition' },
    { value: '8', label: 'languages' },
    { value: '1', label: 'binary, only PostgreSQL needed' },
    { value: '$0', label: 'to self-host everything' },
  ];

  onMount(() => {
    window.scrollTo(0, 0);
    fetch(`${PathPrefix}/content/open-source.html`)
      .then(res => res.text())
      .then(data => {
        htmlContent = data;
      });
  });
</script>

<svelte:head>
  <title>Open Source | {$LL.appName()}</title>
</svelte:head>

<main class="bg-gray-100 dark:bg-gray-900">
  <HeroSection
    title={`<span class="block bg-clip-text text-transparent bg-gradient-to-r from-yellow-thunder to-orange-500">Open Source</span>And Fully Featured`}
    subtitle="Poker planning, retrospectives, story mapping, projects, roadmaps and a wiki. Every feature ships in the open source project, so self-hosting never means settling for less."
    primaryCta="Try Thunderdome"
    primaryHref="https://thunderdome.dev"
    secondaryCta="Self-Host It"
    secondaryHref="https://github.com/StevenWeathers/thunderdome-planning-poker/blob/main/docs/INSTALLATION.md"
    highlights={['Every feature included', 'No vendor lock-in', 'Community driven']}
  />

  <div class="container mx-auto px-4 pt-12">
    <dl class="grid grid-cols-2 md:grid-cols-4 gap-4 max-w-4xl mx-auto">
      {#each stats as stat (stat.label)}
        <div
          class="rounded-2xl border border-gray-200 bg-white p-5 text-center shadow-sm dark:border-gray-700 dark:bg-gray-800"
        >
          <dt class="text-4xl font-semibold font-rajdhani text-indigo-700 dark:text-indigo-300">{stat.value}</dt>
          <dd class="text-sm text-gray-600 dark:text-gray-400">{stat.label}</dd>
        </div>
      {/each}
    </dl>
  </div>

  <PageLayout>
    {@html htmlContent}
  </PageLayout>

  <FinalCTA
    title="Ready to Bring the Thunder?"
    description="Start free on the hosted service, or run every feature on your own server."
    primaryCta="Try Thunderdome"
    primaryHref="https://thunderdome.dev"
    secondaryCta="View on GitHub"
    secondaryHref={RepoURL || 'https://github.com/StevenWeathers/thunderdome-planning-poker'}
  />
</main>
