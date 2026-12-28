<script lang="ts">
  import SubscribeButton from '../../components/pricing/SubscribeButton.svelte';
  import { AppConfig } from '../../config';
  import {
    ArrowDown,
    BookOpen,
    Bot,
    Building,
    CalendarCheck,
    ClipboardList,
    Check,
    CircleUser,
    FolderKanban,
    HeartPulse,
    KeyRound,
    Map as MapIcon,
    Plug,
    RefreshCw,
    Route,
    Settings,
    Shapes,
    PenTool,
    Presentation,
    ShieldCheck,
    Sparkles,
    Sprout,
    SwatchBook,
    Target,
    Users,
    Webhook,
    Zap,
  } from '@lucide/svelte';
  import PayPeriodToggle from '../../components/pricing/PayPeriodToggle.svelte';
  import { onMount } from 'svelte';
  import type { Component } from 'svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import PlanBoxRecommended from '../../components/pricing/PlanBoxRecommended.svelte';
  import PlanBox from '../../components/pricing/PlanBox.svelte';
  import GithubIcon from '../../components/icons/Github.svelte';
  import LL from '../../i18n/i18n-svelte';

  // the main and the other buttons of the self-hosting section
  const primaryLinkClasses =
    'bg-white text-indigo-600 hover:bg-indigo-50 font-bold py-3 px-6 rounded-full transition duration-300 shadow-lg hover:shadow-xl transform hover:-translate-y-1';
  const outlineLinkClasses =
    'border-2 border-white text-white hover:bg-white hover:text-indigo-600 font-bold py-3 px-6 rounded-full transition duration-300';

  const {
    RepoURL,
    SubscriptionsEnabled,
    FeatureHealthCheck,
    FeatureSprintReview,
    AllowGuests,
    AllowCsvImport,
    AllowJiraImport,
    FeatureProject,
    FeatureProjectWebhooks,
    FeatureWiki,
    FeatureMCP,
    FeatureDiagramPublicLinks,
    FeatureUserAvatarUploads,
    OrganizationsEnabled,
    Subscription,
  } = AppConfig;

  type Tier = 'individual' | 'team' | 'organization';

  // where Sprint Review items come from: files are only spoken of where both kinds can be imported
  function sprintReviewItems() {
    if (AllowCsvImport && AllowJiraImport) {
      return FeatureProject ? $LL.pricingSprintReviewFreeItemsProjects() : $LL.pricingSprintReviewFreeItems();
    }

    return FeatureProject
      ? $LL.pricingSprintReviewFreeItemsProjectsNoFiles()
      : $LL.pricingSprintReviewFreeItemsNoFiles();
  }

  interface FreeItem {
    text: string;
    nowFree?: boolean;
  }

  interface PremiumItem {
    text: string;
    tier: Tier;
  }

  interface ToolBreakdown {
    id: string;
    icon: Component;
    name: string;
    summary: string;
    free: FreeItem[];
    premium: PremiumItem[];
    why: string;
  }

  // a higher plan includes everything below it, so a feature is tagged with the cheapest plan offered that has it
  const tierOrder: Tier[] = ['individual', 'team', 'organization'];
  const plans: Record<Tier, { name: string; enabled: boolean; badge: string }> = {
    individual: {
      name: 'Individual',
      enabled: Boolean(Subscription.Individual?.Enabled),
      badge: 'bg-blue-100 text-blue-700 dark:bg-blue-900/50 dark:text-blue-300',
    },
    team: {
      name: 'Team',
      enabled: Boolean(Subscription.Team?.Enabled),
      badge: 'bg-purple-100 text-purple-700 dark:bg-purple-900/50 dark:text-purple-300',
    },
    organization: {
      name: 'Organization',
      enabled: Boolean(Subscription.Organization?.Enabled),
      badge: 'bg-green-100 text-green-700 dark:bg-green-900/50 dark:text-green-300',
    },
  };

  function planFor(tier: Tier) {
    return tierOrder
      .slice(tierOrder.indexOf(tier))
      .map(t => plans[t])
      .find(p => p.enabled);
  }

  const tools: ToolBreakdown[] = $derived.by(() => [
    {
      id: 'poker',
      icon: Target,
      name: 'Planning Poker',
      summary: 'Estimate stories together: live in a session, asynchronously on your own time or by sorting a large batch.',
      free: [
        { text: 'Planning Poker with live and asynchronous voting' },
        { text: 'Affinity Estimation with free or turn-based sorting' },
        { text: 'Built-in scales such as Fibonacci and T-shirt sizes' },
        { text: 'Import stories from other sessions or even Storyboards', nowFree: true },
        { text: 'No User Limits' },
      ],
      premium: [
        { text: 'Import issues from Jira, GitHub, GitLab, Linear, or Forgejo', tier: 'individual' },
        { text: 'Write estimated story points back to Jira or Linear', tier: 'individual' },
        { text: 'Custom estimation scales for Planning Poker and Story Mapping', tier: 'team' },
        { text: 'Team default settings for new Planning Poker sessions', tier: 'team' },
      ],
      why: 'Skip the copy and paste: pull the backlog in, estimate it, then send the points back to where your team tracks the work.',
    },
    {
      id: 'retro',
      icon: RefreshCw,
      name: 'Sprint Retrospectives',
      summary: 'Brainstorm, group, vote and agree on action items with built-in formats.',
      free: [
        { text: 'Sprint Retrospectives with built-in templates, including Sailboat, Starfish and Rose/Bud/Thorn' },
        { text: 'Anonymous feedback, hidden while people write' },
        { text: 'Facilitator controls, a time limit for each phase and an icebreaker question' },
        { text: 'A discussion phase that goes through the most voted themes, with a timer for each' },
        { text: 'Move, merge and ungroup feedback, by dragging or from a menu' },
        { text: 'Threaded comments with rich text, reactions and mentions' },
        { text: 'Action items with assignees, due dates, comments and the theme they came from' },
        { text: 'Review open action items from previous retrospectives', nowFree: true },
        { text: 'ROTI scores, and starting the next retro with the same team, template and settings' },
        { text: 'Retro trends for your team: participation, action item completion, recurring tags and ROTI' },
        { text: 'Download the results as Markdown, or export them to PDF' },
      ],
      premium: [
        { text: 'Publish the results to Confluence or GitLab Wiki as a new page', tier: 'individual' },
        { text: 'Create Jira issues from action items', tier: 'individual' },
        { text: 'Custom Retrospective Templates', tier: 'team' },
        { text: 'Custom tags for retrospective brainstorm items', tier: 'team' },
        { text: 'Team default settings for new Retrospectives', tier: 'team' },
      ],
      why: "Run retros in your team's own format, and get the action items into the tools where they actually get done.",
    },
    ...(FeatureSprintReview
      ? [
          {
            id: 'sprint-review',
            icon: Presentation,
            name: $LL.sprintReviews(),
            summary: $LL.pricingSprintReviewSummary(),
            free: [
              { text: $LL.pricingSprintReviewFreeLive() },
              { text: AllowGuests ? $LL.pricingSprintReviewFreeJoinGuests() : $LL.pricingSprintReviewFreeJoin() },
              { text: sprintReviewItems() },
              {
                text: FeatureProject
                  ? $LL.pricingSprintReviewFreeFollowUpsProjects()
                  : $LL.pricingSprintReviewFreeFollowUps(),
              },
              { text: $LL.pricingSprintReviewFreeEmail() },
              ...(FeatureWiki ? [{ text: $LL.pricingSprintReviewFreeWiki() }] : []),
            ],
            premium: [
              { text: $LL.pricingSprintReviewPremiumImport(), tier: 'individual' as Tier },
              { text: $LL.pricingSprintReviewPremiumJira(), tier: 'individual' as Tier },
              { text: $LL.pricingSprintReviewPremiumPublish(), tier: 'individual' as Tier },
              ...(FeatureMCP ? [{ text: $LL.pricingSprintReviewPremiumMcp(), tier: 'individual' as Tier }] : []),
            ],
            why: $LL.pricingSprintReviewWhy(),
          },
        ]
      : []),
    {
      id: 'storyboard',
      icon: MapIcon,
      name: 'Story Mapping',
      summary: 'Lay out goals, columns and stories to plan releases with the whole team.',
      free: [
        { text: 'Story Mapping with goals, columns and stories' },
        { text: 'Personas and a color legend on every map' },
        { text: 'Release lanes with points and progress for every goal' },
        { text: 'Assignees, due dates, labels, acceptance criteria and dependencies' },
        { text: 'Workshop mode with a timer, hidden brainstorms and dot voting' },
        { text: 'Threaded comments with emoji reactions and ' },
        { text: 'History, snapshots to restore, and an archive' },
        { text: 'Import from CSV, JSON or XML, export as JSON, CSV, XML, PNG or PDF' },
        { text: 'Duplicate a map, and copy or move stories between maps' },
      ],
      premium: [
        { text: 'Create Jira issues from stories', tier: 'individual' },
        { text: 'Attach files to stories', tier: 'individual' },
        { text: 'Custom persona, color legend and storyboard templates', tier: 'team' },
      ],
      why: "Start every map with your team's personas, legend and structure already in place, keep files with the stories, and turn them into Jira issues once they're ready.",
    },
    {
      id: 'checkin',
      icon: CalendarCheck,
      name: FeatureHealthCheck ? 'Check-ins and Health Checks' : 'Team Check-ins',
      summary: 'Keep a distributed team in sync without another meeting.',
      free: [
        { text: 'Async Daily Stand-ups' },
        { text: 'Submit check-ins for past and upcoming days—not just today', nowFree: true },
        { text: "See previous check-in during today's stand-up", nowFree: true },
        { text: 'Recognize teammates during daily check-ins with shared kudos', nowFree: true },
      ],
      premium: FeatureHealthCheck
        ? [
            { text: 'Squad Health Checks with anonymous responses and custom templates', tier: 'team' },
            { text: 'Share health check templates across all your teams', tier: 'organization' },
          ]
        : [],
      why: FeatureHealthCheck
        ? 'Check-ins show what the team is working on. Health checks show how the team feels about it, anonymously, so people answer honestly.'
        : 'Everything in Team Check-ins is free.',
    },
    ...(FeatureProject
      ? [
          {
            id: 'project',
            icon: FolderKanban,
            name: 'Projects',
            summary: 'Track the work itself, from backlog to done, alongside your agile sessions.',
            free: [
              { text: 'Projects with work items, several boards, backlogs, a sprint for each team, releases and a timeline' },
              { text: $LL.pricingProjectsFreeReports() },
              { text: $LL.pricingProjectsFreeBuiltIn() },
              { text: 'Automation, time tracking, and commits and pull requests on work items' },
              { text: '100 MB of images per project' },
            ],
            premium: [
              { text: 'Import issues from Jira, GitHub, a Jira XML export or a CSV file', tier: 'team' as Tier },
              { text: 'Custom work item types, statuses, priorities and fields', tier: 'team' as Tier },
              { text: 'Intake forms, work item templates and project templates', tier: 'team' as Tier },
              { text: 'Outbound webhooks for work item, sprint and release changes', tier: 'team' as Tier },
              { text: 'Attach files to work items', tier: 'team' as Tier },
              { text: 'Collaborate with clients, vendors, and stakeholders in shared projects', tier: 'team' as Tier },
              { text: 'Workload across the projects of a team, department or organization', tier: 'team' as Tier },
              { text: $LL.pricingProjectsPremiumPortal(), tier: 'team' as Tier },
              { text: '200 MB of images per project, twice the free amount', tier: 'team' as Tier },
            ],
            why: 'Everyday tracking and reports are free. Pay when you want to bring an existing backlog over, model your own workflow, let others send in requests, connect other tools, or invite the people outside your organization who need to see the work.',
          },
        ]
      : []),
    ...(AppConfig.FeatureSketchboard
      ? [
          {
            id: 'sketchboards',
            icon: PenTool,
            name: $LL.sketchboards(),
            summary: $LL.pricingSketchSummary(),
            free: [
              { text: $LL.pricingSketchFreeCanvas() },
              { text: $LL.pricingSketchFreeTogether() },
              { text: $LL.pricingSketchFreeReview() },
              { text: $LL.pricingSketchFreeExport() },
              ...(FeatureWiki ? [{ text: $LL.pricingSketchFreeWiki() }] : []),
            ],
            premium: [
              ...(AppConfig.FeatureSketchboardPublicLinks
                ? [{ text: $LL.pricingSketchPremiumLinks(), tier: 'team' as Tier }]
                : []),
              { text: $LL.pricingSketchPremiumTemplates(), tier: 'team' as Tier },
            ],
            why: AppConfig.FeatureSketchboardPublicLinks ? $LL.pricingSketchWhy() : $LL.pricingSketchWhyTemplates(),
          },
        ]
      : []),
    ...(FeatureProject
      ? [
          {
            id: 'diagrams',
            icon: Shapes,
            name: $LL.landingToolDiagramsName(),
            summary: $LL.pricingDiagramsSummary(),
            free: [
              { text: $LL.pricingDiagramsFreeEditor() },
              { text: $LL.pricingDiagramsFreeTogether() },
              { text: $LL.pricingDiagramsFreeImport() },
              { text: $LL.pricingDiagramsFreeImages() },
              ...(FeatureWiki ? [{ text: $LL.pricingDiagramsFreeWiki() }] : []),
            ],
            premium: [
              ...(FeatureDiagramPublicLinks
                ? [{ text: $LL.pricingDiagramsPremiumLinks(), tier: 'team' as Tier }]
                : []),
              { text: $LL.pricingDiagramsPremiumTemplates(), tier: 'team' as Tier },
            ],
            why: FeatureDiagramPublicLinks ? $LL.pricingDiagramsWhy() : $LL.pricingDiagramsWhyTemplates(),
          },
        ]
      : []),
    ...(FeatureProject
      ? [
          {
            id: 'planning',
            icon: Route,
            name: $LL.pricingPlanningName(),
            summary: $LL.pricingPlanningSummary(),
            free: [{ text: $LL.pricingPlanningFreeRoadmaps() }, { text: $LL.pricingPlanningFreeRead() }],
            premium: [
              { text: $LL.pricingPlanningPremiumObjectives(), tier: 'team' as Tier },
              { text: $LL.pricingPlanningPremiumInitiatives(), tier: 'team' as Tier },
              { text: $LL.pricingPlanningPremiumServices(), tier: 'team' as Tier },
            ],
            why: $LL.pricingPlanningWhy(),
          },
        ]
      : []),
    ...(FeatureWiki
      ? [
          {
            id: 'wiki',
            icon: BookOpen,
            name: 'Wiki',
            summary: 'Keep how you work, what you decided and what you are building in writing, beside the work.',
            free: [
              { text: 'A wiki for every organization, team and project, with pages in a tree' },
              { text: 'Rich text or Markdown, page history with restore, and live editing together' },
              { text: 'Links to work items, mentions, search, and Markdown import and export' },
              { text: 'Images in pages, counted in the 100 MB of images per project' },
              { text: $LL.pricingWikiFreeKnowledge() },
              { text: $LL.pricingWikiFreeNotion() },
              { text: $LL.pricingWikiFreeSignoff() },
            ],
            premium: [
              { text: 'Attach files to wiki pages', tier: 'team' as Tier },
              { text: 'Page templates', tier: 'team' as Tier },
              { text: 'Read only public links to single pages', tier: 'team' as Tier },
              { text: 'Import from Confluence', tier: 'team' as Tier },
              { text: $LL.pricingWikiPremiumRestrict(), tier: 'team' as Tier },
            ],
            why: 'Writing and keeping a wiki is free. Pay for files, templates, sharing a page outside the app, and bringing over an existing Confluence space.',
          },
        ]
      : []),
    ...(FeatureMCP
      ? [
          {
            id: 'mcp',
            icon: Bot,
            name: 'AI Agents',
            summary: 'Let your own AI tools look up your work and keep work items current, through MCP.',
            free: [],
            premium: [
              {
                text: `Connect AI agents over the Model Context Protocol to read your projects, sprints, reports and teams, and to create and update work items${FeatureWiki ? ' and wiki pages' : ''}`,
                tier: 'individual' as Tier,
              },
            ],
            why: 'Agents sign in with your API key and can only do what you can. Voting, retro feedback and check-ins stay with people.',
          },
        ]
      : []),
    ...(OrganizationsEnabled
      ? [
          {
            id: 'people',
            icon: Sprout,
            name: $LL.pricingPeopleName(),
            summary: $LL.pricingPeopleSummary(),
            free: [
              { text: $LL.pricingPeopleFreeStructure() },
              { text: $LL.pricingPeopleFreeSkills() },
              { text: $LL.pricingPeopleFreeReviews() },
              { text: $LL.pricingPeopleFreeGrowth() },
              { text: $LL.pricingPeopleFreeRecognition() },
            ],
            premium: [
              { text: $LL.pricingPeoplePremiumTemplates(), tier: 'team' as Tier },
              ...(FeatureProjectWebhooks
                ? [{ text: $LL.pricingPeoplePremiumWebhooks(), tier: 'organization' as Tier }]
                : []),
            ],
            why: FeatureProjectWebhooks ? $LL.pricingPeopleWhy() : $LL.pricingPeopleWhyNoWebhooks(),
          },
        ]
      : []),
    {
      id: 'organization',
      icon: Building,
      name: 'Teams and Organizations',
      summary: 'Group people into teams, departments and organizations with their own roles.',
      free: [{ text: 'Teams, departments and organizations with member roles' }],
      premium: [
        {
          text: 'Configure Organization default settings for creating Team Retrospectives and Planning Poker sessions',
          tier: 'organization',
        },
        { text: 'Share custom templates, tags and estimation scales across all your teams', tier: 'organization' },
        {
          text: 'Single sign-on: let members sign in through your own OpenID Connect identity provider, and require it for your email domains',
          tier: 'organization',
        },
      ],
      why: 'Set things up once and every team starts from the same templates, scales and defaults, and your people sign in with the identity provider you already run.',
    },
  ]);

  const reasons = [
    {
      icon: Plug,
      title: 'Bring your backlog with you',
      text: 'Connect Jira, GitHub, GitLab, Linear, Forgejo and Confluence to import stories, write estimates back and publish results.',
    },
    {
      icon: SwatchBook,
      title: 'Make every session your own',
      text: 'Custom estimation scales, retro templates and tags, storyboard personas and default settings for your team.',
    },
    ...(FeatureHealthCheck
      ? [
          {
            icon: HeartPulse,
            title: 'Know how your team is really doing',
            text: 'Squad Health Checks collect anonymous responses so you can spot trouble before it shows up in a retro.',
          },
        ]
      : []),
    {
      icon: Users,
      title: 'One subscription covers everyone',
      text: 'A Team subscription gives every member the Individual features. An Organization subscription covers every team in it.',
    },
  ];

  let selectedPaymentPeriod = $state('month');

  const priceKey = $derived(selectedPaymentPeriod === 'month' ? 'MonthPrice' : 'YearPrice');
  const periodLabel = $derived(selectedPaymentPeriod === 'month' ? 'mo' : 'yr');

  function togglePaymentPeriod() {
    selectedPaymentPeriod = selectedPaymentPeriod === 'month' ? 'year' : 'month';
  }

  function checkoutLink(plan: { MonthCheckoutLink: string; YearCheckoutLink: string }) {
    const link = selectedPaymentPeriod === 'month' ? plan.MonthCheckoutLink : plan.YearCheckoutLink;
    return `${link}?prefilled_email=${$user.email}&client_reference_id=${$user.id}`;
  }

  onMount(() => window.scrollTo(0, 0));
</script>

{#snippet planItem(Icon: Component, text: string, color: string, bold = false)}
  <li class="flex items-start gap-3">
    <span class="flex-shrink-0 w-7 h-7 flex items-center justify-center rounded-full {color}">
      <Icon class="w-4 h-4" />
    </span>
    <span class="pt-0.5 text-gray-700 dark:text-gray-300 {bold ? 'font-bold' : 'font-medium'}">{text}</span>
  </li>
{/snippet}

{#snippet nowFreeBadge()}
  <span
    class="ms-2 inline-block whitespace-nowrap rounded-full bg-green-100 px-2 py-0.5 text-xs font-bold uppercase tracking-wide text-green-700 dark:bg-green-900/40 dark:text-green-300"
    >Now free</span
  >
{/snippet}

<div
  class="bg-gradient-to-br from-white to-slate-200 dark:from-gray-900 dark:to-gray-800 min-h-screen text-gray-900 dark:text-white font-sans transition-colors duration-300"
>
  <div class="container mx-auto px-4 py-16">
    <h1 class="text-5xl sm:text-6xl font-extrabold text-center mb-4 leading-tight">
      <span
        class="bg-clip-text text-transparent bg-gradient-to-r from-purple-600 to-pink-600 dark:from-purple-400 dark:to-pink-600"
      >
        Elevate Your Agile Workflow
      </span>
    </h1>
    <p class="text-xl text-center mb-12 max-w-3xl mx-auto text-gray-600 dark:text-gray-300">
      Every core tool is free with no user limits. Subscribe to connect the tools your team already uses, shape each
      session around how you work, and roll it out across every team.
    </p>

    <PayPeriodToggle {selectedPaymentPeriod} {togglePaymentPeriod} />

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-8">
      <!-- Starter Plan -->
      <PlanBox>
        <h2 class="text-2xl font-bold mb-4 text-purple-600 dark:text-purple-300">STARTER</h2>
        <p class="text-5xl font-bold mb-4">Free</p>
        <p class="mb-6 text-gray-600 dark:text-gray-400">Perfect for small teams just getting started</p>
        {#if $user.rank && $user.rank !== 'GUEST'}
          <p class="w-full py-3 px-6 mb-8 text-green-600 dark:text-lime-400 text-center font-bold">
            Already registered.
          </p>
        {:else}
          <a
            href="{appRoutes.register}/subscription"
            class="w-full inline-block text-center bg-gray-200 dark:bg-gray-700 text-gray-900 dark:text-white font-bold py-3 px-6 rounded-full mb-8 hover:bg-gray-300 dark:hover:bg-gray-600 transition duration-300"
            >Register
          </a>
        {/if}
        <ul class="space-y-4">
          {@render planItem(Target, 'Planning Poker', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {@render planItem(RefreshCw, 'Sprint Retrospectives', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {#if FeatureSprintReview}
            {@render planItem(Presentation, $LL.sprintReviews(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {/if}
          {@render planItem(MapIcon, 'Story Mapping', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {@render planItem(CalendarCheck, 'Async Daily Stand-ups', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {#if FeatureProject}
            {@render planItem(FolderKanban, 'Projects', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {/if}
          {#if AppConfig.FeatureSketchboard}
            {@render planItem(PenTool, $LL.sketchboards(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {/if}
          {#if FeatureProject}
            {@render planItem(Shapes, $LL.landingToolDiagramsName(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {/if}
          {#if FeatureProject}
            {@render planItem(Route, $LL.pricingPlanFreePlanning(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {/if}
          {#if FeatureWiki}
            {@render planItem(BookOpen, 'Wiki', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {/if}
          {#if OrganizationsEnabled}
            {@render planItem(Sprout, $LL.pricingPlanFreePeople(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
          {/if}
          {@render planItem(Users, 'No User Limits', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
        </ul>
      </PlanBox>

      <!-- Individual Plan -->
      {#if plans.individual.enabled}
        <PlanBox>
          <h2 class="text-2xl font-bold mb-4 text-blue-600 dark:text-blue-300">Individual</h2>
          <p class="text-5xl font-bold mb-4">
            ${Subscription.Individual[priceKey]}
            &nbsp;<span class="text-2xl">/{periodLabel}</span>
          </p>
          <p class="mb-6 text-gray-600 dark:text-gray-400">For the person who runs the sessions</p>
          <SubscribeButton>
            <a
              class="w-full inline-block text-center bg-gradient-to-r from-blue-500 to-purple-600 text-white font-bold py-3 px-6 rounded-full mb-8 hover:from-blue-600 hover:to-purple-700 transition duration-300"
              href={checkoutLink(Subscription.Individual)}
              target="_blank"
            >
              Subscribe Now
            </a>
          </SubscribeButton>
          <ul class="space-y-4">
            {@render planItem(Zap, 'All Starter Features plus', 'bg-blue-100 text-blue-600 dark:bg-blue-800 dark:text-blue-300', true)}
            {@render planItem(Plug, 'Connect Jira, GitHub, GitLab, Linear, Forgejo and Confluence', 'bg-blue-100 text-blue-600 dark:bg-blue-800 dark:text-blue-300')}
            {@render planItem(Target, 'Import stories and write estimates back', 'bg-blue-100 text-blue-600 dark:bg-blue-800 dark:text-blue-300')}
            {@render planItem(RefreshCw, 'Publish retros and create Jira issues', 'bg-blue-100 text-blue-600 dark:bg-blue-800 dark:text-blue-300')}
            {#if FeatureMCP}
              {@render planItem(Bot, 'Connect your AI agents to your work through MCP', 'bg-blue-100 text-blue-600 dark:bg-blue-800 dark:text-blue-300')}
            {/if}
            {#if FeatureUserAvatarUploads}
              {@render planItem(CircleUser, 'Upload your own profile picture as your avatar', 'bg-blue-100 text-blue-600 dark:bg-blue-800 dark:text-blue-300')}
            {/if}
          </ul>
        </PlanBox>
      {/if}

      <!-- Team Plan -->
      {#if plans.team.enabled}
        <PlanBoxRecommended>
          <h2 class="text-2xl font-bold mb-4 text-purple-600 dark:text-purple-300">TEAM</h2>
          <p class="text-5xl font-bold mb-4">
            ${Subscription.Team[priceKey]}
            &nbsp;<span class="text-2xl">/{periodLabel}</span>
          </p>
          <p class="mb-6 text-gray-700 dark:text-gray-300">Empower your entire team with premium features</p>
          <SubscribeButton>
            <a
              class="w-full inline-block text-center bg-gradient-to-r from-purple-500 to-pink-500 text-white font-bold py-3 px-6 rounded-full mb-8 hover:from-purple-600 hover:to-pink-600 transition duration-300 transform hover:-translate-y-1"
              href={checkoutLink(Subscription.Team)}
              target="_blank"
            >
              Subscribe Now
            </a>
          </SubscribeButton>
          <ul class="space-y-4">
            {@render planItem(Zap, 'Individual features for every team member, plus', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300', true)}
            {@render planItem(SwatchBook, 'Custom scales, retro templates, tags and storyboard templates', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {@render planItem(Settings, 'Team default settings for new sessions', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {#if FeatureHealthCheck}
              {@render planItem(HeartPulse, 'Squad Health Checks', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {/if}
            {#if FeatureProject}
              {@render planItem(FolderKanban, 'Project imports, custom workflows, forms, webhooks, attachments and outside collaborators', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {/if}
            {#if AppConfig.FeatureSketchboard}
              {@render planItem(PenTool, AppConfig.FeatureSketchboardPublicLinks ? $LL.pricingPlanTeamSketch() : $LL.pricingPlanTeamSketchTemplates(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {/if}
            {#if FeatureProject}
              {@render planItem(Shapes, FeatureDiagramPublicLinks ? $LL.pricingPlanTeamDiagrams() : $LL.pricingPlanTeamDiagramTemplates(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {/if}
            {#if FeatureProject}
              {@render planItem(Route, $LL.pricingPlanTeamPlanning(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {/if}
            {#if OrganizationsEnabled}
              {@render planItem(ClipboardList, $LL.pricingPlanTeamReviews(), 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {/if}
            {#if FeatureWiki}
              {@render planItem(BookOpen, 'Wiki files, page templates, public page links and Confluence import', 'bg-purple-100 text-purple-600 dark:bg-purple-800 dark:text-purple-300')}
            {/if}
          </ul>
        </PlanBoxRecommended>
      {/if}

      <!-- Organization Plan -->
      {#if plans.organization.enabled}
        <PlanBox>
          <h2 class="text-2xl font-bold mb-4 text-green-600 dark:text-green-300">Organization</h2>
          <p class="text-5xl font-bold mb-4">
            ${Subscription.Organization[priceKey]}
            &nbsp;<span class="text-2xl">/{periodLabel}</span>
          </p>
          <p class="mb-6 text-gray-600 dark:text-gray-400">Cost savings for companies with multiple teams</p>
          <SubscribeButton>
            <a
              class="w-full inline-block text-center bg-gradient-to-r from-green-500 to-blue-500 text-white font-bold py-3 px-6 rounded-full mb-8 hover:from-green-600 hover:to-blue-600 transition duration-300"
              href={checkoutLink(Subscription.Organization)}
              target="_blank"
            >
              Subscribe Now
            </a>
          </SubscribeButton>
          <ul class="space-y-4">
            {@render planItem(Zap, 'Team features for every team in the organization, plus', 'bg-green-100 text-green-600 dark:bg-green-800 dark:text-green-300', true)}
            {@render planItem(Settings, 'Organization default settings', 'bg-green-100 text-green-600 dark:bg-green-800 dark:text-green-300')}
            {@render planItem(SwatchBook, 'Templates, tags and scales shared across all your teams', 'bg-green-100 text-green-600 dark:bg-green-800 dark:text-green-300')}
            {@render planItem(KeyRound, 'Single sign-on with your identity provider', 'bg-green-100 text-green-600 dark:bg-green-800 dark:text-green-300')}
            {#if OrganizationsEnabled && FeatureProjectWebhooks}
              {@render planItem(Webhook, $LL.pricingPlanOrgWebhooks(), 'bg-green-100 text-green-600 dark:bg-green-800 dark:text-green-300')}
            {/if}
          </ul>
        </PlanBox>
      {/if}
    </div>

    <div class="mt-10 text-center">
      <a
        href="#feature-breakdown"
        class="inline-flex items-center gap-2 font-semibold text-purple-600 dark:text-purple-300 hover:underline"
      >
        Compare every feature
        <ArrowDown class="w-4 h-4" />
      </a>
    </div>

    <!-- Why subscribe -->
    <section class="mt-24" aria-labelledby="why-subscribe">
      <h2 id="why-subscribe" class="text-3xl sm:text-4xl font-bold text-center mb-4">Why teams subscribe</h2>
      <p class="text-lg text-center mb-12 max-w-2xl mx-auto text-gray-600 dark:text-gray-300">
        Free gets your team collaborating. Premium connects Thunderdome to the rest of your workflow and makes it yours.
      </p>
      <div class="grid grid-cols-1 sm:grid-cols-2 {reasons.length === 4 ? 'lg:grid-cols-4' : 'lg:grid-cols-3'} gap-6">
        {#each reasons as reason (reason.title)}
          <div
            class="rounded-2xl p-6 bg-white/70 dark:bg-gray-800/70 border border-gray-200 dark:border-gray-700 shadow-sm"
          >
            <div
              class="w-12 h-12 mb-4 flex items-center justify-center rounded-xl bg-gradient-to-br from-purple-500 to-pink-500 text-white"
            >
              <reason.icon class="w-6 h-6" />
            </div>
            <h3 class="text-lg font-bold mb-2">{reason.title}</h3>
            <p class="text-gray-600 dark:text-gray-400">{reason.text}</p>
          </div>
        {/each}
      </div>
    </section>

    <!-- Feature breakdown -->
    <section id="feature-breakdown" class="mt-24 scroll-mt-8" aria-labelledby="feature-breakdown-title">
      <h2 id="feature-breakdown-title" class="text-3xl sm:text-4xl font-bold text-center mb-4">Feature by feature</h2>
      <p class="text-lg text-center mb-6 max-w-2xl mx-auto text-gray-600 dark:text-gray-300">
        What every tool includes for free, and what a subscription adds.
      </p>
      <p class="text-sm text-center mb-12 text-gray-500 dark:text-gray-400">
        Each premium feature names the first plan that includes it. Every plan includes the ones before it.
      </p>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        {#each tools as tool (tool.id)}
          <article
            class="flex flex-col rounded-2xl overflow-hidden bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-sm"
            aria-labelledby="tool-{tool.id}"
          >
            <header class="flex items-start gap-4 p-6 border-b border-gray-200 dark:border-gray-700">
              <span
                class="flex-shrink-0 w-12 h-12 flex items-center justify-center rounded-xl bg-purple-100 text-purple-600 dark:bg-purple-900/60 dark:text-purple-300"
              >
                <tool.icon class="w-6 h-6" />
              </span>
              <div>
                <h3 id="tool-{tool.id}" class="text-xl font-bold">{tool.name}</h3>
                <p class="text-gray-600 dark:text-gray-400">{tool.summary}</p>
              </div>
            </header>

            <div class="grid grid-cols-1 sm:grid-cols-2 flex-1">
              <div class="p-6">
                <h4 class="text-xs font-bold uppercase tracking-wider text-gray-500 dark:text-gray-400 mb-4">Free</h4>
                {#if tool.free.length === 0}
                  <p class="text-gray-600 dark:text-gray-400">Nothing here is free: it's a premium feature.</p>
                {/if}
                <ul class="space-y-3">
                  {#each tool.free as item (item.text)}
                    <li class="flex items-start gap-2">
                      <Check class="w-5 h-5 mt-0.5 flex-shrink-0 text-green-600 dark:text-green-400" />
                      <span class="text-gray-700 dark:text-gray-300">
                        {item.text}{#if item.nowFree}{@render nowFreeBadge()}{/if}
                      </span>
                    </li>
                  {/each}
                </ul>
              </div>

              <div
                class="p-6 bg-gradient-to-br from-purple-50 to-pink-50 dark:from-purple-900/20 dark:to-pink-900/10 border-t sm:border-t-0 sm:border-s border-gray-200 dark:border-gray-700"
              >
                <h4
                  class="flex items-center gap-1 text-xs font-bold uppercase tracking-wider text-purple-600 dark:text-purple-300 mb-4"
                >
                  <Sparkles class="w-4 h-4" />
                  Premium
                </h4>
                {#if tool.premium.length}
                  <ul class="space-y-3">
                    {#each tool.premium as item (item.text)}
                      {@const plan = planFor(item.tier)}
                      <li class="flex items-start gap-2">
                        <Sparkles class="w-5 h-5 mt-0.5 flex-shrink-0 text-purple-500 dark:text-purple-400" />
                        <span class="text-gray-700 dark:text-gray-300">
                          {item.text}
                          {#if plan}
                            <span
                              class="ms-1 inline-block rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap {plan.badge}"
                              >{plan.name}</span
                            >
                          {/if}
                        </span>
                      </li>
                    {/each}
                  </ul>
                {:else}
                  <p class="text-gray-600 dark:text-gray-400">Nothing extra to buy: it's all included for free.</p>
                {/if}
              </div>
            </div>

            <p
              class="px-6 py-4 text-sm font-medium text-purple-900 bg-purple-100/70 dark:text-purple-100 dark:bg-purple-900/40"
            >
              {tool.why}
            </p>
          </article>
        {/each}
      </div>
    </section>

    <!-- Divider between the hosted plans and self-hosting -->
    <div class="mt-24 flex items-center gap-4" role="separator" aria-labelledby="self-hosted-divider">
      <div class="flex-1 border-t-2 border-dashed border-gray-300 dark:border-gray-600"></div>
      <span
        id="self-hosted-divider"
        class="text-sm font-bold uppercase tracking-wider text-gray-500 dark:text-gray-400 text-center"
        >{$LL.pricingSovereignDivider()}</span
      >
      <div class="flex-1 border-t-2 border-dashed border-gray-300 dark:border-gray-600"></div>
    </div>

    <div class="mt-12 mb-16">
      <div
        class="bg-gradient-to-r from-indigo-500 to-purple-600 dark:from-indigo-700 dark:to-purple-800 rounded-3xl overflow-hidden shadow-2xl"
      >
        <div class="md:flex">
          <div class="md:w-1/2 p-12">
            <p
              class="inline-flex items-center gap-2 mb-4 rounded-full bg-white/20 px-4 py-1 text-sm font-bold text-white"
            >
              <Sparkles class="w-4 h-4" />
              {$LL.pricingSovereignBadge()}
            </p>
            <h2 class="text-4xl font-bold text-white mb-6">
              <ShieldCheck class="w-8 h-8 inline me-3" />
              {$LL.pricingSovereignTitle()}
            </h2>
            <p class="text-xl text-indigo-100 mb-8">
              {$LL.pricingSovereignIntro()}
            </p>
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
              <ul class="space-y-3">
                <li class="flex items-start text-white">
                  <Check class="w-5 h-5 me-3 mt-1 flex-shrink-0 text-green-300" />
                  <span>{$LL.pricingSovereignBulletData()}</span>
                </li>
                <li class="flex items-start text-white">
                  <Check class="w-5 h-5 me-3 mt-1 flex-shrink-0 text-green-300" />
                  <span>{$LL.pricingSovereignBulletSso()}</span>
                </li>
                <li class="flex items-start text-white">
                  <Check class="w-5 h-5 me-3 mt-1 flex-shrink-0 text-green-300" />
                  <span>{$LL.pricingSovereignBulletFees()}</span>
                </li>
              </ul>
              <ul class="space-y-3">
                <li class="flex items-start text-white">
                  <Check class="w-5 h-5 me-3 mt-1 flex-shrink-0 text-green-300" />
                  <span>{$LL.pricingSovereignBulletDeploy()}</span>
                </li>
                <li class="flex items-start text-white">
                  <Check class="w-5 h-5 me-3 mt-1 flex-shrink-0 text-green-300" />
                  <span>{$LL.pricingSovereignBulletLicense()}</span>
                </li>
                <li class="flex items-start text-white">
                  <Check class="w-5 h-5 me-3 mt-1 flex-shrink-0 text-green-300" />
                  <span>{$LL.pricingSovereignBulletDonate()}</span>
                </li>
              </ul>
            </div>
            <div class="flex flex-wrap gap-4">
              {#if SubscriptionsEnabled}
                <a
                  href={appRoutes.selfHosting}
                  class={primaryLinkClasses}
                  >{$LL.selfHostingExplore()}</a
                >
              {/if}
              <a
                href={appRoutes.openSource}
                class={SubscriptionsEnabled ? outlineLinkClasses : primaryLinkClasses}
                >{$LL.pricingSovereignWhyOpenSource()}</a
              >
              {#if !SubscriptionsEnabled}
                <a
                  href="{RepoURL}/blob/main/docs/INSTALLATION.md"
                  target="_blank"
                  class={outlineLinkClasses}
                  >📚 {$LL.pricingSovereignInstallGuide()}</a
                >
              {/if}
              <a
                href={RepoURL}
                target="_blank"
                class="border-2 border-white text-white hover:bg-white hover:text-indigo-600 font-bold py-3 px-6 rounded-full transition duration-300"
                ><GithubIcon class="me-2" width={22} /> {$LL.pricingSovereignViewGithub()}</a
              >
            </div>
          </div>
          <div class="md:w-1/2 p-12 flex items-center justify-center">
            <div class="relative w-full max-w-sm">
              <!-- Server Icon Illustration -->
              <div class="relative">
                <div
                  class="absolute inset-0 bg-gradient-to-br from-white/20 to-white/5 rounded-2xl transform rotate-6 scale-105"
                ></div>
                <div class="relative bg-white/15 backdrop-blur-sm rounded-2xl p-8 border border-white/20">
                  <div class="text-center">
                    <div class="inline-flex items-center justify-center w-20 h-20 bg-white/20 rounded-full mb-4">
                      <Settings class="w-10 h-10 text-white" />
                    </div>
                    <h3 class="text-2xl font-bold text-white mb-2">{$LL.pricingSovereignCardTitle()}</h3>
                    <p class="text-indigo-100 mb-4">{$LL.pricingSovereignCardSubtitle()}</p>
                    <div class="space-y-2">
                      <div class="flex items-center justify-center space-x-2 text-white/80">
                        <div class="w-2 h-2 bg-green-400 rounded-full"></div>
                        <span>{$LL.pricingSovereignDocker()}</span>
                      </div>
                      <div class="flex items-center justify-center space-x-2 text-white/80">
                        <div class="w-2 h-2 bg-blue-400 rounded-full"></div>
                        <span>{$LL.pricingSovereignCloud()}</span>
                      </div>
                      <div class="flex items-center justify-center space-x-2 text-white/80">
                        <div class="w-2 h-2 bg-purple-400 rounded-full"></div>
                        <span>{$LL.pricingSovereignSecure()}</span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</div>
