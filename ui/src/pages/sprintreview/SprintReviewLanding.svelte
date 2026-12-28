<script lang="ts">
  import { onMount } from 'svelte';
  import HeroSection from '../../components/landing/HeroSection.svelte';
  import FeatureSection from '../../components/landing/FeatureSection.svelte';
  import FinalCTA from '../../components/landing/FinalCTA.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import type { Shot } from '../../components/landing/previews';

  onMount(() => window.scrollTo(0, 0));

  const { FeatureProject, FeatureWiki, AllowGuests, AllowCsvImport, AllowJiraImport, SubscriptionsEnabled } = AppConfig;
  // files are only spoken of where both kinds can be imported
  const fileImport = AllowCsvImport && AllowJiraImport;

  interface Section {
    id: string;
    title: string;
    description: string;
    features: string[];
    shot: Shot;
  }

  // self-hosted instances without subscriptions include everything
  const paidNote = $derived(SubscriptionsEnabled ? $LL.paidPlansNote() : '');

  const sections: Section[] = $derived([
    {
      id: 'create',
      title: $LL.sprintReviewLandingCreateTitle(),
      description: $LL.sprintReviewLandingCreateDescription(),
      features: [
        ...(FeatureProject ? [$LL.sprintReviewLandingFromSprint(), $LL.sprintReviewLandingFromProjects()] : []),
        fileImport ? $LL.sprintReviewLandingTyped() : $LL.sprintReviewLandingTypedOnly(),
        $LL.sprintReviewLandingFromTools() + paidNote,
      ],
      shot: { name: 'sprint_review_create', alt: $LL.sprintReviewLandingCreateAlt() },
    },
    {
      id: 'present',
      title: $LL.sprintReviewLandingPresentTitle(),
      description: $LL.sprintReviewLandingPresentDescription(),
      features: [
        $LL.sprintReviewLandingJoin(),
        ...(AllowGuests ? [$LL.sprintReviewLandingGuests()] : []),
        $LL.sprintReviewLandingPresenting(),
        $LL.sprintReviewLandingMoveOn(),
        $LL.sprintReviewLandingFeedback(),
        $LL.sprintReviewLandingKeepWriting(),
        $LL.sprintReviewLandingNotes(),
      ],
      shot: { name: 'sprint_review_present', alt: $LL.sprintReviewLandingPresentAlt() },
    },
    {
      id: 'follow-up',
      title: $LL.sprintReviewLandingFollowUpTitle(),
      description: $LL.sprintReviewLandingFollowUpDescription(),
      features: [
        $LL.sprintReviewLandingActions(),
        ...(FeatureProject ? [$LL.sprintReviewLandingWorkItems()] : []),
        $LL.sprintReviewLandingJiraIssues() + paidNote,
        $LL.sprintReviewLandingLater(),
      ],
      shot: { name: 'sprint_review_follow_up', alt: $LL.sprintReviewLandingFollowUpAlt() },
    },
    {
      id: 'summary',
      title: $LL.sprintReviewLandingSummaryTitle(),
      description: $LL.sprintReviewLandingSummaryDescription(),
      features: [
        $LL.sprintReviewLandingSummaryReadOnly(),
        $LL.sprintReviewLandingSummaryEmail(),
        ...(FeatureWiki ? [$LL.sprintReviewLandingSummaryWiki()] : []),
        $LL.sprintReviewLandingSummaryElsewhere() + paidNote,
      ],
      shot: { name: 'sprint_review_summary', alt: $LL.sprintReviewLandingSummaryAlt() },
    },
  ]);
</script>

<svelte:head>
  <title>{$LL.sprintReviews()} | {$LL.appName()}</title>
</svelte:head>

<main class="bg-gray-100 dark:bg-gray-900">
  <HeroSection
    title={$LL.sprintReviewLandingHeroTitle()}
    subtitle={$LL.sprintReviewLandingHeroSubtitle()}
    primaryCta={$LL.sprintReviewLandingPrimary()}
    secondaryCta={$LL.sprintReviewLandingSecondary()}
    highlights={[
      $LL.sprintReviewLandingHighlightFree(),
      $LL.sprintReviewLandingHighlightLink(),
      $LL.sprintReviewLandingHighlightOpen(),
    ]}
    shot={{ name: 'sprint_review_present', alt: $LL.sprintReviewLandingPresentAlt() }}
  />

  <div id="features" class="container mx-auto px-4 pt-24 pb-16 space-y-24 scroll-mt-8">
    {#each sections as section, index (section.id)}
      <FeatureSection
        {index}
        title={section.title}
        description={section.description}
        features={section.features}
        shot={section.shot}
      />
    {/each}
  </div>

  <p class="pb-16 text-center text-xl">
    <a href={guidePath('sprint-review')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
      {$LL.sprintReviewGuideLink()}
    </a>
  </p>

  <FinalCTA
    title={$LL.sprintReviewLandingCtaTitle()}
    description={$LL.sprintReviewLandingCtaDescription()}
    primaryCta={$LL.sprintReviewLandingPrimary()}
    secondaryCta={$LL.sprintReviewLandingCtaSignIn()}
  />
</main>
