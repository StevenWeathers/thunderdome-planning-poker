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
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const paidNote = AppConfig.SubscriptionsEnabled ? ' (paid plans)' : '';

  const heroData = {
    title: `Turn Estimation Chaos into Team Consensus with <span class="bg-clip-text text-transparent bg-gradient-to-r from-yellow-thunder to-orange-500">Thunderdome</span> Planning Poker`,
    subtitle:
      'Transform wild guesses and estimation bias into data-driven story points. Build accurate backlogs that help your team plan realistic sprints.',
    primaryCta: 'Start Estimating Smart',
    secondaryCta: 'See How It Works',
    highlights: ['Live, asynchronous or affinity estimation', 'Real-time on every device', 'No user limits'],
    shot: { name: 'poker_game', alt: 'A Planning Poker game with the team voting on a story' },
  };

  const problemSolutionData = {
    title: 'Why Traditional Estimation Fails Teams',
    subtitle: 'Move from wild guesses and endless debates to data-driven consensus that actually works.',
    problemTitle: 'Traditional Estimation Problems',
    problemItems: [
      'Loudest voice wins the estimate',
      'Anchoring bias skews all estimates',
      'Unrealistic commitments lead to burnout',
      'Team members afraid to disagree',
    ],
    solutionTitle: 'With Thunderdome Planning Poker',
    solutionItems: [
      "Every team member's input counts equally",
      'Independent thinking before consensus',
      'Realistic estimates based on team wisdom',
      'Safe space for honest complexity assessment',
    ],
    conclusion:
      '<strong>The result?</strong> Accurate story points that help your team make realistic sprint commitments and improve velocity predictions over time.',
  };

  const features = [
    {
      title: 'Scales That Match Your Reality',
      description:
        "Stop forcing your team into estimation scales that don't fit. Use proven scales or create your own that reflect how your team actually thinks about work.",
      features: [
        '<strong>Classic scales ready to go:</strong> Fibonacci, T-shirt sizes, and other proven estimation approaches',
        `<strong>Build custom scales:</strong> Create estimation ranges that match your team's workflow and complexity levels${planNote}`,
        '<strong>Special situation cards:</strong> Handle unknowns with "?" cards, or call for a break with "☕️" in the default scale',
        '<strong>Switch scales easily:</strong> Use different approaches for different project types or team preferences',
      ],
      shot: { name: 'poker_create', alt: 'Creating a game with a choice of estimation scales' },
    },
    {
      title: 'See Where Your Team Agrees',
      description:
        'Eliminate estimation bias and anchoring effects. Get the true wisdom of your team, not just the opinion of whoever speaks first.',
      features: [
        "<strong>Simultaneous reveals:</strong> Everyone thinks independently before seeing others' estimates",
        '<strong>Anonymous voting options:</strong> Hide who voted what to remove personality and hierarchy bias',
        '<strong>Results at a glance:</strong> Vote distribution, consensus, agreement and average for every story',
        '<strong>Talk when it matters:</strong> Low consensus is flagged, and the lowest and highest voters are named so they can explain first',
        '<strong>Keep the why:</strong> Players add a short reason with their vote, revealed with the results, and facilitators keep discussion notes and the reason for the final points',
        '<strong>Flag what is missing:</strong> Mark a story as needing more info, with a note, so it is not forgotten',
      ],
      shot: {
        name: 'poker_results',
        alt: 'Voting results with a low consensus warning, who should explain first, vote reasons and a needs more info flag',
      },
    },
    {
      title: 'Or Vote on Your Own Schedule',
      description:
        "Not everyone can meet at the same time. With asynchronous voting your team estimates whenever it suits them, and your meeting is spent only on the stories that need it.",
      features: [
        '<strong>Vote at your own pace:</strong> Share the link and let everyone work through the whole story list when they have time',
        '<strong>Optional deadline:</strong> Close the ballot at a set time while the facilitator follows progress',
        '<strong>Focused review:</strong> Stories where the team disagrees are flagged, ready to discuss, revote and point',
      ],
      shot: { name: 'poker_async', alt: 'Asynchronous voting results showing the one story that needs discussion' },
    },
    {
      title: 'Or Size a Whole Backlog at Once',
      description:
        'Too many stories to vote on one at a time? With Affinity Estimation your team sizes them by comparing them with each other.',
      features: [
        '<strong>Sort together:</strong> Everyone moves stories into point columns, by dragging or from a list on each card',
        '<strong>Free or turn taking:</strong> Sort all at once, or take turns to place a story, move one or pass',
        '<strong>Settle the hard ones:</strong> Stories the team kept moving are marked as contested, and in review the facilitator can put one to a vote or send the board back to sorting',
        '<strong>Point everything in one step:</strong> Confirm the board to give every sorted story its points',
      ],
      shot: { name: 'poker_affinity', alt: 'An Affinity Estimation board with stories sorted into point columns' },
    },
    {
      title: 'Bring Your Backlog With You',
      description:
        'Skip the copy and paste. Pull stories in from wherever they live, then send the points back when the team agrees.',
      features: [
        '<strong>From Thunderdome:</strong> Import stories from another game or a storyboard',
        ...(AppConfig.FeatureProject ? ['<strong>From your projects:</strong> Point work items straight from a project'] : []),
        `<strong>From connected tools:</strong> Import issues from Jira, GitHub, GitLab, Linear or Forgejo${paidNote}`,
        `<strong>Write estimates back:</strong> Send agreed points to Jira or Linear${paidNote}`,
      ],
      shot: { name: 'poker_import', alt: 'Choosing where to import Planning Poker stories from' },
    },
    {
      title: 'Wrap Up With a Summary',
      description:
        'When the session ends you have more than a list of numbers. See how it went, take the results with you and start the next game from this one.',
      features: [
        '<strong>Game summary:</strong> Stories pointed and skipped, total points, and the stories with the least agreement and the longest discussions',
        '<strong>Export anywhere:</strong> Download a CSV or copy markdown with points, vote distribution, agreement and what a story still needs, and never who voted',
        '<strong>Clone the game:</strong> Carry the unpointed stories into the next session with the same settings',
      ],
      shot: { name: 'poker_summary', alt: 'A finished game summary with points, agreement and stories that need more information' },
    },
  ];

  const benefitsData = {
    title: 'Build Accurate Story Points Your Team Can Trust',
    description:
      'Aim for more consistent story pointing, better velocity tracking, and more confident sprint planning.',
    benefits: [
      {
        title: 'Story Point Accuracy',
        description: 'Leverage collective team intelligence for more reliable and consistent story point estimates',
      },
      {
        title: 'Team Consensus',
        description: 'Build shared understanding of story complexity and effort before pointing stories',
      },
      {
        title: 'Velocity Tracking',
        description: 'Improve sprint planning with consistent story points that reflect true team capacity',
      },
    ],
  };

  const finalCtaData = {
    title: 'Ready to Point Stories Like a Pro?',
    description:
      "Stop guessing story complexity and start measuring it accurately. Build consistent story points that improve your team's velocity tracking and sprint planning.",
    primaryCta: 'Start Pointing Stories',
    secondaryCta: 'Sign In to Continue',
  };
</script>

<svelte:head>
  <title>Planning Poker | {$LL.appName()}</title>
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
    <a href={guidePath('planning-poker')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
      {$LL.planningPokerGuideLink()}
    </a>
  </p>
  <p class="mt-2 text-center text-xl">
    <a href={guidePath('backlog-refinement')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
      {$LL.backlogRefinementGuideLink()}
    </a>
  </p>
</div>

<FinalCTA {...finalCtaData} />
