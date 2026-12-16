<script lang="ts">
  import SidenavPageLayout, { type PageItem } from '../SidenavPageLayout.svelte';
  import { AppConfig, appRoutes } from '../../config';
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

  const { FeatureProject, FeatureHealthCheck, FeatureWiki } = AppConfig;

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
            enabled: true,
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
            enabled: true,
          },
          {
            name: 'Onboarding',
            label: $LL.onboarding(),
            path: `${routePrefix}/onboarding`,
            icon: UserPlus,
            enabled: true,
          },
          {
            name: 'Projects',
            label: $LL.projects(),
            path: `${routePrefix}/projects`,
            icon: Package,
            enabled: FeatureProject,
          },
          {
            name: 'Roadmaps',
            label: $LL.roadmaps(),
            path: `${routePrefix}/roadmaps`,
            icon: Route,
            enabled: FeatureProject,
          },
          {
            name: 'Services',
            label: $LL.services(),
            path: `${routePrefix}/services`,
            icon: Boxes,
            enabled: FeatureProject,
          },
          {
            name: 'Initiatives',
            label: $LL.initiatives(),
            path: `${routePrefix}/initiatives`,
            icon: Layers,
            enabled: FeatureProject,
          },
          {
            name: 'Objectives',
            label: $LL.objectives(),
            path: `${routePrefix}/objectives`,
            icon: Target,
            enabled: FeatureProject,
          },
          {
            name: 'Availability',
            label: $LL.availability(),
            path: `${routePrefix}/availability`,
            icon: CalendarDays,
            enabled: FeatureProject,
          },
          {
            name: 'Wiki',
            label: $LL.wiki(),
            path: `${routePrefix}/wiki`,
            icon: BookOpen,
            enabled: !!FeatureWiki,
          },
          {
            name: 'Health Checks',
            label: $LL.healthChecks(),
            path: `${routePrefix}/health-checks`,
            icon: HeartPulse,
            enabled: FeatureHealthCheck,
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
  {@render children?.()}
</SidenavPageLayout>
