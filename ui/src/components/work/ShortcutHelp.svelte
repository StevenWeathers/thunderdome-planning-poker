<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    toggleClose: () => void;
  }

  let { toggleClose }: Props = $props();

  const shortcuts = $derived([
    { keys: ['Ctrl', 'K'], label: $LL.shortcutPalette() },
    { keys: ['/'], label: $LL.shortcutSearch() },
    { keys: ['C'], label: $LL.shortcutCreateItem() },
    { keys: ['Q'], label: $LL.shortcutLogWork() },
    { keys: ['?'], label: $LL.shortcutHelp() },
  ]);
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.shortcutsTitle()} widthClasses="md:w-1/2">
  <div class="space-y-3 text-gray-800 dark:text-gray-200">
    <h2 class="pe-8 text-xl font-semibold dark:text-white">{$LL.shortcutsTitle()}</h2>
    <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.shortcutsNote()}</p>
    <dl class="divide-y divide-gray-200 dark:divide-gray-700" data-testid="shortcut-list">
      {#each shortcuts as shortcut (shortcut.label)}
        <div class="flex items-center justify-between gap-4 py-2">
          <dt>{shortcut.label}</dt>
          <dd class="flex gap-1" dir="ltr">
            {#each shortcut.keys as key (key)}
              <kbd
                class="rounded border border-gray-300 bg-gray-100 px-2 py-0.5 font-mono text-sm dark:border-gray-600 dark:bg-gray-700"
                >{key}</kbd
              >
            {/each}
          </dd>
        </div>
      {/each}
    </dl>
  </div>
</Modal>
