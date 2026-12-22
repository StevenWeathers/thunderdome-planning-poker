<script lang="ts">
  import GuideLink from '../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import HeroSection from '../components/landing/HeroSection.svelte';
  import FeatureSection from '../components/landing/FeatureSection.svelte';
  import FinalCTA from '../components/landing/FinalCTA.svelte';
  import { AppConfig, appRoutes } from '../config';
  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import type { Shot } from '../components/landing/previews';

  onMount(() => window.scrollTo(0, 0));

  // availability feeds the capacity of sprints, so it comes with Projects
  const { FeatureProject, OrganizationsEnabled, SubscriptionsEnabled } = AppConfig;

  interface Section {
    id: string;
    title: string;
    description: string;
    features: string[];
    shot: Shot;
    // changing it takes a Team or Organization plan where the instance has subscriptions
    paid?: boolean;
  }

  // the poker, retro, story map and project pages have landing pages of their own, this one is for the rest
  const sections: Section[] = $derived(
    [
      {
        id: 'goals',
        paid: true,
        title: $LL.teamsLandingGoalsTitle(),
        description: $LL.teamsLandingGoalsDescription(),
        features: [
          $LL.teamsLandingGoalsFeature1(),
          $LL.teamsLandingGoalsFeature2(),
          $LL.teamsLandingGoalsFeature3(),
        ],
        shot: { name: 'team_objectives', alt: $LL.teamsLandingGoalsAlt() },
      },
      {
        id: 'initiatives',
        paid: true,
        title: $LL.teamsLandingInitiativesTitle(),
        description: $LL.teamsLandingInitiativesDescription(),
        features: [
          $LL.teamsLandingInitiativesFeature1(),
          $LL.teamsLandingInitiativesFeature2(),
          $LL.teamsLandingInitiativesFeature3(),
        ],
        shot: { name: 'team_initiatives', alt: $LL.teamsLandingInitiativesAlt() },
      },
      {
        id: 'services',
        paid: true,
        title: $LL.teamsLandingServicesTitle(),
        description: $LL.teamsLandingServicesDescription(),
        features: [
          $LL.teamsLandingServicesFeature1(),
          $LL.teamsLandingServicesFeature2(),
          $LL.teamsLandingServicesFeature3(),
        ],
        shot: { name: 'team_services', alt: $LL.teamsLandingServicesAlt() },
      },
      {
        id: 'directory',
        title: $LL.teamsLandingDirectoryTitle(),
        description: $LL.teamsLandingDirectoryDescription(),
        features: [
          $LL.teamsLandingDirectoryFeature1(),
          $LL.teamsLandingDirectoryFeature2(),
          $LL.teamsLandingDirectoryFeature3(),
        ],
        shot: { name: 'team_directory', alt: $LL.teamsLandingDirectoryAlt() },
      },
      {
        id: 'parking-lot',
        title: $LL.teamsLandingParkingLotTitle(),
        description: $LL.teamsLandingParkingLotDescription(),
        features: [
          $LL.teamsLandingParkingLotFeature1(),
          $LL.teamsLandingParkingLotFeature2(),
          $LL.teamsLandingParkingLotFeature3(),
        ],
        shot: { name: 'team_parking_lot', alt: $LL.teamsLandingParkingLotAlt() },
      },
      {
        id: 'agreement',
        title: $LL.teamsLandingAgreementTitle(),
        description: $LL.teamsLandingAgreementDescription(),
        features: [
          $LL.teamsLandingAgreementFeature1(),
          $LL.teamsLandingAgreementFeature2(),
          $LL.teamsLandingAgreementFeature3(),
        ],
        shot: { name: 'team_agreement', alt: $LL.teamsLandingAgreementAlt() },
      },
      {
        id: 'onboarding',
        title: $LL.teamsLandingOnboardingTitle(),
        description: $LL.teamsLandingOnboardingDescription(),
        features: [
          $LL.teamsLandingOnboardingFeature1(),
          $LL.teamsLandingOnboardingFeature2(),
          $LL.teamsLandingOnboardingFeature3(),
        ],
        shot: { name: 'team_onboarding', alt: $LL.teamsLandingOnboardingAlt() },
      },
      {
        id: 'recognition',
        title: $LL.teamsLandingRecognitionTitle(),
        description: $LL.teamsLandingRecognitionDescription(),
        features: [
          $LL.teamsLandingRecognitionFeature1(),
          $LL.teamsLandingRecognitionFeature2(),
          $LL.teamsLandingRecognitionFeature3(),
        ],
        shot: { name: 'org_shoutouts', alt: $LL.orgsLandingRecognitionAlt() },
      },
      // 1:1s and growth are between the members of an organization
      ...(OrganizationsEnabled
        ? [
            {
              id: 'growth',
              title: $LL.teamsLandingGrowthTitle(),
              description: $LL.teamsLandingGrowthDescription(),
              features: [
                $LL.teamsLandingGrowthFeature1(),
                $LL.teamsLandingGrowthFeature2(),
                $LL.teamsLandingGrowthFeature3(),
              ],
              shot: { name: 'org_growth', alt: $LL.orgsLandingGrowthAlt() },
            },
          ]
        : []),
      ...(FeatureProject
        ? [
            {
              id: 'availability',
              paid: true,
              title: $LL.teamsLandingAvailabilityTitle(),
              description: $LL.teamsLandingAvailabilityDescription(),
              features: [
                $LL.teamsLandingAvailabilityFeature1(),
                $LL.teamsLandingAvailabilityFeature2(),
                $LL.teamsLandingAvailabilityFeature3(),
              ],
              shot: { name: 'team_availability', alt: $LL.teamsLandingAvailabilityAlt() },
            },
          ]
        : []),
    ],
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
    shot={{ name: 'team_directory', alt: $LL.teamsLandingDirectoryAlt() }}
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
          badge={SubscriptionsEnabled && section.paid ? $LL.teamsLandingPlansBadge() : undefined}
          badgeHref={SubscriptionsEnabled && section.paid ? appRoutes.subscriptionPricing : undefined}
        />
      </div>
    {/each}

    {#if OrganizationsEnabled}
      <p class="text-center text-lg text-gray-600 dark:text-gray-400">
        {$LL.teamsLandingOrgsPromo()}
        <a
          href={appRoutes.forOrganizations}
          class="font-bold text-indigo-500 dark:text-indigo-300 hover:text-yellow-thunder dark:hover:text-yellow-thunder"
        >
          {$LL.teamsLandingOrgsLink()}
        </a>
      </p>
    {/if}
    <GuideLink slug="feedback-loops" label={$LL.agileFeedbackGuideLink()} />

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
