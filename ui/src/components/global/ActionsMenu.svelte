<script lang="ts">
  import { EllipsisIcon } from '@lucide/svelte';
  import type { Component } from 'svelte';

  interface Action {
    label: string;
    icon: Component;
    onclick: () => void;
    className?: string;
    testId?: string;
    disabled?: boolean;
    /** the key that does the same, shown beside the label. Whoever offers it handles the key. */
    shortcut?: string;
    /** makes it a switch, on or off, which leaves the menu open */
    pressed?: boolean;
  }

  interface Props {
    Icon?: Component;
    actions?: Action[];
    ariaLabel?: string;
    testId?: string;
    disabled?: boolean;
    iconSize?: 'small' | 'medium' | 'large';
    /** text beside the icon, for a menu that has to be found by its name */
    label?: string;
    /** the least width of the menu, for labels longer than a word */
    minWidthClass?: string;
    /** styles the button that opens the menu, in place of the usual look */
    buttonClass?: string;
  }

  let {
    Icon = EllipsisIcon,
    actions = [],
    ariaLabel = 'Actions menu',
    testId = 'actions-menu-button',
    disabled = false,
    iconSize = 'small',
    minWidthClass = 'min-w-32',
    label = '',
    buttonClass = '',
  }: Props = $props();

  let showActions = $state(false);

  function toggleActions() {
    showActions = !showActions;
  }

  function closeActions() {
    showActions = false;
  }

  function handleAction(action: Action) {
    if (action.disabled) return;
    action.onclick();
    if (action.pressed === undefined) closeActions();
  }

  let toggle = $state<HTMLButtonElement>();

  // on the elements rather than the document, so that the key only closes the menu it was pressed in
  function closeOnEscape(node: HTMLElement) {
    function handleKey(event: KeyboardEvent) {
      if (event.key !== 'Escape' || !showActions) return;
      event.stopPropagation();
      closeActions();
      toggle?.focus();
    }

    node.addEventListener('keydown', handleKey);

    return { destroy: () => node.removeEventListener('keydown', handleKey) };
  }

  function clickOutsideActions(node: HTMLElement) {
    function handleClick(event: MouseEvent) {
      if (showActions && !node.contains(event.target as Node)) {
        closeActions();
      }
    }

    document.addEventListener('click', handleClick, true);

    return {
      destroy() {
        document.removeEventListener('click', handleClick, true);
      },
    };
  }
</script>

<div class="relative" use:clickOutsideActions use:closeOnEscape>
  <button
    bind:this={toggle}
    onclick={toggleActions}
    class={buttonClass ||
      `${label ? 'flex items-center text-gray-600 dark:text-gray-300' : 'text-gray-400'} p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 hover:text-gray-600 dark:hover:text-gray-300 transition-all duration-200 focus:opacity-100 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800`}
    aria-label={ariaLabel}
    aria-expanded={showActions}
    data-testid={testId}
    {disabled}
  >
    <Icon class={iconSize === 'small' ? 'w-4 h-4' : iconSize === 'large' ? 'w-6 h-6' : 'w-5 h-5'} />
    {#if label}<span class="ms-1 text-sm">{label}</span>{/if}
  </button>

  {#if showActions}
    <!-- Actions Dropdown -->
    <div
      class="absolute top-full end-0 mt-1 bg-white dark:bg-gray-800 rounded-lg shadow-lg border border-gray-200 dark:border-gray-600 z-10 {minWidthClass}"
    >
      <div class="py-1">
        {#each actions as action}
          <button
            onclick={() => handleAction(action)}
            class="flex items-center gap-2 w-full px-3 py-2 text-sm text-start whitespace-nowrap {action.className ||
              'text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700'} transition-colors duration-150 {action?.disabled
              ? 'opacity-50 cursor-not-allowed'
              : ''}"
            data-testid={action.testId || `action-${action.label.toLowerCase().replace(/\s+/g, '-')}`}
            disabled={action?.disabled}
            aria-keyshortcuts={action.shortcut}
            aria-pressed={action.pressed}
          >
            <action.icon class="w-4 h-4" />
            {action.label}
            {#if action.shortcut}
              <kbd
                class="ms-auto ps-4 font-sans text-xs text-gray-500 dark:text-gray-400"
                aria-hidden="true"
                dir="ltr"
              >
                {action.shortcut}
              </kbd>
            {/if}
          </button>
        {/each}
      </div>
    </div>
  {/if}
</div>
