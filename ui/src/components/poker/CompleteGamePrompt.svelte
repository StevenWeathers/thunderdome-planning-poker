<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    onComplete: () => void;
    onDismiss: () => void;
  }

  let { onComplete, onDismiss }: Props = $props();
</script>

<div
  class="mb-6 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-green-300 bg-green-50 px-4 py-3 dark:border-green-700 dark:bg-green-900/30"
  role="status"
  data-testid="complete-game-prompt"
>
  <p class="font-semibold text-green-800 dark:text-green-200">{$LL.completeGamePrompt()}</p>
  <div class="flex gap-2">
    <HollowButton color="green" onClick={onDismiss} testid="complete-game-dismiss">{$LL.dismiss()}</HollowButton>
    <SolidButton color="green" onClick={onComplete} testid="complete-game-action">{$LL.completeGame()}</SolidButton>
  </div>
</div>
