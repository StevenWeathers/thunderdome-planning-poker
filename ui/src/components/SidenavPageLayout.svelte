<script lang="ts">
  import SideNavigation from './global/SideNavigation.svelte';
  import type { NavItem, NavScope } from './global/navigation';

  // the type the layouts have always imported from here
  export type PageItem = NavItem;

  // Define the menu type for the SideNavigation component
  export type MenuType = 'admin' | 'user' | 'organization' | 'team' | 'department' | 'project' | string;

  interface Props {
    pages: PageItem[];
    activePage?: string;
    menuType?: MenuType;
    expanded?: boolean;
    scope?: NavScope;
    children?: import('svelte').Snippet;
  }

  let { pages, activePage = '', menuType = 'default', expanded, scope, children }: Props = $props();
</script>

<!-- the width is set so that the height is worked out at it, which matters for content such as charts that grow taller
     as they grow wider -->
<section class="flex min-h-screen w-full flex-col md:flex-row">
  <SideNavigation menuItems={pages} {activePage} {menuType} {expanded} {scope} />
  <div class="min-w-0 flex-1 px-4 py-4 md:py-6 md:px-6 lg:py-8 lg:px-8">
    {@render children?.()}
  </div>
</section>
