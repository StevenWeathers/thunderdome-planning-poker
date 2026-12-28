<script lang="ts">
  import { AppConfig, appRoutes } from '../config';
  import { user } from '../stores';
  import {
    BookOpen,
    Bot,
    Building,
    CalendarCheck,
    FolderKanban,
    HeartPulse,
    Map as MapIcon,
    Goal,
    Plug,
    RefreshCw,
    Route,
    Shapes,
    PenTool,
    Presentation,
    Target,
    Users,
    Zap,
  } from '@lucide/svelte';
  import LL from '../i18n/i18n-svelte';
  import { diagramFeature } from '../components/landing/diagramFeature';
  import { sketchboardFeature } from '../components/landing/sketchboardFeature';
  import Countries from '../components/user/Countries.svelte';
  import HeroSection from '../components/landing/HeroSection.svelte';
  import FeatureSection from '../components/landing/FeatureSection.svelte';
  import IntegrationsSection from '../components/landing/IntegrationsSection.svelte';
  import FinalCTA from '../components/landing/FinalCTA.svelte';
  import { onMount } from 'svelte';
  import type { Component } from 'svelte';
  import type { ApiClient } from '../types/apiclient';
  import GithubIcon from '../components/icons/Github.svelte';

  interface Props {
    xfetch: ApiClient;
  }

  let { xfetch }: Props = $props();

  const {
    ShowActiveCountries,
    RepoURL,
    FeatureHealthCheck,
    FeatureSprintReview,
    FeatureProject,
    FeatureWiki,
    FeatureMCP,
    OrganizationsEnabled,
    SubscriptionsEnabled,
  } = AppConfig;

  const slogans = [
    'Empower Your Agile Teams',
    'Release the Thunder in Your Agile Process',
    "Storm Through Your Team's Sprints",
    'Electrifying Your Agile Experience',
    'The Arena Where Agile Teams Excel',
    'Bringing the Energy Back to Agile',
    'Harness the Storm, Master the Sprint',
    "Amplify Your Team's Agile Potential",
  ];

  // self-hosted instances without subscriptions include everything
  const customNote = SubscriptionsEnabled ? ' (custom ones on Team and Organization plans)' : '';
  const teamPlans = SubscriptionsEnabled ? 'Team and Organization plans' : undefined;
  const paidPlans = SubscriptionsEnabled ? 'Included in every paid plan' : undefined;
  // the sections after the ones every instance has are numbered in the order they appear, to alternate sides
  const reviewSections = FeatureSprintReview ? 1 : 0;
  const sketchSections = AppConfig.FeatureSketchboard ? 1 : 0;
  // how many of the optional sections before the ones numbered here are shown
  const earlierSections = reviewSections + (FeatureHealthCheck ? 1 : 0);
  const sketchboardIndex = (FeatureProject ? 5 : 4) + earlierSections;
  const diagramsIndex = 5 + earlierSections + sketchSections;
  const planningIndex = diagramsIndex + 1;
  const goalsIndex = planningIndex + 1;
  const wikiIndex = 4 + earlierSections + (FeatureProject ? 4 : 0) + sketchSections;
  const mcpIndex = wikiIndex + (FeatureWiki ? 1 : 0);
  const organizationsIndex = mcpIndex + (FeatureMCP ? 1 : 0);

  const randomSlogan = slogans[Math.floor(Math.random() * slogans.length)];

  interface Tool {
    id: string;
    icon: Component;
    name: string;
    summary: string;
  }

  const tools: Tool[] = $derived([
    { id: 'poker', icon: Target, name: 'Planning Poker', summary: 'Estimate together: live, on your own time or by sorting.' },
    {
      id: 'retro',
      icon: RefreshCw,
      name: 'Retrospectives',
      summary: 'Turn honest feedback into action items that get done.',
    },
    ...(FeatureSprintReview
      ? [
          {
            id: 'sprint-review',
            icon: Presentation,
            name: $LL.sprintReviews(),
            summary: $LL.landingSprintReviewSummary(),
          },
        ]
      : []),
    { id: 'storyboard', icon: MapIcon, name: 'Story Mapping', summary: 'Plan releases around the user journey.' },
    {
      id: 'checkins',
      icon: CalendarCheck,
      name: 'Daily Standup',
      summary: 'Async standups that surface blockers fast.',
    },
    ...(FeatureHealthCheck
      ? [
          {
            id: 'health',
            icon: HeartPulse,
            name: 'Squad Health Checks',
            summary: 'Anonymous pulse checks on how the team is doing.',
          },
        ]
      : []),
    ...(FeatureProject
      ? [
          {
            id: 'projects',
            icon: FolderKanban,
            name: 'Projects',
            summary: FeatureWiki
              ? 'Track the work itself with boards, sprints, reports and a wiki.'
              : 'Track the work itself with boards, sprints and reports.',
          },
        ]
      : []),
    ...(AppConfig.FeatureSketchboard
      ? [
          {
            id: 'sketchboards',
            icon: PenTool,
            name: $LL.sketchboards(),
            summary: $LL.landingToolSketchSummary(),
          },
        ]
      : []),
    ...(FeatureProject
      ? [
          {
            id: 'diagrams',
            icon: Shapes,
            name: $LL.landingToolDiagramsName(),
            summary: $LL.landingToolDiagramsSummary(),
          },
          {
            id: 'planning',
            icon: Route,
            name: $LL.landingToolPlanningName(),
            summary: $LL.landingToolPlanningSummary(),
          },
          {
            id: 'goals',
            icon: Goal,
            name: $LL.landingToolGoalsName(),
            summary: $LL.landingToolGoalsSummary(),
          },
        ]
      : []),
    ...(FeatureWiki
      ? [
          {
            id: 'wiki',
            icon: BookOpen,
            name: 'Wiki',
            summary: 'Write down how your team, department and organization work.',
          },
        ]
      : []),
    ...(FeatureMCP
      ? [
          {
            id: 'mcp',
            icon: Bot,
            name: 'AI Agents',
            summary: 'Let your own AI tools look up your work, while the team stays in charge.',
          },
        ]
      : []),
    ...(OrganizationsEnabled
      ? [
          {
            id: 'organizations',
            icon: Building,
            name: $LL.landingToolOrganizationsName(),
            summary: $LL.landingToolOrganizationsSummary(),
          },
        ]
      : []),
    {
      id: 'integrations',
      icon: Plug,
      name: 'Integrations',
      summary: 'Bring stories in from Jira, GitHub and more.',
    },
  ]);

  onMount(() => window.scrollTo(0, 0));
</script>

<svelte:head>
  <title>{$LL.appName()}: {FeatureSprintReview ? $LL.appSubtitleReviews() : $LL.appSubtitle()}</title>
</svelte:head>

<main class="bg-gray-100 dark:bg-gray-900">
  <HeroSection
    title={`<span class="block bg-clip-text text-transparent bg-gradient-to-r from-yellow-thunder to-orange-500">Thunderdome</span>${randomSlogan}`}
    subtitle={FeatureSprintReview
      ? $LL.landingHeroSubtitleReviews()
      : 'Transform your agile ceremonies from time-wasters into team-builders. Get the tools that make Planning Poker, retrospectives, and story mapping actually work for remote and in-person teams.'}
    primaryCta={$user.id ? 'Start Planning' : 'Get Started Free'}
    primaryHref={$user.id ? appRoutes.games : appRoutes.register}
    secondaryCta="Explore Features"
    highlights={['Free with no user limits', 'Open source', 'Hosted for you or self-hosted']}
    shot={{ name: 'poker_game', alt: $LL.appPreviewAlt() }}
  />

  <section id="features" class="container mx-auto px-4 pt-24 pb-8 scroll-mt-8" aria-labelledby="features-title">
    <div class="text-center mb-12">
      <div class="title-line bg-yellow-thunder mx-auto"></div>
      <h2 id="features-title" class="text-4xl font-semibold font-rajdhani uppercase dark:text-white mb-4">
        Every Agile Ceremony, One Arena
      </h2>
      <p class="text-xl text-gray-600 dark:text-gray-400 max-w-3xl mx-auto">
        From refinement to retro, Thunderdome keeps your whole team in the same place, whether they're in the room or
        across the world.
      </p>
    </div>
    <ul class="grid grid-cols-1 sm:grid-cols-2 {tools.length > 6 ? 'lg:grid-cols-4' : 'lg:grid-cols-3'} gap-4">
      {#each tools as tool (tool.id)}
        <li>
          <a
            href="#{tool.id}"
            class="group flex h-full items-start gap-4 rounded-2xl border border-gray-200 bg-white p-5 shadow-sm transition hover:-translate-y-0.5 hover:border-indigo-300 hover:shadow-md dark:border-gray-700 dark:bg-gray-800 dark:hover:border-indigo-500"
          >
            <span
              class="flex-shrink-0 w-11 h-11 flex items-center justify-center rounded-xl bg-gradient-to-br from-blue-600 to-indigo-700 text-white"
            >
              <tool.icon class="w-5 h-5" />
            </span>
            <span>
              <span class="block font-semibold text-gray-900 dark:text-white group-hover:text-indigo-600 dark:group-hover:text-indigo-300"
                >{tool.name}</span
              >
              <span class="block text-gray-600 dark:text-gray-400">{tool.summary}</span>
            </span>
          </a>
        </li>
      {/each}
    </ul>
  </section>

  <div class="container mx-auto px-4 py-16 space-y-28">
    <div id="poker" class="scroll-mt-8">
      <FeatureSection
        title="Planning Poker That Gets Consensus"
        description="Stop letting the loudest voice win your estimations. Get accurate story points from your whole team with bias-free voting."
        features={[
          '<strong>Live or asynchronous voting:</strong> Estimate together in real time, or let everyone vote at their own pace and meet to discuss only where you disagree',
          '<strong>Affinity Estimation:</strong> Size a large batch at once by sorting stories into point columns and comparing them with each other',
          '<strong>See where the team stands:</strong> Vote distribution, agreement and a nudge to talk when consensus is low, naming who should explain first',
          '<strong>Keep the why:</strong> A short reason with each vote, discussion notes, and a summary with CSV and markdown export when the game ends',
          `<strong>Flexible scales:</strong> Use Fibonacci, T-shirt sizes, or create custom ranges that fit your workflow${customNote}`,
          '<strong>Bring your backlog:</strong> Import stories from another game or a storyboard, so refinement picks up where planning left off',
        ]}
        shot={{ name: 'poker_results', alt: 'Planning Poker results showing how the team voted' }}
        cta={{ label: $user.id ? $LL.battleCreate() : 'Try Planning Poker', href: appRoutes.games }}
      />
    </div>

    <div id="retro" class="scroll-mt-8">
      <FeatureSection
        index={1}
        title="Retrospectives That Drive Change"
        description={'Move beyond the same old "what went well" discussions. Create psychological safety where real improvements happen.'}
        features={[
          `<strong>Battle-tested formats:</strong> Start/Stop/Continue, 4Ls, Mad/Sad/Glad, plus custom templates${customNote}`,
          '<strong>Safe space for honesty:</strong> Anonymous by default, with feedback hidden while people write so no one anchors on the first comment',
          '<strong>Group, react and vote:</strong> Cluster related feedback into themes, then vote on what to discuss first',
          '<strong>Guided discussion:</strong> Talk through the top themes one at a time, with a timer for each and threaded, mentionable comments',
          '<strong>Accountability that works:</strong> Assign action items with due dates, carry open ones into the next retro, and track ROTI and trends over time',
        ]}
        shot={{ name: 'retro_discuss', alt: 'Discussing the most voted retrospective theme with action items beside it' }}
        cta={{ label: $user.id ? 'Start a Retrospective' : 'Try Retrospectives', href: appRoutes.retros }}
      />
    </div>

    {#if FeatureSprintReview}
      <div id="sprint-review" class="scroll-mt-8" data-testid="landing-sprint-review">
        <FeatureSection
          index={2}
          title={$LL.landingSprintReviewTitle()}
          description={$LL.landingSprintReviewDescription()}
          features={[
            FeatureProject ? $LL.landingSprintReviewItemsProjects() : $LL.landingSprintReviewItems(),
            $LL.landingSprintReviewPresent(),
            FeatureProject ? $LL.landingSprintReviewFollowUpProjects() : $LL.landingSprintReviewFollowUp(),
            FeatureWiki ? $LL.landingSprintReviewKeepWiki() : $LL.landingSprintReviewKeep(),
          ]}
          shot={{ name: 'sprint_review_present', alt: $LL.sprintReviewLandingPresentAlt() }}
          cta={{
            label: $user.id ? $LL.landingSprintReviewOpen() : $LL.landingSprintReviewLearnMore(),
            href: appRoutes.sprintReviews,
          }}
        />
      </div>
    {/if}

    <div id="storyboard" class="scroll-mt-8">
      <FeatureSection
        index={2 + reviewSections}
        title="Storyboards That Tell the Real Story"
        description="Stop building features in isolation. Visualize the complete user journey and prioritize what actually matters to your users."
        features={[
          '<strong>Intuitive drag-and-drop:</strong> Reorganize stories as easily as moving sticky notes across your map',
          "<strong>Flexible story organization:</strong> Structure work with goals, columns, personas, and a color legend that fit your team's workflow",
          '<strong>Plan by release:</strong> See the map as a lane for each release, with points and progress for every goal',
          '<strong>Rich story details:</strong> Keep descriptions, acceptance criteria, assignees, due dates, points and threaded comments together where the whole team can see them',
          '<strong>Run the workshop:</strong> Timers, hidden brainstorms and dot voting, plus import, export and snapshots to keep every version',
        ]}
        shot={{ name: 'storyboard', alt: 'Storyboard with release goals, user journey columns and personas' }}
        cta={{ label: $user.id ? 'Create Storyboard' : 'Try Story Mapping', href: appRoutes.storyboards }}
      />
    </div>

    <div id="checkins" class="scroll-mt-8">
      <FeatureSection
        index={3 + reviewSections}
        title="Async Daily Standup"
        description="Skip the status updates everyone already knows. Focus your daily standup on blockers, dependencies, and what actually needs team discussion."
        features={[
          '<strong>Async standup:</strong> Everyone checks in when their day starts, for today or any other day',
          '<strong>Surface blockers fast:</strong> Participation, goals met and blockers at a glance, with a filter for what needs discussion',
          '<strong>Offer help and park topics:</strong> Teammates offer to help with a blocker, and longer talks go to a parking lot',
          '<strong>Comment and celebrate:</strong> Add context to a check-in, and recognize teammates with kudos',
        ]}
        shot={{ name: 'team_checkins', alt: 'An async daily standup with participation, goals met and blockers' }}
        cta={{ label: $LL.dailyStandupLandingLearnMore(), href: appRoutes.dailyStandup }}
      />
    </div>

    {#if FeatureHealthCheck}
      <div id="health" class="scroll-mt-8" data-testid="landing-health-checks">
        <FeatureSection
          index={4 + reviewSections}
          title="Squad Health Checks"
          description="See what is working and what isn't, then decide together what to improve. A health check is there to support your team, not to grade it."
          features={[
            '<strong>Honest answers:</strong> Responses are anonymous, and results appear only after the deadline once at least three people reply',
            '<strong>Built for conversation:</strong> Collect ratings and trends ahead of time, then spend your meeting discussing them',
            "<strong>Make it yours:</strong> Start with areas based on Spotify's Squad Health Check model, or build templates for your team and organization",
          ]}
          badge={teamPlans}
          badgeHref={teamPlans ? appRoutes.subscriptionPricing : undefined}
          shot={{ name: 'health_check', alt: 'Squad Health Check results by area' }}
          cta={{ label: $user.id ? 'Choose a Team' : 'Get Started', href: $user.id ? appRoutes.teams : appRoutes.register }}
        />
      </div>
    {/if}

    {#if FeatureProject}
      <div id="projects" class="scroll-mt-8">
        <FeatureSection
          index={4 + earlierSections}
          title="Projects That Keep Work Moving"
          description="Track the work your ceremonies plan, from backlog to done, without leaving the arena."
          features={[
            '<strong>Boards and backlogs:</strong> Work items with types, statuses, priorities, points and assignees, on as many boards as your teams need',
            '<strong>Sprints, releases and roadmaps:</strong> Run a sprint for each team at once, then follow progress on the timeline',
            '<strong>Reports that matter:</strong> Velocity, cycle time and timesheets for the whole project',
            FeatureSprintReview
              ? $LL.landingProjectsCeremoniesReviews()
              : '<strong>Connected ceremonies:</strong> Point work items in Planning Poker and link retrospectives and storyboards',
            ...(FeatureWiki
              ? ['<strong>A wiki beside the work:</strong> Write specs, decisions and how-tos, and link them to work items by key']
              : []),
            ...(SubscriptionsEnabled
              ? [
                  `<strong>Free to start:</strong> ${FeatureWiki ? 'Boards, sprints, reports and the wiki' : 'Boards, sprints and reports'} are free, with custom workflows, forms and imports on paid plans`,
                ]
              : []),
          ]}
          shot={{ name: 'project_board', alt: 'A sprint board with progress, quick filters and cards for each work item' }}
          cta={{ label: $user.id ? 'Open Projects' : 'Try Projects', href: appRoutes.projects }}
        />
      </div>
    {/if}

    {#if AppConfig.FeatureSketchboard}
      <div id="sketchboards" class="scroll-mt-8" data-testid="landing-sketchboards">
        <FeatureSection
          index={sketchboardIndex}
          {...sketchboardFeature($LL)}
          cta={{ label: $LL.landingSketchCta(), href: appRoutes.teams }}
        />
      </div>
    {/if}

    {#if FeatureProject}
      <div id="diagrams" class="scroll-mt-8" data-testid="landing-diagrams">
        <FeatureSection
          index={diagramsIndex}
          {...diagramFeature($LL)}
          cta={{ label: $LL.landingDiagramsCta(), href: appRoutes.projects }}
        />
      </div>

      <div id="planning" class="scroll-mt-8" data-testid="landing-planning">
        <FeatureSection
          index={planningIndex}
          title={$LL.landingPlanningTitle()}
          description={$LL.landingPlanningDescription()}
          features={[
            $LL.landingPlanningRoadmaps(),
            $LL.landingPlanningInitiatives(),
            $LL.landingPlanningTruth(),
          ]}
          badge={SubscriptionsEnabled ? $LL.landingPlanningBadge() : undefined}
          badgeHref={SubscriptionsEnabled ? appRoutes.subscriptionPricing : undefined}
          shot={{ name: 'team_roadmap', alt: $LL.landingPlanningAlt() }}
          cta={{
            label: $user.id ? $LL.landingOpenTeams() : $LL.landingGetStarted(),
            href: $user.id ? appRoutes.teams : appRoutes.register,
          }}
        />
      </div>

      <div id="goals" class="scroll-mt-8" data-testid="landing-goals">
        <FeatureSection
          index={goalsIndex}
          title={$LL.landingGoalsTitle()}
          description={$LL.landingGoalsDescription()}
          features={[$LL.landingGoalsObjectives(), $LL.landingGoalsRollup(), $LL.landingGoalsServices()]}
          badge={SubscriptionsEnabled ? $LL.landingGoalsBadge() : undefined}
          badgeHref={SubscriptionsEnabled ? appRoutes.subscriptionPricing : undefined}
          shot={{ name: 'team_objective_detail', alt: $LL.landingGoalsAlt() }}
          cta={{
            label: $user.id ? $LL.landingOpenTeams() : $LL.landingGetStarted(),
            href: $user.id ? appRoutes.teams : appRoutes.register,
          }}
        />
      </div>
    {/if}

    {#if FeatureWiki}
      <div id="wiki" class="scroll-mt-8" data-testid="landing-wiki">
        <FeatureSection
          index={wikiIndex}
          title="A Wiki for Every Team, Department and Organization"
          description="Keep how you work in writing, where the people it is for will find it, instead of in a document nobody can locate."
          features={[
            '<strong>One wiki for each group:</strong> A team, a department and an organization each have their own, with the same access as the group itself',
            '<strong>Working agreements and runbooks:</strong> Write team charters, onboarding notes, decisions and how-tos in a tree of pages',
            '<strong>Rich text or Markdown:</strong> Write the way you like, import Markdown files, and keep every earlier version of a page',
            '<strong>Edit together:</strong> Work on a page at the same time, and comment on it without leaving the wiki',
            '<strong>Project wikis stay with the project:</strong> People invited to a project read its wiki and nothing else',
          ]}
          badge={SubscriptionsEnabled ? 'Free, with files and templates on paid plans' : undefined}
          badgeHref={SubscriptionsEnabled ? appRoutes.subscriptionPricing : undefined}
          shot={{ name: 'team_wiki', alt: 'A team wiki page with a tree of pages and the text of a working agreement' }}
          cta={{ label: $user.id ? 'Open Your Team Wiki' : 'Get Started', href: $user.id ? appRoutes.teams : appRoutes.register }}
        />
      </div>
    {/if}

    {#if FeatureMCP}
      <div id="mcp" class="scroll-mt-8" data-testid="landing-mcp">
        <FeatureSection
          index={mcpIndex}
          title="Your AI Tools, Connected the Safe Way"
          description="Thunderdome speaks the Model Context Protocol, so the AI assistant you already use can look up your work. It sees only what you see, and the ceremonies stay with your team."
          features={[
            '<strong>Ask about your work:</strong> Find work items by key, search every project, and check sprints, releases and reports without leaving your editor or chat',
            `<strong>Keep work items current:</strong> Create and update work items${FeatureWiki ? ' and wiki pages' : ''} as you, with your assistant asking before it changes anything`,
            FeatureSprintReview
              ? $LL.landingMcpCeremoniesReviews()
              : '<strong>Hands off the ceremonies:</strong> Planning Poker games, retrospectives, storyboards, check-ins and health checks can be read, but voting and feedback stay with people',
            '<strong>Your key, your limits:</strong> Agents sign in with one of your API keys and can only do what you can',
          ]}
          badge={paidPlans}
          badgeHref={paidPlans ? appRoutes.subscriptionPricing : undefined}
          shot={{ name: 'mcp', alt: 'Connecting an AI agent from the profile page, with the server address and an example configuration' }}
          cta={{ label: $user.id ? 'Connect an Agent' : 'Get Started', href: $user.id ? `${appRoutes.profile}?tab=connections` : appRoutes.register }}
        />
      </div>
    {/if}

    {#if OrganizationsEnabled}
      <div id="organizations" class="scroll-mt-8" data-testid="landing-organizations">
        <FeatureSection
          index={organizationsIndex}
          title={$LL.landingOrganizationsTitle()}
          description={$LL.landingOrganizationsDescription()}
          features={[
            $LL.landingOrganizationsStructure(),
            $LL.landingOrganizationsReviews(),
            $LL.landingOrganizationsRecognition(),
          ]}
          shot={{ name: 'org_overview', alt: $LL.orgsLandingAdminAlt() }}
          cta={{ label: $LL.landingOrganizationsCta(), href: appRoutes.forOrganizations }}
        />
      </div>
    {/if}

    <div id="integrations" class="scroll-mt-8">
      <IntegrationsSection
        title="Works With the Tools You Already Use"
        description="Connect your accounts once, then move stories and results between Thunderdome and the tools where your team tracks work."
        tools={['Jira', 'GitHub', 'GitLab', 'Linear', 'Forgejo', 'Confluence']}
        features={[
          '<strong>Import issues</strong> into Planning Poker, and into Projects from Jira, GitHub, GitLab, Forgejo or Linear, or a CSV or Jira XML file',
          '<strong>Write estimates back</strong> to Jira or Linear once the team agrees',
          '<strong>Create Jira issues</strong> from retro action items and storyboard stories',
          '<strong>Publish retrospectives</strong> to Confluence or GitLab Wiki as a new page',
        ]}
        shot={{ name: 'poker_import', alt: 'Choosing where to import Planning Poker stories from' }}
      />
    </div>
  </div>

  <section class="bg-white dark:bg-gray-800 py-20">
    <div class="container mx-auto px-4 text-center">
      <div class="title-line bg-yellow-thunder mx-auto"></div>
      <h2 class="text-4xl font-semibold mb-10 font-rajdhani uppercase dark:text-white">Why Choose Thunderdome?</h2>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
        <div class="rounded-2xl p-8 bg-gray-50 dark:bg-gray-900 text-gray-800 dark:text-white">
          <Zap class="h-12 w-12 mx-auto mb-4 text-indigo-500" />
          <h3 class="text-xl font-semibold mb-2">Built for Remote Teams</h3>
          <p class="text-gray-600 dark:text-gray-400">
            Every feature works seamlessly whether your team is in the same room or spread across continents. No more
            "remote-friendly" compromises.
          </p>
        </div>
        <div class="rounded-2xl p-8 bg-gray-50 dark:bg-gray-900 text-gray-800 dark:text-white">
          <Users class="h-12 w-12 mx-auto mb-4 text-indigo-500" />
          <h3 class="text-xl font-semibold mb-2">Psychological Safety First</h3>
          <p class="text-gray-600 dark:text-gray-400">
            Anonymous options, inclusive facilitation, and bias reduction tools help every team member contribute their
            best thinking.
          </p>
        </div>
        <div class="rounded-2xl p-8 bg-gray-50 dark:bg-gray-900 text-gray-800 dark:text-white">
          <GithubIcon class="h-12 w-12 mx-auto mb-4 text-indigo-500" />
          <h3 class="text-xl font-semibold mb-2">Open Source</h3>
          <p class="text-gray-600 dark:text-gray-400">
            <a
              href={appRoutes.subscriptionPricing}
              class="text-indigo-500 dark:text-indigo-300 hover:text-yellow-thunder dark:hover:text-yellow-thunder font-bold"
              >Premium cloud-hosted</a
            >
            convenience or
            <a
              href="{RepoURL}/blob/main/docs/INSTALLATION.md"
              target="_blank"
              class="text-indigo-500 dark:text-indigo-300 hover:text-yellow-thunder dark:hover:text-yellow-thunder font-bold"
              >self-hosted</a
            > sovereignty. The choice is entirely yours.
          </p>
        </div>
      </div>
    </div>
  </section>

  {#if ShowActiveCountries}
    <section class="bg-slate-100 dark:bg-gray-900 py-20">
      <div class="container mx-auto px-4">
        <Countries {xfetch} />
      </div>
    </section>
  {/if}

  {#if !$user.id}
    <p class="py-10 text-center text-lg text-gray-600 dark:text-gray-400" data-testid="landing-teams-link">
      {$LL.teamsLandingPromo()}
      <a
        href={appRoutes.forTeams}
        class="font-bold text-indigo-500 dark:text-indigo-300 hover:text-yellow-thunder dark:hover:text-yellow-thunder"
        >{$LL.teamsLandingPromoLink()}</a
      >
    </p>
    <FinalCTA
      title="Ready to Bring the Thunder?"
      description="Create a free account in seconds. No credit card, no user limits, and every core tool included."
      primaryCta="Get Started Free"
      secondaryCta="Sign In"
    />
  {/if}
</main>
