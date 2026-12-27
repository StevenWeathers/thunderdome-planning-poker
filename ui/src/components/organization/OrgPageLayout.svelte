<script lang="ts">
  import SidenavPageLayout, { type PageItem } from '../SidenavPageLayout.svelte';
  import { appRoutes } from '../../config';
  import FeatureHiddenNotice from '../settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures, type ScopeFeature } from '../settings/featureVisibility.svelte';
  import LL from '../../i18n/i18n-svelte';
  import OrgProfilePrompt from './OrgProfilePrompt.svelte';
  import { loadOrgStructure, orgStructureEnabled } from './orgStructure.svelte';
  import { loadOrgProfiles, orgProfilesEnabled } from './orgProfiles.svelte';
  import {
    Building,
    Contact,
    User,
    Users,
    Package,
    Route,
    Boxes,
    Network,
    BookOpen,
    CalendarDays,
    Settings,
    Target,
    UserPlus,
    Layers,
    BadgeCheck,
    GitFork,
    Sparkles,
    PartyPopper,
    ClipboardList,
    CalendarCheck,
    PencilRuler,
    Shapes, ShieldAlert } from '@lucide/svelte';

  interface Props {
    activePage?: string;
    children?: import('svelte').Snippet;
    organizationId: string;
  }

  let { activePage = 'Organization', children, organizationId }: Props = $props();

  const visible = useScopeFeatures(() => scopeApiPrefix({ organizationId }));

  const orgPrefix = $derived(scopeApiPrefix({ organizationId }));
  $effect(() => {
    void loadOrgStructure(orgPrefix);
    void loadOrgProfiles(orgPrefix);
  });
  const structure = $derived(orgStructureEnabled(orgPrefix));
  const profiles = $derived(orgProfilesEnabled(orgPrefix));

  // the feature each page belongs to, where it is one that can be hidden
  const pageFeatures: Record<string, ScopeFeature> = {
    directory: 'directory',
    projects: 'projects',
    roadmaps: 'roadmaps',
    diagrams: 'diagrams',
    sketchboards: 'sketchboards',
    risks: 'risks',
    services: 'services',
    initiatives: 'initiatives',
    objectives: 'objectives',
    holidays: 'availability',
    wiki: 'wiki',
    shoutouts: 'shoutouts',
    reviewtemplates: 'reviews',
    reviewcycles: 'reviews',
  };
  const hiddenPage = $derived.by(() => {
    const feature = pageFeatures[activePage.toLowerCase()];

    return feature !== undefined && visible.hidden(feature);
  });

  // Organization pages configuration
  let organizationPages: PageItem[] = $derived(
    $LL
      ? [
          {
            name: 'Organization',
            section: 'overview',
            label: $LL.organization(),
            path: `${appRoutes.organization}/${organizationId}`,
            icon: Building,
            enabled: true,
          },
          {
            name: 'Departments',
            section: 'people',
            label: $LL.departments(),
            path: `${appRoutes.organization}/${organizationId}/departments`,
            icon: Network,
            enabled: true,
          },
          {
            name: 'Teams',
            section: 'people',
            label: $LL.teams(),
            path: `${appRoutes.organization}/${organizationId}/teams`,
            icon: Users,
            enabled: true,
          },
          {
            name: 'Users',
            section: 'people',
            label: $LL.users(),
            path: `${appRoutes.organization}/${organizationId}/users`,
            icon: User,
            enabled: true,
          },
          {
            name: 'Directory',
            section: 'people',
            label: $LL.directory(),
            path: `${appRoutes.organization}/${organizationId}/directory`,
            icon: Contact,
            enabled: visible('directory'),
          },
          {
            name: 'Skills',
            section: 'people',
            label: $LL.skills(),
            path: `${appRoutes.organization}/${organizationId}/skills`,
            icon: Sparkles,
            enabled: profiles,
          },
          {
            name: 'Roles',
            section: 'people',
            label: $LL.orgRoles(),
            path: `${appRoutes.organization}/${organizationId}/roles`,
            icon: BadgeCheck,
            enabled: structure,
          },
          {
            name: 'Reporting',
            section: 'people',
            label: $LL.orgReporting(),
            path: `${appRoutes.organization}/${organizationId}/reporting`,
            icon: GitFork,
            enabled: structure,
          },
          {
            name: 'Onboarding',
            section: 'people',
            label: $LL.onboarding(),
            path: `${appRoutes.organization}/${organizationId}/onboarding`,
            icon: UserPlus,
            enabled: true,
          },
          {
            name: 'Projects',
            section: 'delivery',
            label: $LL.projects(),
            path: `${appRoutes.organization}/${organizationId}/projects`,
            icon: Package,
            enabled: visible('projects'),
          },
          {
            name: 'Roadmaps',
            section: 'delivery',
            label: $LL.roadmaps(),
            path: `${appRoutes.organization}/${organizationId}/roadmaps`,
            icon: Route,
            enabled: visible('roadmaps'),
          },
          {
            name: 'Services',
            section: 'delivery',
            label: $LL.services(),
            path: `${appRoutes.organization}/${organizationId}/services`,
            icon: Boxes,
            enabled: visible('services'),
          },
          {
            name: 'Initiatives',
            section: 'delivery',
            label: $LL.initiatives(),
            path: `${appRoutes.organization}/${organizationId}/initiatives`,
            icon: Layers,
            enabled: visible('initiatives'),
          },
          {
            name: 'Objectives',
            section: 'delivery',
            label: $LL.objectives(),
            path: `${appRoutes.organization}/${organizationId}/objectives`,
            icon: Target,
            enabled: visible('objectives'),
          },
          {
            name: 'Holidays',
            section: 'delivery',
            label: $LL.holidays(),
            path: `${appRoutes.organization}/${organizationId}/holidays`,
            icon: CalendarDays,
            enabled: visible('availability'),
          },
          {
            name: 'Wiki',
            section: 'knowledge',
            label: $LL.wiki(),
            path: `${appRoutes.organization}/${organizationId}/wiki`,
            icon: BookOpen,
            enabled: visible('wiki'),
          },
          {
            name: 'diagrams',
            section: 'knowledge',
            label: $LL.diagrams(),
            path: `${appRoutes.organization}/${organizationId}/diagrams`,
            icon: Shapes,
            enabled: visible('diagrams'),
          },
          {
            name: 'risks',
            section: 'delivery',
            label: $LL.risks(),
            path: `${appRoutes.organization}/${organizationId}/risks`,
            icon: ShieldAlert,
            enabled: visible('risks'),
          },
          {
            name: 'sketchboards',
            section: 'knowledge',
            label: $LL.sketchboards(),
            path: `${appRoutes.organization}/${organizationId}/sketchboards`,
            icon: PencilRuler,
            enabled: visible('sketchboards'),
          },
          {
            name: 'Shoutouts',
            section: 'collaboration',
            label: $LL.shoutouts(),
            path: `${appRoutes.organization}/${organizationId}/shoutouts`,
            icon: PartyPopper,
            enabled: visible('shoutouts'),
          },
          {
            name: 'ReviewTemplates',
            section: 'collaboration',
            label: $LL.reviewTemplates(),
            path: `${appRoutes.organization}/${organizationId}/review-templates`,
            icon: ClipboardList,
            enabled: visible('reviews'),
          },
          {
            name: 'ReviewCycles',
            section: 'collaboration',
            label: $LL.reviewCycles(),
            path: `${appRoutes.organization}/${organizationId}/review-cycles`,
            icon: CalendarCheck,
            enabled: visible('reviews'),
          },
          {
            name: 'Settings',
            section: 'settings',
            label: $LL.settings(),
            path: `${appRoutes.organization}/${organizationId}/settings`,
            icon: Settings,
            enabled: true,
          },
        ]
      : [],
  );
</script>

<SidenavPageLayout pages={organizationPages} {activePage} menuType="organization" expanded={true} scope={{ type: 'organization', organizationId }}>
  {#if hiddenPage}
    <FeatureHiddenNotice />
  {:else}
    <OrgProfilePrompt {organizationId} />
    {@render children?.()}
  {/if}
</SidenavPageLayout>
