<script lang="ts">
  import SidenavPageLayout, { type PageItem } from '../SidenavPageLayout.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { Building, Contact, User, Users, Package, Route, Boxes, Network, BookOpen, CalendarDays, Settings, Target, UserPlus, Layers } from '@lucide/svelte';

  interface Props {
    activePage?: string;
    children?: import('svelte').Snippet;
    organizationId: string;
  }

  let { activePage = 'Organization', children, organizationId }: Props = $props();

  const { FeatureProject, FeatureWiki } = AppConfig;

  // Organization pages configuration
  let organizationPages: PageItem[] = $derived(
    $LL
      ? [
          {
            name: 'Organization',
            label: $LL.organization(),
            path: `${appRoutes.organization}/${organizationId}`,
            icon: Building,
            enabled: true,
          },
          {
            name: 'Departments',
            label: $LL.departments(),
            path: `${appRoutes.organization}/${organizationId}/departments`,
            icon: Network,
            enabled: true,
          },
          {
            name: 'Teams',
            label: $LL.teams(),
            path: `${appRoutes.organization}/${organizationId}/teams`,
            icon: Users,
            enabled: true,
          },
          {
            name: 'Users',
            label: $LL.users(),
            path: `${appRoutes.organization}/${organizationId}/users`,
            icon: User,
            enabled: true,
          },
          {
            name: 'Directory',
            label: $LL.directory(),
            path: `${appRoutes.organization}/${organizationId}/directory`,
            icon: Contact,
            enabled: true,
          },
          {
            name: 'Onboarding',
            label: $LL.onboarding(),
            path: `${appRoutes.organization}/${organizationId}/onboarding`,
            icon: UserPlus,
            enabled: true,
          },
          {
            name: 'Projects',
            label: $LL.projects(),
            path: `${appRoutes.organization}/${organizationId}/projects`,
            icon: Package,
            enabled: FeatureProject,
          },
          {
            name: 'Roadmaps',
            label: $LL.roadmaps(),
            path: `${appRoutes.organization}/${organizationId}/roadmaps`,
            icon: Route,
            enabled: FeatureProject,
          },
          {
            name: 'Services',
            label: $LL.services(),
            path: `${appRoutes.organization}/${organizationId}/services`,
            icon: Boxes,
            enabled: FeatureProject,
          },
          {
            name: 'Initiatives',
            label: $LL.initiatives(),
            path: `${appRoutes.organization}/${organizationId}/initiatives`,
            icon: Layers,
            enabled: FeatureProject,
          },
          {
            name: 'Objectives',
            label: $LL.objectives(),
            path: `${appRoutes.organization}/${organizationId}/objectives`,
            icon: Target,
            enabled: FeatureProject,
          },
          {
            name: 'Holidays',
            label: $LL.holidays(),
            path: `${appRoutes.organization}/${organizationId}/holidays`,
            icon: CalendarDays,
            enabled: FeatureProject,
          },
          {
            name: 'Wiki',
            label: $LL.wiki(),
            path: `${appRoutes.organization}/${organizationId}/wiki`,
            icon: BookOpen,
            enabled: !!FeatureWiki,
          },
          {
            name: 'Settings',
            label: $LL.settings(),
            path: `${appRoutes.organization}/${organizationId}/settings`,
            icon: Settings,
            enabled: true,
          },
        ]
      : [],
  );
</script>

<SidenavPageLayout pages={organizationPages} {activePage} menuType="organization" expanded={true}>
  {@render children?.()}
</SidenavPageLayout>
