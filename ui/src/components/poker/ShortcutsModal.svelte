<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { singleKeysEnabled } from '../work/shortcuts';

  interface Props {
    closeModal: () => void;
    isFacilitator?: boolean;
    isAsync?: boolean;
    isAffinity?: boolean;
  }

  let { closeModal, isFacilitator = false, isAsync = false, isAffinity = false }: Props = $props();

  const shortcuts = $derived([
    { keys: ['c'], description: $LL.pokerShortcutFocusCards() },
    { keys: ['Backspace'], description: $LL.pokerShortcutRetract() },
    { keys: ['← →', 'Enter'], description: $LL.pokerShortcutCards() },
    ...(isAsync
      ? [
          { keys: ['['], description: $LL.pokerShortcutPreviousStory() },
          { keys: [']'], description: $LL.pokerShortcutNextStory() },
        ]
      : []),
    ...(isFacilitator && !isAsync
      ? [
          { keys: ['r'], description: $LL.pokerShortcutReveal() },
          ...(isAffinity
            ? []
            : [
                { keys: ['v'], description: $LL.pokerShortcutRestart() },
                { keys: ['f'], description: $LL.pokerShortcutFinalPoints() },
                { keys: ['s'], description: $LL.pokerShortcutSkip() },
              ]),
        ]
      : []),
    ...(isFacilitator ? [{ keys: ['n'], description: $LL.pokerShortcutAddStory() }] : []),
    { keys: ['?'], description: $LL.pokerShortcutHelp() },
  ]);
</script>

<Modal {closeModal} ariaLabel={$LL.storyboardShortcuts()}>
  <h2 class="mb-4 text-2xl font-semibold leading-tight text-gray-900 dark:text-gray-200">
    {$LL.storyboardShortcuts()}
  </h2>
  <dl class="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2" data-testid="shortcuts-list" dir="auto">
    {#each shortcuts as shortcut (shortcut.description)}
      <dt class="flex gap-1 justify-end" dir="ltr">
        {#each shortcut.keys as key, index (index)}
          <kbd
            class="px-2 py-0.5 rounded border border-gray-300 dark:border-gray-600 bg-gray-100 dark:bg-gray-700 text-sm font-mono text-gray-900 dark:text-gray-100"
            >{key}</kbd
          >
        {/each}
      </dt>
      <dd class="text-gray-700 dark:text-gray-300">{shortcut.description}</dd>
    {/each}
  </dl>
  {#if !$singleKeysEnabled}
    <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">{$LL.shortcutsOff()}</p>
  {/if}
</Modal>
