<script lang="ts">
  import { onMount } from 'svelte';
  import HeroSection from '../components/landing/HeroSection.svelte';
  import FeatureSection from '../components/landing/FeatureSection.svelte';
  import FinalCTA from '../components/landing/FinalCTA.svelte';
  import { guidePath } from '../components/guides/guides';
  import { appRoutes } from '../config';
  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import type { Shot } from '../components/landing/previews';

  onMount(() => window.scrollTo(0, 0));

  interface Section {
    id: string;
    title: string;
    description: string;
    features: string[];
    shot: Shot;
  }

  // only what the check-in page does today
  const sections: Section[] = $derived([
    {
      id: 'async',
      title: $LL.dailyStandupLandingAsyncTitle(),
      description: $LL.dailyStandupLandingAsyncDescription(),
      features: [
        $LL.dailyStandupLandingAsyncFeature1(),
        $LL.dailyStandupLandingAsyncFeature2(),
        $LL.dailyStandupLandingAsyncFeature3(),
      ],
      shot: { name: 'team_checkins', alt: $LL.dailyStandupLandingAsyncAlt() },
    },
    {
      id: 'blockers',
      title: $LL.dailyStandupLandingBlockersTitle(),
      description: $LL.dailyStandupLandingBlockersDescription(),
      features: [
        $LL.dailyStandupLandingBlockersFeature1(),
        $LL.dailyStandupLandingBlockersFeature2(),
        $LL.dailyStandupLandingBlockersFeature3(),
      ],
      shot: { name: 'team_blockers', alt: $LL.dailyStandupLandingBlockersAlt() },
    },
    {
      id: 'parking-lot',
      title: $LL.dailyStandupLandingParkingLotTitle(),
      description: $LL.dailyStandupLandingParkingLotDescription(),
      features: [
        $LL.dailyStandupLandingParkingLotFeature1(),
        $LL.dailyStandupLandingParkingLotFeature2(),
        $LL.dailyStandupLandingParkingLotFeature3(),
      ],
      shot: { name: 'team_parking_lot', alt: $LL.dailyStandupLandingParkingLotAlt() },
    },
    {
      id: 'live',
      title: $LL.dailyStandupLandingLiveTitle(),
      description: $LL.dailyStandupLandingLiveDescription(),
      features: [
        $LL.dailyStandupLandingLiveFeature1(),
        $LL.dailyStandupLandingLiveFeature2(),
        $LL.dailyStandupLandingLiveFeature3(),
      ],
      shot: { name: 'team_standup', alt: $LL.dailyStandupLandingLiveAlt() },
    },
  ]);
</script>

<svelte:head>
  <title>{$LL.dailyStandupLandingTitle()} | {$LL.appName()}</title>
</svelte:head>

<main class="bg-gray-100 dark:bg-gray-900">
  <HeroSection
    title={$LL.dailyStandupLandingHeroTitle()}
    subtitle={$LL.dailyStandupLandingHeroSubtitle()}
    primaryCta={$user.id ? $LL.dailyStandupLandingHeroPrimaryUser() : $LL.dailyStandupLandingHeroPrimary()}
    primaryHref={$user.id ? appRoutes.teams : appRoutes.register}
    secondaryCta={$LL.dailyStandupLandingHeroSecondary()}
    highlights={[
      $LL.dailyStandupLandingHighlightFree(),
      $LL.dailyStandupLandingHighlightAsync(),
      $LL.dailyStandupLandingHighlightOpen(),
    ]}
    shot={{ name: 'team_checkins', alt: $LL.dailyStandupLandingAsyncAlt() }}
  />

  <div id="features" class="container mx-auto px-4 pt-24 pb-16 space-y-24 scroll-mt-8">
    {#each sections as section, index (section.id)}
      <div id={section.id} class="scroll-mt-8" data-testid="daily-standup-{section.id}">
        <FeatureSection
          {index}
          title={section.title}
          description={section.description}
          features={section.features}
          shot={section.shot}
        />
      </div>
    {/each}
  </div>

  <p class="pb-16 text-center text-xl">
    <a href={guidePath('daily-standup')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
      {$LL.dailyStandupGuideLink()}
    </a>
  </p>

  {#if !$user.id}
    <FinalCTA
      title={$LL.dailyStandupLandingCtaTitle()}
      description={$LL.dailyStandupLandingCtaDescription()}
      primaryCta={$LL.dailyStandupLandingCtaPrimary()}
      secondaryCta={$LL.dailyStandupLandingCtaSecondary()}
    />
  {/if}
</main>
