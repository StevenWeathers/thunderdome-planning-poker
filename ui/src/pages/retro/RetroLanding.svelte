<script lang="ts">
  import { onMount } from 'svelte';
  import HeroSection from '../../components/landing/HeroSection.svelte';
  import ProblemSolutionSection from '../../components/landing/ProblemSolutionSection.svelte';
  import FeatureSection from '../../components/landing/FeatureSection.svelte';
  import BenefitsSection from '../../components/landing/BenefitsSection.svelte';
  import FinalCTA from '../../components/landing/FinalCTA.svelte';
  import { AppConfig } from '../../config';
  import { guidePath } from '../../components/guides/guides';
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
    highlights: ['Anonymous by default', 'Guided phases', 'Action items that carry over'],
    shot: { name: 'retro_brainstorm', alt: 'A retrospective brainstorm with feedback, reactions and comments' },
  };

  const problemSolutionData = {
    title: "Why Most Retrospectives Don't Work",
    subtitle: 'And how to build a culture of continuous improvement instead.',
    problemTitle: 'Typical Retrospective Problems',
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
        '<strong>Battle-tested templates:</strong> Start/Stop/Continue, 4Ls, Mad/Sad/Glad, Sailboat, Starfish, Rose/Bud/Thorn and more',
        '<strong>Preview before you pick:</strong> See each template\'s columns, with your most recent ones first',
        `<strong>Create custom templates:</strong> Design and save your own retrospective formats tailored to your team's needs${planNote}`,
        '<strong>Break the ice:</strong> Show an icebreaker question on the first screen to warm the room up',
      ],
      shot: { name: 'retro_create', alt: 'Creating a retrospective with a choice of templates' },
    },
    {
      title: 'Find the Themes Together',
      description:
        'Feedback rarely arrives in tidy piles. Group related comments so the team talks about patterns, not one-off remarks.',
      features: [
        '<strong>Drag to group:</strong> Cluster related feedback and give each theme a name, with a handle that keeps scrolling smooth on touch screens',
        '<strong>No dragging needed:</strong> Move any card to a group from its menu, and merge or ungroup themes as a facilitator',
        '<strong>See who is moving what:</strong> Cards and group names show who is working on them, so no one collides',
        '<strong>Remote-friendly participation:</strong> Everyone sees changes live, whether in the room or distributed',
      ],
      shot: { name: 'retro_group', alt: 'Retrospective feedback grouped into named themes' },
    },
    {
      title: "Everyone's Voice Gets Heard",
      description:
        'Create psychological safety where introverts contribute as much as extroverts, and honest feedback flows freely.',
      features: [
        '<strong>Anonymous by default:</strong> Authors are left off every card, and the server never sends them to anyone else',
        '<strong>Hidden while people write:</strong> Other people\'s feedback stays hidden until the facilitator moves on, so no one anchors on the first comment',
        '<strong>Democratic prioritization:</strong> Vote on the themes that matter most, with a vote limit per person and totals hidden until voting ends',
        '<strong>Guided facilitation:</strong> Clear phases, a time limit for each one, and a guidance banner for everyone else keep the meeting moving',
      ],
      shot: { name: 'retro_vote', alt: 'Team votes on the retrospective themes to discuss first' },
    },
    {
      title: 'Talk Through What Matters Most',
      description:
        'Voting says what to discuss. A discussion phase makes sure the team really does, one theme at a time.',
      features: [
        '<strong>Most votes first:</strong> The facilitator picks the theme everyone looks at, and the whole team follows along',
        '<strong>A timer for each theme:</strong> It starts over when a theme is picked, and running out never moves the retro on',
        '<strong>Mark it discussed:</strong> Keep track of what is covered, and add an action item for a theme as you talk',
        '<strong>Look around freely:</strong> Participants can read other themes without moving anyone else',
      ],
      shot: { name: 'retro_discuss', alt: 'Discussing the most voted theme with action items beside it' },
    },
    {
      title: 'Conversations That Stay Connected',
      description:
        'Add context to feedback and action items without derailing the meeting, and pull in the people who need to see it.',
      features: [
        '<strong>Rich text and replies:</strong> Format comments, add checklists and answer in threads',
        '<strong>Mention anyone who joined:</strong> Or anyone on the team, whether they are in the retro right now or not',
        '<strong>Reactions on comments:</strong> Show agreement with an emoji instead of another reply',
        '<strong>Land in the right thread:</strong> A mention notification opens the comments of the feedback or action item you were mentioned on',
      ],
      shot: { name: 'retro_comments', alt: 'A comment thread on retrospective feedback with a mention and a reaction' },
    },
    {
      title: 'Follow Through, Not Follow Up',
      description:
        'Turn insights into action with accountability that actually works. No more forgotten commitments or repeated discussions.',
      features: [
        '<strong>Seamless action creation:</strong> Convert discussion points into trackable commitments instantly',
        '<strong>Owners and due dates:</strong> Assign people when you create an action item, set when it is due and keep the theme it came from',
        '<strong>Comment on progress:</strong> Everyone in the retro can follow and discuss an action item live',
        '<strong>Cross-sprint visibility:</strong> Open action items from earlier retrospectives are listed at the start, to finish, keep or drop',
      ],
      shot: { name: 'retro_actions', alt: 'Action items with owners, due dates and the theme they came from' },
    },
    {
      title: 'Close the Loop',
      description:
        'End every retro with a clear result, and carry what you learned into the next one.',
      features: [
        '<strong>Score the retro:</strong> Everyone gives a 1 to 5 ROTI score, and the team sees how they add up',
        '<strong>Keep going:</strong> Start the next retro from a finished one, with the same team, template and settings',
        '<strong>Share the outcome:</strong> Export to PDF, or copy and download Markdown with votes, comments and reactions',
        `<strong>Send it where work happens:</strong> Create Jira issues from action items, or publish the retro to Confluence or GitLab Wiki${paidNote}`,
      ],
      shot: { name: 'retro_results', alt: 'A finished retrospective with its ROTI score and results to export' },
    },
    {
      title: 'See Whether Retrospectives Are Working',
      description:
        'One retro is a snapshot. Your team page shows the trend across its latest completed retros, so you can tell whether the effort is paying off.',
      features: [
        '<strong>Participation:</strong> See how many of the team contribute from one retro to the next',
        '<strong>Action item completion:</strong> Find out whether the commitments you make get finished',
        '<strong>ROTI over time:</strong> Watch how worthwhile the team finds its retros',
        '<strong>Recurring tags:</strong> Spot the themes that keep coming back, and feedback per column across retros',
      ],
      shot: { name: 'retro_trends', alt: 'Team retro trends: participation, action completion, ROTI and recurring tags' },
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

  <p class="mt-12 text-center text-xl">
    <a href={guidePath('retrospectives')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
      {$LL.retroGuideLink()}
    </a>
  </p>
</div>

<FinalCTA {...finalCtaData} />
