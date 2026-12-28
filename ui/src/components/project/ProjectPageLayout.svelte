<script module lang="ts">
  import type { ProjectFeature } from '../../types/project';

  // what each project was last known to have off, so the links don't come and go while a page loads
  const known = new Map<string, ProjectFeature[]>();
</script>

<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import SidenavPageLayout, { type PageItem } from '../SidenavPageLayout.svelte';
  import { watchProject } from './projectLive';
  import { featureEnabled, provideProjectFeatures } from './projectFeatures';
  import { claimCycleWording, PL } from './projectWords';
  import { AppConfig, appRoutes } from '../../config';
  import { registerActions } from '../work/shortcuts';
  import LL from '../../i18n/i18n-svelte';
  import {
    Presentation, Users,
    User,
    Lightbulb,
    Package,
    Settings,
    ListTodo,
    SquareKanban,
    Rocket,
    ChartGantt,
    Network,
    Siren,
    Route,
    Boxes,
    ListOrdered,
    CalendarRange,
    ChartLine,
    Workflow,
    ClipboardClock,
    Timer,
    Vote,
    RefreshCcw,
    LayoutDashboard,
    BookOpen,
    MessageSquareText,
    ClipboardCheck,
    Shapes,
    PencilRuler, ShieldAlert, FlaskConical } from '@lucide/svelte';

  interface Props {
    activePage?: string;
    children?: import('svelte').Snippet;
    projectId: string;
    /** only those who can edit the project have settings */
    canManage?: boolean;
    /** the features the project has turned off, undefined until it has loaded */
    disabledFeatures?: ProjectFeature[];
    /** the feature the page belongs to, when it isn't the one its menu entry is for */
    feature?: ProjectFeature;
    /** when the project was archived and by whom, which the pages say is read only */
    archivedAt?: string | null;
    archivedByName?: string;
  }

  let {
    activePage = 'Team',
    children,
    projectId,
    canManage = false,
    disabledFeatures,
    feature,
    archivedAt = null,
    archivedByName = '',
  }: Props = $props();

  const disabled = $derived(disabledFeatures ?? known.get(projectId));
  $effect(() => {
    if (disabledFeatures) {
      known.set(projectId, disabledFeatures);
    }
  });
  const on = (name: ProjectFeature) => featureEnabled(disabled, name);
  provideProjectFeatures(on);

  // until the project has loaded, what it calls its sprints isn't known
  const wording = claimCycleWording();
  $effect(() => wording.set(disabled !== undefined && on('cycles')));
  onDestroy(wording.release);

  const pageFeatures: Record<string, ProjectFeature> = {
    board: 'board',
    backlog: 'backlog',
    sprints: 'sprints',
    pitches: 'pitches',
    releases: 'releases',
    timeline: 'timeline',
    roadmaps: 'roadmaps',
    reports: 'reports',
    traceability: 'traceability',
    tests: 'tests',
    incidents: 'incidents',
    dependencies: 'dependencies',
    services: 'services',
    feedback: 'feedback',
    timesheet: 'timeTracking',
    time: 'timeTracking',
    poker: 'poker',
    retros: 'retros',
    'sprint-reviews': 'sprintReviews',
    storyboards: 'storyboards',
    wiki: 'wiki',
    diagrams: 'diagrams',
    sketchboards: 'sketchboards',
    risks: 'risks',
  };
  const pageFeature = $derived(feature ?? pageFeatures[activePage]);
  const turnedOff = $derived(pageFeature !== undefined && !on(pageFeature));

  const { FeaturePoker, FeatureRetro, FeatureSprintReview, FeatureStoryboard, FeatureWiki } = AppConfig;

  // what other people change in the project shows up as they change it
  onMount(() => watchProject(projectId));

  // Project pages configuration
  let pages: PageItem[] = $derived(
    $LL
      ? [
          {
            name: 'Project',
            section: 'overview',
            label: $LL.project(),
            path: `${appRoutes.projects}/${projectId}`,
            icon: Package,
            enabled: true,
          },
          {
            name: 'items',
            section: 'delivery',
            label: $LL.workItems(),
            path: `${appRoutes.projects}/${projectId}/items`,
            icon: ListTodo,
            enabled: true,
          },
          {
            name: 'board',
            section: 'delivery',
            label: $LL.workItemBoard(),
            path: `${appRoutes.projects}/${projectId}/board`,
            icon: SquareKanban,
            enabled: on('board'),
          },
          {
            name: 'backlog',
            section: 'delivery',
            label: $LL.backlog(),
            path: `${appRoutes.projects}/${projectId}/backlog`,
            icon: ListOrdered,
            enabled: on('backlog'),
          },
          {
            // without a backlog, sprints are planned on a page of their own
            name: 'sprints',
            section: 'delivery',
            label: $PL.projectFeatureSprints(),
            path: `${appRoutes.projects}/${projectId}/sprints`,
            icon: CalendarRange,
            enabled: on('sprints') && !on('backlog'),
          },
          {
            name: 'pitches',
            section: 'delivery',
            label: $LL.pitches(),
            path: `${appRoutes.projects}/${projectId}/pitches`,
            icon: Lightbulb,
            enabled: on('pitches'),
          },
          {
            name: 'releases',
            section: 'delivery',
            label: $LL.releases(),
            path: `${appRoutes.projects}/${projectId}/releases`,
            icon: Rocket,
            enabled: on('releases'),
          },
          {
            name: 'timeline',
            section: 'delivery',
            label: $LL.timeline(),
            path: `${appRoutes.projects}/${projectId}/timeline`,
            icon: ChartGantt,
            enabled: on('timeline'),
          },
          {
            name: 'dependencies',
            section: 'delivery',
            label: $LL.dependencies(),
            path: `${appRoutes.projects}/${projectId}/dependencies`,
            icon: Workflow,
            enabled: on('dependencies'),
          },
          {
            name: 'roadmaps',
            section: 'delivery',
            label: $LL.roadmaps(),
            path: `${appRoutes.projects}/${projectId}/roadmaps`,
            icon: Route,
            enabled: on('roadmaps'),
          },
          {
            name: 'tests',
            section: 'delivery',
            label: $LL.tests(),
            path: `${appRoutes.projects}/${projectId}/tests`,
            icon: FlaskConical,
            enabled: on('tests'),
          },
          {
            name: 'services',
            section: 'delivery',
            label: $LL.services(),
            path: `${appRoutes.projects}/${projectId}/services`,
            icon: Boxes,
            enabled: on('services'),
          },
          {
            name: 'reports',
            section: 'overview',
            label: $LL.reports(),
            path: `${appRoutes.projects}/${projectId}/reports`,
            icon: ChartLine,
            enabled: on('reports'),
          },
          {
            name: 'traceability',
            section: 'overview',
            label: $LL.traceability(),
            path: `${appRoutes.projects}/${projectId}/traceability`,
            icon: Network,
            enabled: on('traceability'),
          },
          {
            name: 'incidents',
            section: 'overview',
            label: $LL.incidents(),
            path: `${appRoutes.projects}/${projectId}/incidents`,
            icon: Siren,
            enabled: on('incidents'),
          },
          {
            name: 'timesheet',
            section: 'delivery',
            label: $LL.timesheet(),
            path: `${appRoutes.projects}/${projectId}/timesheet`,
            icon: ClipboardClock,
            enabled: on('timeTracking'),
          },
          {
            name: 'time',
            section: 'delivery',
            label: $LL.projectTime(),
            path: `${appRoutes.projects}/${projectId}/time`,
            icon: Timer,
            enabled: on('timeTracking'),
          },
          {
            name: 'poker',
            section: 'planning',
            label: $LL.battles(),
            path: `${appRoutes.projects}/${projectId}/poker`,
            icon: Vote,
            enabled: FeaturePoker && on('poker'),
          },
          {
            name: 'retros',
            section: 'collaboration',
            label: $LL.retros(),
            path: `${appRoutes.projects}/${projectId}/retros`,
            icon: RefreshCcw,
            enabled: FeatureRetro && on('retros'),
          },
          {
            name: 'sprint-reviews',
            section: 'collaboration',
            label: $LL.sprintReviews(),
            path: `${appRoutes.projects}/${projectId}/sprint-reviews`,
            icon: Presentation,
            enabled: FeatureSprintReview && on('sprintReviews'),
          },
          {
            name: 'storyboards',
            section: 'collaboration',
            label: $LL.storyboards(),
            path: `${appRoutes.projects}/${projectId}/storyboards`,
            icon: LayoutDashboard,
            enabled: FeatureStoryboard && on('storyboards'),
          },
          {
            name: 'wiki',
            section: 'knowledge',
            label: $LL.wiki(),
            path: `${appRoutes.projects}/${projectId}/wiki`,
            icon: BookOpen,
            enabled: !!FeatureWiki && on('wiki'),
          },
          {
            name: 'diagrams',
            section: 'knowledge',
            label: $LL.diagrams(),
            path: `${appRoutes.projects}/${projectId}/diagrams`,
            icon: Shapes,
            enabled: !!AppConfig.FeatureDiagram && on('diagrams'),
          },
          {
            name: 'risks',
            section: 'delivery',
            label: $LL.risks(),
            path: `${appRoutes.projects}/${projectId}/risks`,
            icon: ShieldAlert,
            enabled: !!AppConfig.FeatureRisks && on('risks'),
          },
          {
            name: 'sketchboards',
            section: 'knowledge',
            label: $LL.sketchboards(),
            path: `${appRoutes.projects}/${projectId}/sketchboards`,
            icon: PencilRuler,
            enabled: !!AppConfig.FeatureSketchboard && on('sketchboards'),
          },
          {
            name: 'peerReviews',
            section: 'collaboration',
            label: $LL.projectReviews(),
            path: `${appRoutes.projects}/${projectId}/peer-reviews`,
            icon: ClipboardCheck,
            enabled: canManage && featureEnabled(disabledFeatures, 'reviews'),
          },
          {
            name: 'Users',
            section: 'settings',
            label: $LL.users(),
            path: `${appRoutes.projects}/${projectId}/users`,
            icon: User,
            enabled: true,
          },
          {
            name: 'feedback',
            section: 'settings',
            label: $LL.feedback(),
            path: `${appRoutes.projects}/${projectId}/feedback`,
            icon: MessageSquareText,
            enabled: canManage && AppConfig.FeatureFeedbackPortal && on('feedback'),
          },
          {
            name: 'Settings',
            section: 'settings',
            label: $LL.projectSettings(),
            path: `${appRoutes.projects}/${projectId}/settings`,
            icon: Settings,
            enabled: canManage,
          },
        ]
      : [],
  );

  // the second key of G then a letter, for the pages gone to most
  const goKeys: Record<string, string> = {
    items: 'i',
    board: 'b',
    backlog: 'l',
    sprints: 'l',
    releases: 'r',
    timeline: 't',
    Settings: 's',
  };

  // the open project's pages, from the keyboard and the command palette
  $effect(() =>
    registerActions(
      pages
        .filter(entry => entry.enabled)
        .map(entry => ({
          id: `go-page-${entry.name}`,
          label: $LL.commandGoPage({ page: entry.label }),
          key: goKeys[entry.name] && `g ${goKeys[entry.name]}`,
          group: 'goto' as const,
          // the router follows the history
          run: () => window.history.pushState(null, '', entry.path),
        })),
    ),
  );
</script>

<SidenavPageLayout {pages} {activePage} menuType="project" expanded={true} scope={{ type: 'project', projectId }}>
  {#if archivedAt}
    <div
      class="bg-amber-100 dark:bg-amber-900/40 border-b border-amber-300 dark:border-amber-700 px-4 py-3 text-amber-900 dark:text-amber-100"
      role="status"
      data-testid="project-archived-banner"
    >
      {#if archivedByName}
        {$LL.projectArchivedBannerBy({ date: new Date(archivedAt).toLocaleDateString(), name: archivedByName })}
      {:else}
        {$LL.projectArchivedBanner({ date: new Date(archivedAt).toLocaleDateString() })}
      {/if}
    </div>
  {/if}
  {#if turnedOff}
    <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200" data-testid="feature-off">
      <p class="mb-2 text-lg">{$LL.projectFeatureOff()}</p>
      {#if canManage}
        <a
          class="font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
          href="{appRoutes.projects}/{projectId}/settings"
        >
          {$LL.projectSettings()}
        </a>
      {/if}
    </div>
  {:else}
    {@render children?.()}
  {/if}
</SidenavPageLayout>
