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

  const { FeatureProject, FeatureProjectWebhooks, OrgSSOEnabled, SubscriptionsEnabled } = AppConfig;

  // names what in the administration section takes the Organization plan
  const adminBadge = () => {
    if (OrgSSOEnabled) return FeatureProjectWebhooks ? $LL.orgsLandingAdminBadge() : $LL.orgsLandingAdminBadgeSso();
    return FeatureProjectWebhooks ? $LL.orgsLandingAdminBadgeWebhooks() : undefined;
  };

  interface Section {
    id: string;
    title: string;
    description: string;
    features: string[];
    shot: Shot;
    // names the paid part of a section where the instance has subscriptions
    badge?: string;
  }

  const sections: Section[] = $derived([
    {
      id: 'structure',
      title: $LL.orgsLandingStructureTitle(),
      description: $LL.orgsLandingStructureDescription(),
      features: [
        $LL.orgsLandingStructureFeature1(),
        $LL.orgsLandingStructureFeature2(),
        $LL.orgsLandingStructureFeature3(),
      ],
      shot: { name: 'org_chart', alt: $LL.orgsLandingStructureAlt() },
    },
    {
      id: 'skills',
      title: $LL.orgsLandingSkillsTitle(),
      description: $LL.orgsLandingSkillsDescription(),
      features: [$LL.orgsLandingSkillsFeature1(), $LL.orgsLandingSkillsFeature2(), $LL.orgsLandingSkillsFeature3()],
      shot: { name: 'org_skills', alt: $LL.orgsLandingSkillsAlt() },
    },
    {
      id: 'reviews',
      title: $LL.orgsLandingReviewsTitle(),
      description: $LL.orgsLandingReviewsDescription(),
      features: [
        $LL.orgsLandingReviewsFeature1(),
        $LL.orgsLandingReviewsFeature2(),
        $LL.orgsLandingReviewsFeature3(),
        ...(FeatureProject ? [$LL.orgsLandingReviewsProject()] : []),
        ...(SubscriptionsEnabled ? [$LL.orgsLandingReviewsPaid()] : []),
      ],
      shot: { name: 'org_reviews', alt: $LL.orgsLandingReviewsAlt() },
    },
    {
      id: 'growth',
      title: $LL.orgsLandingGrowthTitle(),
      description: $LL.orgsLandingGrowthDescription(),
      features: [$LL.orgsLandingGrowthFeature1(), $LL.orgsLandingGrowthFeature2(), $LL.orgsLandingGrowthFeature3()],
      shot: { name: 'org_growth', alt: $LL.orgsLandingGrowthAlt() },
    },
    {
      id: 'recognition',
      title: $LL.orgsLandingRecognitionTitle(),
      description: $LL.orgsLandingRecognitionDescription(),
      features: [
        $LL.orgsLandingRecognitionFeature1(),
        $LL.orgsLandingRecognitionFeature2(),
        $LL.orgsLandingRecognitionFeature3(),
      ],
      shot: { name: 'org_shoutouts', alt: $LL.orgsLandingRecognitionAlt() },
    },
    {
      id: 'administration',
      title: $LL.orgsLandingAdminTitle(),
      description: $LL.orgsLandingAdminDescription(),
      features: [
        $LL.orgsLandingAdminFeature1(),
        $LL.orgsLandingAdminFeature2(),
        ...(OrgSSOEnabled ? [$LL.orgsLandingAdminSso()] : []),
        ...(FeatureProjectWebhooks ? [$LL.orgsLandingAdminWebhooks()] : []),
      ],
      shot: { name: 'org_overview', alt: $LL.orgsLandingAdminAlt() },
      badge: adminBadge(),
    },
  ]);
</script>

<svelte:head>
  <title>{$LL.orgsLandingTitle()} | {$LL.appName()}</title>
</svelte:head>

<main class="bg-gray-100 dark:bg-gray-900">
  <HeroSection
    title={$LL.orgsLandingHeroTitle()}
    subtitle={$LL.orgsLandingHeroSubtitle()}
    primaryCta={$user.id ? $LL.orgsLandingHeroPrimaryUser() : $LL.orgsLandingHeroPrimary()}
    primaryHref={$user.id ? appRoutes.teams : appRoutes.register}
    secondaryCta={$LL.orgsLandingHeroSecondary()}
    highlights={[$LL.orgsLandingHighlightFree(), $LL.orgsLandingHighlightOpen(), $LL.orgsLandingHighlightPrivacy()]}
    shot={{ name: 'org_overview', alt: $LL.orgsLandingAdminAlt() }}
  />

  <div id="features" class="container mx-auto px-4 pt-24 pb-16 space-y-24 scroll-mt-8">
    {#each sections as section, index (section.id)}
      <div id={section.id} class="scroll-mt-8" data-testid="orgs-landing-{section.id}">
        <FeatureSection
          {index}
          title={section.title}
          description={section.description}
          features={section.features}
          shot={section.shot}
          badge={SubscriptionsEnabled ? section.badge : undefined}
          badgeHref={SubscriptionsEnabled && section.badge ? appRoutes.subscriptionPricing : undefined}
        />
      </div>
    {/each}

    <p class="text-center text-lg text-gray-600 dark:text-gray-400">
      {$LL.orgsLandingTeamsPromo()}
      <a
        href={appRoutes.forTeams}
        class="font-bold text-indigo-500 dark:text-indigo-300 hover:text-yellow-thunder dark:hover:text-yellow-thunder"
      >
        {$LL.orgsLandingTeamsLink()}
      </a>
    </p>

    {#if SubscriptionsEnabled}
      <p class="text-center text-lg text-gray-600 dark:text-gray-400">
        {$LL.orgsLandingPricingPromo()}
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
      title={$LL.orgsLandingCtaTitle()}
      description={$LL.orgsLandingCtaDescription()}
      primaryCta={$LL.teamsLandingCtaPrimary()}
      secondaryCta={$LL.teamsLandingCtaSecondary()}
    />
  {/if}
</main>
