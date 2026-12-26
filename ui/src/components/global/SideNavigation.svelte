<script lang="ts">
  import { tick, untrack } from 'svelte';
  import { Menu, PanelLeftClose, PanelLeftOpen, X } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import NavSections from './NavSections.svelte';
  import ScopeHeader from './ScopeHeader.svelte';
  import {
    groupNavItems,
    isActiveItem,
    loadCollapsedSections,
    loadRailChoice,
    saveCollapsedSections,
    saveRailChoice,
    type NavItem,
    type NavScope,
  } from './navigation';

  interface Props {
    menuItems?: NavItem[];
    activePage?: string;
    menuType?: string;
    expanded?: boolean;
    /** where the menu is in the hierarchy, shown at the top with a way to switch */
    scope?: NavScope;
  }

  let { menuItems = [], activePage = '', menuType = '', expanded = false, scope }: Props = $props();

  // the choices are read once, as they are kept as they change
  let rail = $state(untrack(() => loadRailChoice(menuType) ?? !expanded));
  let collapsed = $state<string[]>(untrack(() => loadCollapsedSections(menuType)));
  let drawerOpen = $state(false);
  let menuButton: HTMLButtonElement | undefined = $state();
  let closeButton: HTMLButtonElement | undefined = $state();
  let drawer: HTMLElement | undefined = $state();

  const groups = $derived(groupNavItems(menuItems));
  const activeLabel = $derived(menuItems.find(item => item.enabled && isActiveItem(item, activePage))?.label);

  function toggleRail() {
    rail = !rail;
    saveRailChoice(menuType, rail);
  }

  function toggleSection(key: string) {
    collapsed = collapsed.includes(key) ? collapsed.filter(item => item !== key) : [...collapsed, key];
    saveCollapsedSections(menuType, collapsed);
  }

  async function openDrawer() {
    drawerOpen = true;
    await tick();
    closeButton?.focus();
  }

  function closeDrawer(returnFocus = true) {
    drawerOpen = false;
    if (returnFocus) {
      void tick().then(() => menuButton?.focus());
    }
  }

  // keeps Tab inside the drawer, which is a dialog over the page
  function onDrawerKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      closeDrawer();

      return;
    }
    if (event.key !== 'Tab' || !drawer) {
      return;
    }
    const focusable = [...drawer.querySelectorAll<HTMLElement>('a[href], button:not([disabled])')];
    if (!focusable.length) {
      return;
    }
    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    // the drawer itself has focus after a click on a blank part of it
    if (event.shiftKey && (document.activeElement === first || document.activeElement === drawer)) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  }
</script>

<!-- on small screens the menu is a bar with a button that opens a drawer, on larger ones it is beside the page -->
<div class="flex items-center gap-3 border-b border-gray-300 bg-gray-200 px-4 py-3 text-gray-800 print:hidden md:hidden dark:border-gray-800 dark:bg-gray-950 dark:text-white">
  <button
    bind:this={menuButton}
    type="button"
    class="rounded p-1 hover:bg-gray-300 dark:hover:bg-gray-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-600 dark:focus-visible:outline-indigo-400"
    aria-label={$LL.navOpenMenu()}
    aria-expanded={drawerOpen}
    data-testid="{menuType}-nav-open"
    onclick={openDrawer}
  >
    <Menu size={24} />
  </button>
  <span class="min-w-0 truncate text-sm font-semibold">{activeLabel ?? ''}</span>
</div>

{#if drawerOpen}
  <div class="fixed inset-0 z-[60] md:hidden print:hidden" role="presentation">
    <button
      type="button"
      class="absolute inset-0 h-full w-full cursor-default bg-black/60"
      aria-label={$LL.navCloseMenu()}
      tabindex="-1"
      onclick={() => closeDrawer()}
    ></button>
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div
      bind:this={drawer}
      class="absolute inset-y-0 start-0 flex w-72 max-w-[85vw] flex-col overflow-y-auto bg-gray-200 text-gray-800 shadow-xl dark:bg-gray-950 dark:text-white"
      role="dialog"
      tabindex="-1"
      aria-modal="true"
      aria-label={$LL.navMenu()}
      data-testid="{menuType}-nav-drawer"
      onkeydown={onDrawerKeydown}
    >
      <div class="flex justify-end p-4">
        <button
          bind:this={closeButton}
          type="button"
          class="rounded p-1 hover:bg-gray-300 dark:hover:bg-gray-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-600 dark:focus-visible:outline-indigo-400"
          aria-label={$LL.navCloseMenu()}
          data-testid="{menuType}-nav-close"
          onclick={() => closeDrawer()}
        >
          <X size={24} />
        </button>
      </div>
      {#if scope}
        <ScopeHeader {scope} />
      {/if}
      <nav aria-label={$LL.navMenu()} class="pb-4">
        <NavSections
          {groups}
          {activePage}
          {collapsed}
          testPrefix="{menuType}-drawer"
          onToggle={toggleSection}
          onNavigate={() => closeDrawer(false)}
        />
      </nav>
    </div>
  </div>
{/if}

<aside
  class="hidden min-h-screen shrink-0 border-e border-gray-300 bg-gray-200 text-gray-800 transition-all duration-300 ease-in-out print:hidden md:block dark:border-gray-800 dark:bg-gray-950 dark:text-white {rail
    ? 'w-16'
    : 'w-64'}"
>
  <div class="flex p-4 {rail ? 'justify-center' : 'justify-end'}">
    <button
      type="button"
      onclick={toggleRail}
      class="rounded p-1 hover:bg-gray-300 dark:hover:bg-gray-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-600 dark:focus-visible:outline-indigo-400"
      aria-label={rail ? $LL.navExpandMenu() : $LL.navCollapseMenu()}
      aria-expanded={!rail}
      data-testid="{menuType}-nav-toggle"
    >
      {#if rail}
        <PanelLeftOpen size={24} class="rtl:rotate-180" />
      {:else}
        <PanelLeftClose size={24} class="rtl:rotate-180" />
      {/if}
    </button>
  </div>
  {#if scope && !rail}
    <ScopeHeader {scope} />
  {/if}
  <nav aria-label={$LL.navMenu()}>
    <NavSections {groups} {activePage} {rail} {collapsed} testPrefix={menuType} onToggle={toggleSection} />
  </nav>
</aside>
