<script lang="ts">
  import SidenavPageLayout, { type PageItem } from '../SidenavPageLayout.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import {
    Activity,
    ChartLine,
    ChartNoAxesColumn,
    Bell,
    BrushCleaning,
    Building,
    CreditCard,
    Dices,
    Key,
    LayoutDashboard,
    RefreshCcw,
    Settings,
    SquareDashedKanban,
    Tag,
    User,
    Users,
    Route,
    UserRound,
    Package,
    InboxIcon,
    HeartPulse,
    HardDrive,
    KeyRound,
    Link,
    Send,
  } from '@lucide/svelte';

  interface Props {
    activePage?: string;
    children?: import('svelte').Snippet;
  }

  let { activePage = 'admin', children }: Props = $props();

  const {
    ExternalAPIEnabled,
    FeaturePoker,
    FeatureRetro,
    FeatureStoryboard,
    FeatureProject,
    FeatureHealthCheck,
    OrganizationsEnabled,
    SubscriptionsEnabled,
  } = AppConfig;

  let adminPages: PageItem[] = $derived(
    $LL
      ? [
          {
            name: 'Admin',
            section: 'overview',
            label: $LL.adminPageAdmin(),
            path: appRoutes.admin,
            icon: Settings,
            enabled: true,
          },
          {
            name: 'Trends',
            section: 'overview',
            icon: ChartLine,
            label: $LL.adminPageTrends(),
            path: appRoutes.adminTrends,
            enabled: true,
          },
          {
            name: 'Support Tickets',
            section: 'overview',
            icon: InboxIcon,
            label: $LL.supportTickets(),
            path: appRoutes.adminSupportTickets,
            enabled: true,
          },
          {
            name: 'Delivery',
            section: 'overview',
            icon: Send,
            label: $LL.deliveryPageTitle(),
            path: appRoutes.adminDelivery,
            enabled: true,
          },
          {
            name: 'Alerts',
            section: 'overview',
            icon: Bell,
            label: $LL.adminPageAlerts(),
            path: appRoutes.adminAlerts,
            enabled: true,
          },
          {
            name: 'Public Links',
            section: 'overview',
            icon: Link,
            label: $LL.publicLinks(),
            path: appRoutes.adminPublicLinks,
            enabled: true,
          },
          {
            name: 'Storage',
            section: 'overview',
            icon: HardDrive,
            label: $LL.adminPageStorage(),
            path: appRoutes.adminStorage,
            enabled: true,
          },
          {
            name: 'System',
            section: 'overview',
            icon: Activity,
            label: $LL.systemPageTitle(),
            path: appRoutes.adminSystem,
            enabled: true,
          },
          {
            name: 'Maintenance',
            section: 'overview',
            icon: BrushCleaning,
            label: $LL.maintenance(),
            path: appRoutes.adminMaintenance,
            enabled: true,
          },
          {
            name: 'Projects',
            section: 'planning',
            icon: Package,
            label: $LL.projects(),
            path: appRoutes.adminProjects,
            enabled: FeatureProject,
          },
          {
            name: 'Battles',
            section: 'planning',
            label: $LL.battles(),
            path: appRoutes.adminPokerGames,
            icon: Dices,
            enabled: FeaturePoker,
          },
          {
            name: 'Retros',
            section: 'collaboration',
            label: $LL.retros(),
            path: appRoutes.adminRetros,
            icon: RefreshCcw,
            enabled: FeatureRetro,
          },
          {
            name: 'Storyboards',
            section: 'collaboration',
            label: $LL.storyboards(),
            path: appRoutes.adminStoryboards,
            icon: LayoutDashboard,
            enabled: FeatureStoryboard,
          },
          {
            name: 'Organizations',
            section: 'people',
            label: $LL.adminPageOrganizations(),
            path: appRoutes.adminOrganizations,
            icon: Building,
            enabled: OrganizationsEnabled,
          },
          {
            name: 'OrganizationSSO',
            section: 'people',
            label: $LL.adminPageOrganizationSSO(),
            path: appRoutes.adminOrganizationSSO,
            icon: KeyRound,
            enabled: OrganizationsEnabled,
          },
          {
            name: 'Teams',
            section: 'people',
            label: $LL.adminPageTeams(),
            path: appRoutes.adminTeams,
            icon: Users,
            enabled: true,
          },
          {
            name: 'Users',
            section: 'people',
            label: $LL.adminPageUsers(),
            path: appRoutes.adminUsers,
            icon: User,
            enabled: true,
          },
          {
            name: 'API Keys',
            section: 'settings',
            label: $LL.adminPageApi(),
            path: appRoutes.adminApiKeys,
            icon: Key,
            enabled: ExternalAPIEnabled,
          },
          {
            name: 'Subscriptions',
            section: 'settings',
            label: $LL.adminPageSubscriptions(),
            path: appRoutes.adminSubscriptions,
            icon: CreditCard,
            enabled: SubscriptionsEnabled,
          },
          {
            name: 'Estimation Scales',
            section: 'planning',
            label: $LL.estimationScales(),
            path: appRoutes.adminEstimationScales,
            icon: ChartNoAxesColumn,
            enabled: FeaturePoker,
          },
          {
            name: 'Retro Templates',
            section: 'collaboration',
            label: $LL.retroTemplates(),
            path: appRoutes.adminRetroTemplates,
            icon: SquareDashedKanban,
            enabled: FeatureRetro,
          },
          {
            name: 'Retro Tags',
            section: 'collaboration',
            label: 'Retro Tags',
            path: appRoutes.adminRetroTags,
            icon: Tag,
            enabled: FeatureRetro,
          },
          {
            name: 'Persona Templates',
            section: 'collaboration',
            label: 'Persona Templates',
            path: appRoutes.adminPersonaTemplates,
            icon: UserRound,
            enabled: FeatureStoryboard,
          },
          {
            name: 'Storyboard Templates',
            section: 'collaboration',
            label: $LL.storyboardTemplates(),
            path: appRoutes.adminStoryboardTemplates,
            icon: Route,
            enabled: FeatureStoryboard,
          },
          {
            name: 'Healthcheck Templates',
            section: 'collaboration',
            label: $LL.healthCheckTemplates(),
            path: appRoutes.adminHealthCheckTemplates,
            icon: HeartPulse,
            enabled: FeatureHealthCheck,
          },
        ]
      : [],
  );
</script>

<SidenavPageLayout pages={adminPages} {activePage} menuType="admin" expanded={true} scope={{ type: 'admin' }}>
  {@render children?.()}
</SidenavPageLayout>
