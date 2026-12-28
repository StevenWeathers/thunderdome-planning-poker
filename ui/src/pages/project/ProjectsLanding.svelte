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
  import { diagramFeature } from '../../components/landing/diagramFeature';

  onMount(() => window.scrollTo(0, 0));

  // self-hosted instances without subscriptions include everything
  const { FeatureWiki } = AppConfig;
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';

  const heroData = {
    title: `Keep the Work Your Team Plans Moving with <span class="bg-clip-text text-transparent bg-gradient-to-r from-yellow-thunder to-orange-500">Thunderdome</span> Projects`,
    subtitle:
      'Boards, sprints, releases, tests and reports for the work itself, in the same place as the games, retrospectives and storyboards that shape it.',
    primaryCta: 'Start Your First Project',
    secondaryCta: 'See What You Get',
    highlights: ['Free to start', 'Live for everyone on the board', 'Connected to your ceremonies'],
    shot: { name: 'project_board', alt: 'A project board with the work of the active sprint in to do, in progress and done' },
  };

  const problemSolutionData = {
    title: 'Why Planning and Tracking Drift Apart',
    subtitle: 'The estimate is in one tool, the retro action item in another, and the work itself somewhere else.',
    problemTitle: 'Scattered Work Tracking',
    problemItems: [
      'Estimates that never reach the backlog',
      'Retro action items nobody follows up on',
      'Status meetings to find out what is blocked',
      'Another tool, another seat to pay for',
    ],
    solutionTitle: 'With Thunderdome Projects',
    solutionItems: [
      'Points from Planning Poker land on the work item',
      'Action items and storyboard stories become work items',
      'A board and reports that show where things stand',
      'Everything in the arena your team already uses',
    ],
    conclusion:
      '<strong>The difference?</strong> Planning, doing and improving share one set of work items, so nothing falls between meetings.',
  };

  const features = $derived([
    {
      title: 'A Board Everyone Can Read',
      description: 'See the sprint at a glance, move work along and spot what is stuck, without a meeting to find out.',
      features: [
        '<strong>Columns by category or status:</strong> To do, in progress and done, or a column for every status in your workflow',
        '<strong>Quick filters:</strong> My items, unassigned, blocked and flagged, plus filters by type, label, release, assignee and parent',
        '<strong>See who is dragging:</strong> A card someone is moving stays put for everyone else until they drop it',
        '<strong>Swimlanes and limits:</strong> Group the board and set work in progress limits per column',
        '<strong>A board for every team:</strong> Add boards with their own columns, limits and filters, and tie one to a team to show that team\'s sprint',
      ],
      shot: { name: 'project_board', alt: 'A sprint board with progress, quick filters and cards for each work item' },
    },
    {
      title: 'Plan Sprints Without the Spreadsheet',
      description:
        'Pull work from the backlog into a sprint, see how much fits and keep going when the plan changes.',
      features: [
        '<strong>Backlog and sprints on one page:</strong> Drag work between them, or move it from a menu on a touch screen',
        '<strong>Goals and progress:</strong> Each sprint has a goal and a bar showing the items and points done',
        '<strong>A sprint for each team:</strong> Teams working on the same project run their own sprints at the same time',
        '<strong>Capacity per person:</strong> Set what each person can take on, and see what is planned against it',
        '<strong>Finish cleanly:</strong> Move unfinished work to the next sprint, back to the backlog, or drop it',
      ],
      shot: { name: 'project_backlog', alt: 'A backlog with the active sprint, the next sprint and their work items' },
    },
    {
      title: 'Work Items With the Whole Story',
      description:
        'Everything about a piece of work in one place, from the first description to the discussion about how to finish it.',
      features: [
        '<strong>Epics, stories, bugs, tasks and sub-tasks:</strong> Keep parents and children together with their progress',
        '<strong>Links and relations:</strong> Mark what blocks what, and see blocked work on the board',
        '<strong>Comments, mentions and history:</strong> Talk it through in the item, and see every change and who made it',
        '<strong>Log time and watch items:</strong> Record the work done, and follow what matters to you',
      ],
      shot: { name: 'project_item', alt: 'A work item with a description, child items, a link and a comment' },
    },
    ...(FeatureWiki
      ? [
          {
            title: 'Write It Down Where the Work Is',
            description:
              'Keep specs, decisions and how-tos in a wiki next to the work they explain, instead of in a tool nobody opens.',
            features: [
              '<strong>Pages in a tree:</strong> Write in the rich text editor or in Markdown, and reorder pages as the project grows',
              '<strong>History and live editing:</strong> Compare and restore earlier versions, and edit a page together at the same time',
              '<strong>Linked to the work:</strong> Type a work item key to link it, mention people, and find pages with search',
              `<strong>Files and templates:</strong> Attach files, start pages from templates and share a page by a read only link${planNote}`,
            ],
            shot: { name: 'project_wiki', alt: 'A project wiki page with a tree of pages and the text of a decision' },
          },
        ]
      : []),
    diagramFeature($LL),
    {
      title: 'Test What You Are About to Ship',
      description:
        'Keep test cases, plans and results beside the work they check, and decide on a release with the evidence in front of you.',
      features: [
        '<strong>Cases worth reusing:</strong> Preconditions, steps with expected results, priorities and labels, kept in folders',
        '<strong>Plans and runs:</strong> Plan the checks for a release or sprint, run them on a named build and assign cases to people',
        '<strong>From failure to bug:</strong> Raise a bug from a failed result, or link one you already have',
        '<strong>See what is proven:</strong> Link cases to work items and see which requirements passed, and which changed since',
        `<strong>Evidence attached:</strong> Add screenshots and files to cases and results${planNote}`,
      ],
      shot: { name: 'project_tests', alt: 'A test run with its build, result counts and the result of each case' },
    },
    {
      title: 'Roadmaps You Can Drag Around',
      description: 'Show stakeholders what is coming, and change the plan by moving a bar.',
      features: [
        '<strong>Epics, releases and sprints on a timeline:</strong> Drag a bar to move it, or its ends to change the dates',
        '<strong>Releases with progress:</strong> Group work toward a version or date and ship it when it is ready',
        '<strong>Dependencies you can see:</strong> An arrow shows an epic that blocks another, in red when it will be late',
        '<strong>Roadmaps across projects:</strong> Share a view of the work that spans several projects',
      ],
      shot: { name: 'project_timeline', alt: 'A timeline of epics, releases and sprints drawn as bars' },
    },
    {
      title: 'Know How the Team Is Really Doing',
      description: 'The numbers come from the work itself, so there is nothing to fill in to get them.',
      features: [
        '<strong>Burndown and velocity:</strong> Follow each sprint day by day, and compare what was committed with what was done',
        '<strong>Throughput:</strong> See how much is delivered each week over the last 30, 90 or 180 days',
        '<strong>Cycle and lead time:</strong> Find out how long work takes from the first start and from creation',
        '<strong>Timesheets and workload:</strong> See the time logged, and where the planned work is piling up',
      ],
      shot: { name: 'project_reports', alt: 'A velocity chart comparing the work committed and completed in each sprint' },
    },
    {
      title: 'Let the Work Come to You',
      description:
        'Make it easy for people outside the team to ask for work, and let routine changes take care of themselves.',
      features: [
        `<strong>Intake forms:</strong> Anyone on the project can send a short form that makes a work item${planNote}`,
        `<strong>Item templates:</strong> Start a bug, story or spike with the right type, labels and sub-items${planNote}`,
        '<strong>Automation:</strong> Close a parent when its children are done, archive old work and set a default assignee',
        `<strong>Webhooks and code links:</strong> Tell your other tools when work changes${planNote}, and see the commits and pull requests that mention an item`,
      ],
      shot: { name: 'project_form', alt: 'An intake form that turns a bug report into a work item' },
    },
    {
      title: 'Connected to Every Ceremony',
      description:
        'Work items are what your games, retrospectives and storyboards are about, so they stay linked instead of copied around.',
      features: [
        '<strong>Point work items in Planning Poker:</strong> The agreed points are saved on the item, with a history of who saved them',
        '<strong>Turn feedback into work:</strong> Make a retro action item or a storyboard story into a work item',
        `<strong>Bring your backlog over:</strong> Import from Jira, GitHub, GitLab, Forgejo or Linear, or from a CSV or Jira XML file${planNote}`,
        '<strong>Ask your AI tools:</strong> Look up and update work items from your own editor or chat over MCP',
      ],
      shot: { name: 'poker_import', alt: 'Choosing where to import Planning Poker stories from, including a project' },
    },
  ]);

  const benefitsData = {
    title: 'Planning, Doing and Improving in One Place',
    description: 'Give the team one source of truth for the work, and spend the meetings on the conversation.',
    benefits: [
      {
        title: 'Clear Status',
        description: 'Anyone can see what is planned, in progress, blocked and done without asking',
      },
      {
        title: 'Honest Forecasts',
        description: 'Velocity and cycle time come from the work, so plans rest on what the team really delivers',
      },
      {
        title: 'Work That Is Not Lost',
        description: 'Estimates, retro action items and storyboard stories end up as work items someone owns',
      },
    ],
  };

  const guideLinks = $derived([
    { slug: 'sprint-planning', label: $LL.sprintPlanningGuideLink() },
    { slug: 'sprint-review', label: $LL.sprintReviewGuideLink() },
    { slug: 'backlog-refinement', label: $LL.backlogRefinementGuideLink() },
    { slug: 'release-planning', label: $LL.releaseGuideLink() },
    { slug: 'prioritization', label: $LL.prioritizationGuideLink() },
    { slug: 'tech-debt', label: $LL.techDebtGuideLink() },
    { slug: 'blameless-postmortems', label: $LL.postmortemGuideLink() },
    { slug: 'customer-feedback-loops', label: $LL.feedbackLoopsGuideLink() },
    { slug: 'capacity-planning', label: $LL.capacityGuideLink() },
    { slug: 'test-management', label: $LL.testManagementGuideLink() },
    { slug: 'scrum', label: $LL.scrumGuideLink() },
    { slug: 'kanban', label: $LL.kanbanGuideLink() },
    { slug: 'shape-up', label: $LL.shapeUpGuideLink() },
    { slug: 'choosing-a-way-of-working', label: $LL.waysOfWorkingGuideLink() },
  ]);

  const finalCtaData = {
    title: 'Ready to Track Work Where You Plan It?',
    description:
      'Start a project in a few minutes, bring your backlog with you, and keep your ceremonies and your work in step.',
    primaryCta: 'Create Your First Project',
    secondaryCta: 'Sign In to Continue',
  };
</script>

<svelte:head>
  <title>Projects | {$LL.appName()}</title>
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

  <ul class="mt-12 space-y-2 text-center text-xl">
    {#each guideLinks as guide (guide.slug)}
      <li>
        <a href={guidePath(guide.slug)} class="text-indigo-600 dark:text-indigo-400 hover:underline">
          {guide.label}
        </a>
      </li>
    {/each}
  </ul>
</div>

<FinalCTA {...finalCtaData} />
