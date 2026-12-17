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
  } from '@lucide/svelte';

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
    storyboards: 'storyboard',
    directory: 'directory',
    agreement: 'workingAgreement',
    projects: 'projects',
    roadmaps: 'roadmaps',
    services: 'services',
    initiatives: 'initiatives',
    objectives: 'objectives',
    availability: 'availability',
    wiki: 'wiki',
    'health-checks': 'healthCheck',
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
            label: $LL.team(),
            path: routePrefix,
            icon: Users,
            enabled: true,
          },
          {
            name: 'Users',
            label: $LL.users(),
            path: `${routePrefix}/users`,
            icon: User,
            enabled: true,
          },
          {
            name: 'Directory',
            label: $LL.directory(),
            path: `${routePrefix}/directory`,
            icon: Contact,
            enabled: visible('directory'),
          },
          {
            name: 'Digest',
            label: $LL.digest(),
            path: `${routePrefix}/digest`,
            icon: Newspaper,
            enabled: true,
          },
          {
            name: 'Agreement',
            label: $LL.workingAgreement(),
            path: `${routePrefix}/agreement`,
            icon: Handshake,
            enabled: visible('workingAgreement'),
          },
          {
            name: 'Onboarding',
            label: $LL.onboarding(),
            path: `${routePrefix}/onboarding`,
            icon: UserPlus,
            enabled: true,
          },
          {
            name: 'Games',
            label: $LL.battles(),
            path: `${routePrefix}/games`,
            icon: Dices,
            enabled: visible('poker'),
          },
          {
            name: 'Retros',
            label: $LL.retros(),
            path: `${routePrefix}/retros`,
            icon: Repeat,
            enabled: visible('retro'),
          },
          {
            name: 'Storyboards',
            label: $LL.storyboards(),
            path: `${routePrefix}/storyboards`,
            icon: Kanban,
            enabled: visible('storyboard'),
          },
          {
            name: 'Projects',
            label: $LL.projects(),
            path: `${routePrefix}/projects`,
            icon: Package,
            enabled: visible('projects'),
          },
          {
            name: 'Roadmaps',
            label: $LL.roadmaps(),
            path: `${routePrefix}/roadmaps`,
            icon: Route,
            enabled: visible('roadmaps'),
          },
          {
            name: 'Services',
            label: $LL.services(),
            path: `${routePrefix}/services`,
            icon: Boxes,
            enabled: visible('services'),
          },
          {
            name: 'Initiatives',
            label: $LL.initiatives(),
            path: `${routePrefix}/initiatives`,
            icon: Layers,
            enabled: visible('initiatives'),
          },
          {
            name: 'Objectives',
            label: $LL.objectives(),
            path: `${routePrefix}/objectives`,
            icon: Target,
            enabled: visible('objectives'),
          },
          {
            name: 'Availability',
            label: $LL.availability(),
            path: `${routePrefix}/availability`,
            icon: CalendarDays,
            enabled: visible('availability'),
          },
          {
            name: 'Wiki',
            label: $LL.wiki(),
            path: `${routePrefix}/wiki`,
            icon: BookOpen,
            enabled: visible('wiki'),
          },
          {
            name: 'Health Checks',
            label: $LL.healthChecks(),
            path: `${routePrefix}/health-checks`,
            icon: HeartPulse,
            enabled: visible('healthCheck'),
          },
          {
            name: 'Settings',
            label: $LL.settings(),
            path: `${routePrefix}/settings`,
            icon: Settings,
            enabled: true,
          },
        ]
      : [],
  );
</script>

<SidenavPageLayout {pages} {activePage} menuType="team" expanded={true}>
  {#if hiddenPage}
    <FeatureHiddenNotice />
  {:else}
    {@render children?.()}
  {/if}
</SidenavPageLayout>
