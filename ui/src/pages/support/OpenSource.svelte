<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import HeroSection from '../../components/landing/HeroSection.svelte';
  import FinalCTA from '../../components/landing/FinalCTA.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { onMount } from 'svelte';

  const { PathPrefix, RepoURL, SubscriptionsEnabled } = AppConfig;
  let htmlContent = $state('');

  onMount(() => {
    window.scrollTo(0, 0);
    fetch(`${PathPrefix}/content/open-source_20261220.html`)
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
    subtitle="Planning Poker, retrospectives, story mapping, projects, roadmaps and a wiki. Every feature ships in the open source project, so self-hosting never means settling for less."
    primaryCta="Try Thunderdome"
    primaryHref="https://thunderdome.dev"
    secondaryCta="Self-Host It"
    secondaryHref="https://github.com/StevenWeathers/thunderdome-planning-poker/blob/main/docs/INSTALLATION.md"
    highlights={['Every feature included', 'No vendor lock-in', 'Community driven']}
  />

  <PageLayout>
    {@html htmlContent}

    {#if SubscriptionsEnabled}
      <p class="my-8 text-center">
        <a
          href={appRoutes.selfHosting}
          class="inline-block bg-indigo-600 hover:bg-indigo-700 text-white font-semibold py-3 px-8 rounded-full transition duration-300 shadow-lg"
        >
          {$LL.selfHostingExplore()}
        </a>
      </p>
    {/if}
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
