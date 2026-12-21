<script lang="ts">
  import { onMount } from 'svelte';
  import HeroSection from '../../components/landing/HeroSection.svelte';
  import ProblemSolutionSection from '../../components/landing/ProblemSolutionSection.svelte';
  import FeatureSection from '../../components/landing/FeatureSection.svelte';
  import BenefitsSection from '../../components/landing/BenefitsSection.svelte';
  import FinalCTA from '../../components/landing/FinalCTA.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  onMount(() => window.scrollTo(0, 0));

  // self-hosted instances without subscriptions include everything
  const paidNote = AppConfig.SubscriptionsEnabled ? ' (paid plans)' : '';

  const heroData = {
    title: `Transform Ideas into Impact with <span class="bg-clip-text text-transparent bg-gradient-to-r from-yellow-thunder to-orange-500">Thunderdome</span> Story Mapping`,
    subtitle:
      'Turn complex product visions into clear, actionable user journeys that your entire team can rally behind.',
    primaryCta: 'Start Mapping for Free',
    secondaryCta: 'See How It Works',
    highlights: ['Goals, steps and stories', 'Release lanes and progress', 'Real-time collaboration'],
    shot: { name: 'storyboard', alt: 'A storyboard with goals, journey steps and color-coded stories' },
  };

  const problemSolutionData = {
    title: 'Why Story Mapping Changes Everything',
    subtitle: 'Stop building features in isolation. Start building experiences that matter.',
    problemTitle: 'Before Story Mapping',
    problemItems: [
      'Disconnected feature lists',
      'Unclear user journeys',
      'Misaligned team priorities',
      'Feature confusion',
    ],
    solutionTitle: 'With Thunderdome Story Mapping',
    solutionItems: [
      'Complete user journey visualization',
      'Strategic feature prioritization',
      'Unified team understanding',
      'Clear product roadmap',
    ],
    conclusion:
      "<strong>The result?</strong> Products that users actually want, delivered by teams that know exactly what they're building and why.",
  };

  const features = [
    {
      title: 'Build Stories Visually, Not Just Verbally',
      description:
        "Skip the endless spreadsheets. Create storyboards that actually show how your product flows from the user's perspective.",
      features: [
        '<strong>Intuitive drag-and-drop:</strong> Reorganize stories as easily as moving sticky notes',
        "<strong>Smart organization:</strong> Goals, columns and personas that adapt to your team's workflow",
        '<strong>Visual clarity:</strong> Color-coded stories and legends that make complex backlogs easier to understand',
        '<strong>Plan releases:</strong> Switch to one lane for each release, with the points and progress of every goal in it',
        '<strong>Size each goal:</strong> Point stories on your estimation scale and see the total for each',
      ],
      shot: { name: 'storyboard_overview', alt: 'A full storyboard of pointed stories split into release swimlanes' },
    },
    {
      title: 'Map Together, Ship Faster',
      description:
        'Whether your team is across the hall or across the globe, everyone stays in sync with real-time collaboration.',
      features: [
        '<strong>Live collaboration:</strong> See changes as they happen, no refresh needed',
        '<strong>Know who you build for:</strong> Add personas, start from templates, and tag the steps they take',
        "<strong>See who's here:</strong> The people in the session are listed as you map together",
        '<strong>Run the workshop:</strong> A countdown timer, brainstorms that keep ideas hidden until you reveal them, and dot voting',
        '<strong>Keep the thread:</strong> Reply to comments, react with emoji and  the people who should see them',
      ],
      shot: { name: 'storyboard_users', alt: 'Personas and the people currently working on a storyboard' },
    },
    {
      title: 'Stories That Actually Tell a Story',
      description:
        'Transform vague requirements into crystal-clear user stories with all the context your team needs to build with confidence.',
      features: [
        '<strong>Rich story details:</strong> Descriptions, acceptance criteria, and estimates all in one place',
        '<strong>Contextual discussions:</strong> Comment on a story right where the work happens',
        `<strong>Hand off to your tracker:</strong> Create a Jira issue from a story${paidNote}, or link it to an issue in any tool`,
        `<strong>Keep what matters with the story:</strong> Assignees, due dates, labels, checklists and dependencies, plus file attachments${paidNote}`,
        '<strong>Take it with you:</strong> Import from CSV, JSON or XML, and export as JSON, CSV, XML, a PNG picture or a PDF',
        '<strong>Never lose a good map:</strong> History, named snapshots to restore, an archive, and a one-click duplicate',
      ],
      shot: { name: 'storyboard_story', alt: 'A story with its description, points and comments' },
    },
  ];

  const benefitsData = {
    title: 'Transform Your Product Development',
    description:
      'Turn chaotic backlogs into clear roadmaps, whether you work in a startup or an enterprise team.',
    benefits: [
      {
        title: 'User Journey Clarity',
        description: 'Visualize the complete user experience from start to finish',
      },
      {
        title: 'Team Alignment',
        description: 'Get everyone on the same page about priorities and user value',
      },
      {
        title: 'Better Prioritization',
        description: 'Focus development efforts on features that truly matter to users',
      },
    ],
  };

  const finalCtaData = {
    title: 'Ready to Map Your Way to Better Products?',
    description:
      'Stop guessing what to build next. Start with story mapping and build products your users will love—backed by data, driven by user needs.',
    primaryCta: 'Create Your First Storyboard',
    secondaryCta: 'Sign In to Continue',
  };
</script>

<svelte:head>
  <title>Story Mapping | {$LL.appName()}</title>
</svelte:head>

<HeroSection {...heroData} />

<div class="py-16 mx-auto max-w-2xl px-6 lg:max-w-7xl lg:px-8">
  <ProblemSolutionSection {...problemSolutionData} />

  <div id="features" class="space-y-24">
    {#each features as feature, index}
      <FeatureSection {...feature} {index} />
    {/each}
  </div>

  <BenefitsSection {...benefitsData} />

  <p class="mt-12 text-center text-xl">
    <a href={guidePath('story-mapping')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
      {$LL.storyMappingGuideLink()}
    </a>
  </p>
</div>

<FinalCTA {...finalCtaData} />
