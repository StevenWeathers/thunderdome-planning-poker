<script lang="ts">
  import { ChevronDown } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import { isActiveItem, type NavGroup } from './navigation';

  interface Props {
    groups: NavGroup[];
    activePage: string;
    /** only the icons show, with the sections told apart by a line */
    rail?: boolean;
    collapsed: string[];
    /** the prefix of the test ids, as the menu and the drawer both show the items */
    testPrefix: string;
    onToggle: (key: string) => void;
    onNavigate?: () => void;
  }

  let { groups, activePage, rail = false, collapsed, testPrefix, onToggle, onNavigate }: Props = $props();

  const labels = $derived({
    overview: $LL.navSectionOverview(),
    people: $LL.navSectionPeople(),
    planning: $LL.navSectionPlanning(),
    delivery: $LL.navSectionDelivery(),
    collaboration: $LL.navSectionCollaboration(),
    knowledge: $LL.navSectionKnowledge(),
    settings: $LL.navSectionSettings(),
  });
</script>

<ul data-testid="{testPrefix}-nav">
  {#each groups as group, index (group.key)}
    {@const label = group.key ? labels[group.key] : ''}
    {@const isCollapsed = !!group.key && !rail && collapsed.includes(group.key)}
    {@const listId = `${testPrefix}-section-${group.key || 'main'}`}
    <li class={rail && index > 0 ? 'mt-2 border-t border-gray-300 pt-2 dark:border-gray-700' : 'mt-1'}>
      {#if label && !rail}
        <button
          type="button"
          class="flex w-full items-center justify-between px-4 py-1 text-start text-xs font-semibold uppercase tracking-wider text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-600 dark:focus-visible:outline-indigo-400"
          aria-expanded={!isCollapsed}
          aria-controls={listId}
          data-testid="{testPrefix}-nav-section"
          onclick={() => onToggle(group.key)}
        >
          <span class="min-w-0 break-words">{label}</span>
          <ChevronDown size={14} class="shrink-0 transition-transform {isCollapsed ? '-rotate-90 rtl:rotate-90' : ''}" />
        </button>
      {/if}
      <ul id={listId}>
        {#each group.items as item (item.name)}
          {@const active = isActiveItem(item, activePage)}
          {#if !isCollapsed || active}
            <li>
              <a
                href={item.path}
                class="mx-2 flex items-center rounded-md p-2 text-sm focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-600 dark:focus-visible:outline-indigo-400 {rail
                  ? 'justify-center'
                  : 'px-3'} {active ? 'bg-indigo-500 text-white' : 'text-gray-700 hover:bg-gray-300 dark:text-gray-200 dark:hover:bg-gray-700'}"
                data-testid="{testPrefix}-nav-item"
                aria-current={active ? 'page' : undefined}
                aria-label={rail ? item.label : undefined}
                title={rail ? item.label : undefined}
                onclick={() => onNavigate?.()}
              >
                <span class="shrink-0 {rail ? '' : 'me-3'}">
                  <item.icon size={20} />
                </span>
                {#if !rail}
                  <span class="min-w-0 break-words">{item.label}</span>
                {/if}
              </a>
            </li>
          {/if}
        {/each}
      </ul>
    </li>
  {/each}
</ul>
