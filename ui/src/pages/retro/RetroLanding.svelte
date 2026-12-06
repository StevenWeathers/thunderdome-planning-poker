<script lang="ts">
  import { onMount } from 'svelte';
  import HeroSection from '../../components/landing/HeroSection.svelte';
  import ProblemSolutionSection from '../../components/landing/ProblemSolutionSection.svelte';
  import FeatureSection from '../../components/landing/FeatureSection.svelte';
  import BenefitsSection from '../../components/landing/BenefitsSection.svelte';
  import FinalCTA from '../../components/landing/FinalCTA.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  onMount(() => window.scrollTo(0, 0));

  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const paidNote = AppConfig.SubscriptionsEnabled ? ' (paid plans)' : '';

  const heroData = {
    title: `Turn Retrospectives into Real Progress with <span class="bg-clip-text text-transparent bg-gradient-to-r from-yellow-thunder to-orange-500">Thunderdome</span>`,
    subtitle:
      'Stop going through the motions. Start building teams that learn, adapt, and continuously improve with every sprint.',
    primaryCta: 'Start Your First Retro',
    secondaryCta: 'See It In Action',
    highlights: ['Proven formats', 'Guided phases', 'Action items that carry over'],
    shot: { name: 'retro_brainstorm', alt: 'A retrospective brainstorm with feedback, reactions and comments' },
  };

  const problemSolutionData = {
    title: "Why Most Retrospectives Don't Work",
    subtitle: 'And how to build a culture of continuous improvement instead.',
    problemTitle: 'Typical Retro Problems',
    problemItems: [
      'Same issues discussed every sprint',
      'Action items that never get done',
      'Uncomfortable silence or blame',
      'Generic formats that feel stale',
    ],
    solutionTitle: 'With Thunderdome Retrospectives',
    solutionItems: [
      'Fresh insights every retrospective',
      'Trackable action items with follow-through',
      'Safe space for honest feedback',
      'Dynamic formats that energize teams',
    ],
    conclusion:
      '<strong>The difference?</strong> Retrospectives become the engine of improvement, not just another meeting on the calendar.',
  };

  const features = [
    {
      title: 'Formats That Actually Engage',
      description:
        'Move beyond boring retrospectives. Use proven formats that spark meaningful discussions and fresh perspectives.',
      features: [
        '<strong>Battle-tested templates:</strong> Start/Stop/Continue, 4Ls, Mad/Sad/Glad, and more',
        `<strong>Create custom templates:</strong> Design and save your own retrospective formats tailored to your team's needs${planNote}`,
        '<strong>Mix it up easily:</strong> Switch formats to keep retrospectives energizing and insightful',
        "<strong>Flexible structure:</strong> Adapt any template to your team's unique challenges and wins",
      ],
      shot: { name: 'retro_create', alt: 'Creating a retrospective with a choice of templates' },
    },
    {
      title: 'Find the Themes Together',
      description:
        'Feedback rarely arrives in tidy piles. Group related comments so the team talks about patterns, not one-off remarks.',
      features: [
        '<strong>Drag to group:</strong> Cluster related feedback and give each theme a name',
        '<strong>React and comment:</strong> Add context to feedback without derailing the discussion',
        '<strong>Remote-friendly participation:</strong> Everyone sees changes live, whether in the room or distributed',
      ],
      shot: { name: 'retro_group', alt: 'Retrospective feedback grouped into named themes' },
    },
    {
      title: "Everyone's Voice Gets Heard",
      description:
        'Create psychological safety where introverts contribute as much as extroverts, and honest feedback flows freely.',
      features: [
        '<strong>Anonymous feedback options:</strong> Share sensitive insights without fear of judgment',
        '<strong>Democratic prioritization:</strong> Vote on the themes that matter most to focus discussion time',
        '<strong>Fair voting:</strong> Set how many votes each person gets, and hide totals until voting ends',
        '<strong>Guided facilitation:</strong> Clear phases and an optional brainstorm timer keep the meeting moving',
      ],
      shot: { name: 'retro_vote', alt: 'Team votes on the retrospective themes to discuss first' },
    },
    {
      title: 'Follow Through, Not Follow Up',
      description:
        'Turn insights into action with accountability that actually works. No more forgotten commitments or repeated discussions.',
      features: [
        '<strong>Seamless action creation:</strong> Convert discussion points into trackable commitments instantly',
        '<strong>Owners and updates:</strong> Assign action items and comment on their progress',
        `<strong>Cross-sprint visibility:</strong> Review open action items from previous retrospectives`,
        `<strong>Send it where work happens:</strong> Create Jira issues from action items, or publish the retro to Confluence or GitLab Wiki${paidNote}`,
        '<strong>Share the outcome:</strong> Print the results, or copy and download them as Markdown',,
      ],
      shot: { name: 'retro_actions', alt: 'Action items agreed at the end of a retrospective' },
    },
  ];

  const benefitsData = {
    title: "Transform Your Team's Continuous Improvement",
    description:
      'Build stronger team bonds, solve problems sooner, and make process improvements you can follow up on.',
    benefits: [
      {
        title: 'Psychological Safety',
        description: 'Create an environment where team members feel safe to share honest feedback',
      },
      {
        title: 'Actionable Insights',
        description: 'Move beyond venting to identifying concrete improvements you can implement',
      },
      {
        title: 'Sustained Change',
        description: 'Track improvements over time and build momentum for lasting team growth',
      },
    ],
  };

  const finalCtaData = {
    title: 'Ready to Make Every Retrospective Count?',
    description:
      "Stop wasting time on retrospectives that don't drive change. Start building a culture of continuous improvement that makes your team stronger every sprint.",
    primaryCta: 'Run Your First Effective Retro',
    secondaryCta: 'Sign In to Continue',
  };
</script>

<svelte:head>
  <title>Retrospectives | {$LL.appName()}</title>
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
</div>

<FinalCTA {...finalCtaData} />
