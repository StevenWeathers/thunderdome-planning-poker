<script module lang="ts">
  import apiclient from '../../apiclient';

  // the pages that use this take care of an expired sign in, so it isn't handled again
  const xfetch = apiclient(() => {});
</script>

<script lang="ts">
  import SidenavPageLayout, { type PageItem } from '../SidenavPageLayout.svelte';
  import { appRoutes } from '../../config';
  import FeatureHiddenNotice from '../settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures, type ScopeFeature } from '../settings/featureVisibility.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { loadOrgStructure, orgStructureEnabled } from './orgStructure.svelte';
  import {
    Network,
    User,
    Contact,
    BadgeCheck,
    UserPlus,
    Package,
    Route,
    Boxes,
    Layers,
    Target,
    CalendarDays,
    BookOpen,
    PartyPopper,
    ClipboardList,
    CalendarCheck,
    Settings,
    PencilRuler,
    Shapes, ShieldAlert } from '@lucide/svelte';

  interface Props {
    activePage?: string;
    children?: import('svelte').Snippet;
    organizationId: string;
    departmentId: string;
  }

  let { activePage = 'department', children, organizationId, departmentId }: Props = $props();

  const visible = useScopeFeatures(() => scopeApiPrefix({ organizationId, departmentId }));

  const orgPrefix = $derived(scopeApiPrefix({ organizationId }));
  $effect(() => {
    void loadOrgStructure(orgPrefix);
  });
  const structure = $derived(orgStructureEnabled(orgPrefix));

  // reviews are offered to admins only. Asked for each time, unlike the names in the header, as a role can change
  let isAdmin = $state(false);
  $effect(() => {
    const url = scopeApiPrefix({ organizationId, departmentId });
    isAdmin = false;
    let stale = false;
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        if (!stale) {
          isAdmin = result?.data?.organizationRole === 'ADMIN' || result?.data?.departmentRole === 'ADMIN';
        }
      })
      .catch(() => {
        // the admin links stay out when it can't be told, and the page says what went wrong
      });

    return () => {
      stale = true;
    };
  });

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

  const routePrefix = $derived(`${appRoutes.organization}/${organizationId}/department/${departmentId}`);

  // Department pages configuration
  let pages: PageItem[] = $derived(
    $LL
      ? [
          {
            name: 'Department',
            section: 'overview',
            label: $LL.department(),
            path: routePrefix,
            icon: Network,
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
            name: 'Roles',
            section: 'people',
            label: $LL.orgRoles(),
            path: `${routePrefix}/roles`,
            icon: BadgeCheck,
            enabled: structure,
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
            name: 'Holidays',
            section: 'delivery',
            label: $LL.holidays(),
            path: `${routePrefix}/holidays`,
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
            enabled: isAdmin && visible('reviews'),
          },
          {
            name: 'ReviewCycles',
            section: 'collaboration',
            label: $LL.reviewCycles(),
            path: `${routePrefix}/review-cycles`,
            icon: CalendarCheck,
            enabled: isAdmin && visible('reviews'),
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

<SidenavPageLayout
  {pages}
  {activePage}
  menuType="department"
  expanded={true}
  scope={{ type: 'department', organizationId, departmentId }}
>
  {#if hiddenPage}
    <FeatureHiddenNotice />
  {:else}
    {@render children?.()}
  {/if}
</SidenavPageLayout>
