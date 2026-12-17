<script lang="ts">
  import { onMount } from 'svelte';
  import HeroSection from '../components/landing/HeroSection.svelte';
  import FeatureSection from '../components/landing/FeatureSection.svelte';
  import FinalCTA from '../components/landing/FinalCTA.svelte';
  import { AppConfig, appRoutes } from '../config';
  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import type { Shot } from '../components/landing/previews';

  onMount(() => window.scrollTo(0, 0));

  // each feature is listed only where the instance has it enabled
  const { FeaturePoker, FeatureRetro, FeatureStoryboard, FeatureProject, FeatureHealthCheck, FeatureWiki, SubscriptionsEnabled } =
    AppConfig;

  interface Section {
    id: string;
    title: string;
    description: string;
    features: string[];
    shot: Shot;
  }

  const sections: Section[] = $derived(
    [
      {
        id: 'ceremonies',
        title: $LL.teamsLandingCeremoniesTitle(),
        description: $LL.teamsLandingCeremoniesDescription(),
        features: [
          FeaturePoker && $LL.teamsLandingCeremoniesPoker(),
          FeatureRetro && $LL.teamsLandingCeremoniesRetro(),
          FeatureStoryboard && $LL.teamsLandingCeremoniesStoryboard(),
        ].filter(Boolean) as string[],
        shot: { name: 'retro_results', alt: $LL.teamsLandingCeremoniesAlt() },
      },
      {
        id: 'sync',
        title: $LL.teamsLandingSyncTitle(),
        description: $LL.teamsLandingSyncDescription(),
        features: [
          $LL.teamsLandingSyncCheckins(),
          FeatureHealthCheck && $LL.teamsLandingSyncHealth(),
          FeatureWiki && $LL.teamsLandingSyncWiki(),
        ].filter(Boolean) as string[],
        shot: { name: 'team_checkins', alt: $LL.teamsLandingSyncAlt() },
      },
      {
        id: 'deliver',
        title: $LL.teamsLandingDeliverTitle(),
        description: $LL.teamsLandingDeliverDescription(),
        features: FeatureProject
          ? [
              $LL.teamsLandingDeliverProjects(),
              $LL.teamsLandingDeliverRoadmaps(),
              $LL.teamsLandingDeliverObjectives(),
            ]
          : [],
        shot: { name: 'project_timeline', alt: $LL.teamsLandingDeliverAlt() },
      },
      {
        id: 'organize',
        title: $LL.teamsLandingOrganizeTitle(),
        description: $LL.teamsLandingOrganizeDescription(),
        features: [
          $LL.teamsLandingOrganizeStructure(),
          $LL.teamsLandingOrganizeDirectory(),
          $LL.teamsLandingOrganizeDefaults(),
        ],
        shot: { name: 'team_wiki', alt: $LL.teamsLandingOrganizeAlt() },
      },
    ].filter(section => section.features.length > 0),
  );
</script>

<svelte:head>
  <title>{$LL.teamsLandingTitle()} | {$LL.appName()}</title>
</svelte:head>

<main class="bg-gray-100 dark:bg-gray-900">
  <HeroSection
    title={$LL.teamsLandingHeroTitle()}
    subtitle={$LL.teamsLandingHeroSubtitle()}
    primaryCta={$user.id ? $LL.teamsLandingHeroPrimaryUser() : $LL.teamsLandingHeroPrimary()}
    primaryHref={$user.id ? appRoutes.teams : appRoutes.register}
    secondaryCta={$LL.teamsLandingHeroSecondary()}
    highlights={[$LL.teamsLandingHighlightFree(), $LL.teamsLandingHighlightOpen(), $LL.teamsLandingHighlightScale()]}
    shot={{ name: 'poker_game', alt: $LL.appPreviewAlt() }}
  />

  <div id="features" class="container mx-auto px-4 pt-24 pb-16 space-y-24 scroll-mt-8">
    {#each sections as section, index (section.id)}
      <div id={section.id} class="scroll-mt-8" data-testid="teams-landing-{section.id}">
        <FeatureSection
          {index}
          title={section.title}
          description={section.description}
          features={section.features}
          shot={section.shot}
        />
      </div>
    {/each}

    {#if SubscriptionsEnabled}
      <p class="text-center text-lg text-gray-600 dark:text-gray-400">
        {$LL.teamsLandingPlans()}
        <a
          href={appRoutes.subscriptionPricing}
          class="font-bold text-indigo-500 dark:text-indigo-300 hover:text-yellow-thunder dark:hover:text-yellow-thunder"
        >
          {$LL.teamsLandingPricing()}
        </a>
      </p>
    {/if}
  </div>

  {#if !$user.id}
    <FinalCTA
      title={$LL.teamsLandingCtaTitle()}
      description={$LL.teamsLandingCtaDescription()}
      primaryCta={$LL.teamsLandingCtaPrimary()}
      secondaryCta={$LL.teamsLandingCtaSecondary()}
    />
  {/if}
</main>
