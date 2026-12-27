<script lang="ts">
  import SidenavPageLayout, { type PageItem } from '../SidenavPageLayout.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import FeatureHiddenNotice from '../settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures, type ScopeFeature } from '../settings/featureVisibility.svelte';
  import LL from '../../i18n/i18n-svelte';
  import {
    Users,
    User,
    Contact,
    Newspaper,
    Package,
    Route,
    Boxes,
    Target,
    Layers,
    HeartPulse,
    BookOpen,
    CalendarDays,
    Handshake,
    UserPlus,
    Settings,
    Dices,
    Repeat,
    Kanban,
    Presentation,
    PartyPopper,
    ClipboardList,
    CalendarCheck,
    PencilRuler,
    Shapes, ShieldAlert } from '@lucide/svelte';

  const { PathPrefix } = AppConfig;

  interface Props {
    activePage?: string;
    children?: import('svelte').Snippet;
    teamId: string;
    organizationId?: string;
    departmentId?: string;
  }

  let { activePage = 'Team', children, teamId, organizationId, departmentId }: Props = $props();

  const visible = useScopeFeatures(() => scopeApiPrefix({ organizationId, departmentId, teamId }));

  // the feature each page belongs to, where it is one that can be hidden
  const pageFeatures: Record<string, ScopeFeature> = {
    games: 'poker',
    retros: 'retro',
    'sprint-reviews': 'sprintReview',
    storyboards: 'storyboard',
    directory: 'directory',
    agreement: 'workingAgreement',
    projects: 'projects',
    roadmaps: 'roadmaps',
    diagrams: 'diagrams',
    sketchboards: 'sketchboards',
    risks: 'risks',
    services: 'services',
    initiatives: 'initiatives',
    objectives: 'objectives',
    availability: 'availability',
    wiki: 'wiki',
    'health-checks': 'healthCheck',
    shoutouts: 'shoutouts',
    reviewtemplates: 'reviews',
    reviewcycles: 'reviews',
  };
  const hiddenPage = $derived.by(() => {
    const feature = pageFeatures[activePage.toLowerCase()];

    return feature !== undefined && visible.hidden(feature);
  });

  let routePrefix = $derived(
    departmentId
      ? `${appRoutes.organization}/${organizationId}/department/${departmentId}/team/${teamId}`
      : organizationId
        ? `${appRoutes.organization}/${organizationId}/team/${teamId}`
        : `${appRoutes.team}/${teamId}`,
  );

  // Team pages configuration
  let pages: PageItem[] = $derived(
    $LL
      ? [
          {
            name: 'Team',
            section: 'overview',
            label: $LL.team(),
            path: routePrefix,
            icon: Users,
            enabled: true,
          },
          {
            name: 'Users',
            section: 'people',
            label: $LL.users(),
            path: `${routePrefix}/users`,
            icon: User,
            enabled: true,
          },
          {
            name: 'Directory',
            section: 'people',
            label: $LL.directory(),
            path: `${routePrefix}/directory`,
            icon: Contact,
            enabled: visible('directory'),
          },
          {
            name: 'Digest',
            section: 'overview',
            label: $LL.digest(),
            path: `${routePrefix}/digest`,
            icon: Newspaper,
            enabled: true,
          },
          {
            name: 'Agreement',
            section: 'people',
            label: $LL.workingAgreement(),
            path: `${routePrefix}/agreement`,
            icon: Handshake,
            enabled: visible('workingAgreement'),
          },
          {
            name: 'Onboarding',
            section: 'people',
            label: $LL.onboarding(),
            path: `${routePrefix}/onboarding`,
            icon: UserPlus,
            enabled: true,
          },
          {
            name: 'Games',
            section: 'planning',
            label: $LL.battles(),
            path: `${routePrefix}/games`,
            icon: Dices,
            enabled: visible('poker'),
          },
          {
            name: 'Retros',
            section: 'collaboration',
            label: $LL.retros(),
            path: `${routePrefix}/retros`,
            icon: Repeat,
            enabled: visible('retro'),
          },
          {
            name: 'Sprint Reviews',
            section: 'collaboration',
            label: $LL.sprintReviews(),
            path: `${routePrefix}/sprint-reviews`,
            icon: Presentation,
            enabled: visible('sprintReview'),
          },
          {
            name: 'Storyboards',
            section: 'collaboration',
            label: $LL.storyboards(),
            path: `${routePrefix}/storyboards`,
            icon: Kanban,
            enabled: visible('storyboard'),
          },
          {
            name: 'Projects',
            section: 'delivery',
            label: $LL.projects(),
            path: `${routePrefix}/projects`,
            icon: Package,
            enabled: visible('projects'),
          },
          {
            name: 'Roadmaps',
            section: 'delivery',
            label: $LL.roadmaps(),
            path: `${routePrefix}/roadmaps`,
            icon: Route,
            enabled: visible('roadmaps'),
          },
          {
            name: 'Services',
            section: 'delivery',
            label: $LL.services(),
            path: `${routePrefix}/services`,
            icon: Boxes,
            enabled: visible('services'),
          },
          {
            name: 'Initiatives',
            section: 'delivery',
            label: $LL.initiatives(),
            path: `${routePrefix}/initiatives`,
            icon: Layers,
            enabled: visible('initiatives'),
          },
          {
            name: 'Objectives',
            section: 'delivery',
            label: $LL.objectives(),
            path: `${routePrefix}/objectives`,
            icon: Target,
            enabled: visible('objectives'),
          },
          {
            name: 'Availability',
            section: 'people',
            label: $LL.availability(),
            path: `${routePrefix}/availability`,
            icon: CalendarDays,
            enabled: visible('availability'),
          },
          {
            name: 'Wiki',
            section: 'knowledge',
            label: $LL.wiki(),
            path: `${routePrefix}/wiki`,
            icon: BookOpen,
            enabled: visible('wiki'),
          },
          {
            name: 'diagrams',
            section: 'knowledge',
            label: $LL.diagrams(),
            path: `${routePrefix}/diagrams`,
            icon: Shapes,
            enabled: visible('diagrams'),
          },
          {
            name: 'risks',
            section: 'delivery',
            label: $LL.risks(),
            path: `${routePrefix}/risks`,
            icon: ShieldAlert,
            enabled: visible('risks'),
          },
          {
            name: 'sketchboards',
            section: 'knowledge',
            label: $LL.sketchboards(),
            path: `${routePrefix}/sketchboards`,
            icon: PencilRuler,
            enabled: visible('sketchboards'),
          },
          {
            name: 'Health Checks',
            section: 'collaboration',
            label: $LL.healthChecks(),
            path: `${routePrefix}/health-checks`,
            icon: HeartPulse,
            enabled: visible('healthCheck'),
          },
          {
            name: 'Shoutouts',
            section: 'collaboration',
            label: $LL.shoutouts(),
            path: `${routePrefix}/shoutouts`,
            icon: PartyPopper,
            enabled: visible('shoutouts'),
          },
          {
            name: 'ReviewTemplates',
            section: 'collaboration',
            label: $LL.reviewTemplates(),
            path: `${routePrefix}/review-templates`,
            icon: ClipboardList,
            enabled: visible('reviews'),
          },
          {
            name: 'ReviewCycles',
            section: 'collaboration',
            label: $LL.reviewCycles(),
            path: `${routePrefix}/review-cycles`,
            icon: CalendarCheck,
            // reviews need an organization
            enabled: !!organizationId && visible('reviews'),
          },
          {
            name: 'Settings',
            section: 'settings',
            label: $LL.settings(),
            path: `${routePrefix}/settings`,
            icon: Settings,
            enabled: true,
          },
        ]
      : [],
  );
</script>

<SidenavPageLayout {pages} {activePage} menuType="team" expanded={true} scope={{ type: 'team', teamId, organizationId, departmentId }}>
  {#if hiddenPage}
    <FeatureHiddenNotice />
  {:else}
    {@render children?.()}
  {/if}
</SidenavPageLayout>
