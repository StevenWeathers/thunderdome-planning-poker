<script lang="ts">
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    checked?: boolean;
    // a retro that is discussing keeps its phase
    disabled?: boolean;
  }

  let { checked = $bindable(true), disabled = false }: Props = $props();
</script>

<div>
  <Checkbox bind:checked id="discussionPhase" name="discussionPhase" label={$LL.retroDiscussionPhaseLabel()} {disabled} />
  <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.retroDiscussionPhaseHelp()}</p>
</div>
