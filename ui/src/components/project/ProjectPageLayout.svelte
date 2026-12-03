<script lang="ts">
  import { onMount } from 'svelte';
  import SidenavPageLayout, { type PageItem } from '../SidenavPageLayout.svelte';
  import { watchProject } from './projectLive';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import {
    Users,
    User,
    Package,
    Settings,
    ListTodo,
    SquareKanban,
    Rocket,
    ChartGantt,
    Route,
    ListOrdered,
    ChartLine,
    ClipboardClock,
    Vote,
    RefreshCcw,
    LayoutDashboard,
  } from '@lucide/svelte';

  interface Props {
    activePage?: string;
    children?: import('svelte').Snippet;
    projectId: string;
    /** only those who can edit the project have settings */
    canManage?: boolean;
  }

  let { activePage = 'Team', children, projectId, canManage = false }: Props = $props();

  const { FeaturePoker, FeatureRetro, FeatureStoryboard } = AppConfig;

  // what other people change in the project shows up as they change it
  onMount(() => watchProject(projectId));

  // Project pages configuration
  let pages: PageItem[] = $derived(
    $LL
      ? [
          {
            name: 'Project',
            label: $LL.project(),
            path: `${appRoutes.projects}/${projectId}`,
            icon: Package,
            enabled: true,
          },
          {
            name: 'items',
            label: $LL.workItems(),
            path: `${appRoutes.projects}/${projectId}/items`,
            icon: ListTodo,
            enabled: true,
          },
          {
            name: 'board',
            label: $LL.workItemBoard(),
            path: `${appRoutes.projects}/${projectId}/board`,
            icon: SquareKanban,
            enabled: true,
          },
          {
            name: 'backlog',
            label: $LL.backlog(),
            path: `${appRoutes.projects}/${projectId}/backlog`,
            icon: ListOrdered,
            enabled: true,
          },
          {
            name: 'releases',
            label: $LL.releases(),
            path: `${appRoutes.projects}/${projectId}/releases`,
            icon: Rocket,
            enabled: true,
          },
          {
            name: 'timeline',
            label: $LL.timeline(),
            path: `${appRoutes.projects}/${projectId}/timeline`,
            icon: ChartGantt,
            enabled: true,
          },
          {
            name: 'roadmaps',
            label: $LL.roadmaps(),
            path: `${appRoutes.projects}/${projectId}/roadmaps`,
            icon: Route,
            enabled: true,
          },
          {
            name: 'reports',
            label: $LL.reports(),
            path: `${appRoutes.projects}/${projectId}/reports`,
            icon: ChartLine,
            enabled: true,
          },
          {
            name: 'timesheet',
            label: $LL.timesheet(),
            path: `${appRoutes.projects}/${projectId}/timesheet`,
            icon: ClipboardClock,
            enabled: true,
          },
          {
            name: 'poker',
            label: $LL.battles(),
            path: `${appRoutes.projects}/${projectId}/poker`,
            icon: Vote,
            enabled: FeaturePoker,
          },
          {
            name: 'retros',
            label: $LL.retros(),
            path: `${appRoutes.projects}/${projectId}/retros`,
            icon: RefreshCcw,
            enabled: FeatureRetro,
          },
          {
            name: 'storyboards',
            label: $LL.storyboards(),
            path: `${appRoutes.projects}/${projectId}/storyboards`,
            icon: LayoutDashboard,
            enabled: FeatureStoryboard,
          },
          {
            name: 'Users',
            label: $LL.users(),
            path: `${appRoutes.projects}/${projectId}/users`,
            icon: User,
            enabled: true,
          },
          {
            name: 'Settings',
            label: $LL.projectSettings(),
            path: `${appRoutes.projects}/${projectId}/settings`,
            icon: Settings,
            enabled: canManage,
          },
        ]
      : [],
  );
</script>

<SidenavPageLayout {pages} {activePage} menuType="project" expanded={true}>
  {@render children?.()}
</SidenavPageLayout>
