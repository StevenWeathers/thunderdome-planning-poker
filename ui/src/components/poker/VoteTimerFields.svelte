<script lang="ts">
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    limitSec?: number;
    autoEnd?: boolean;
  }

  let { limitSec = $bindable(0), autoEnd = $bindable(false) }: Props = $props();

  // number inputs report strings, the API expects a number
  function setLimit(e: Event) {
    limitSec = Math.max(0, parseInt((e.currentTarget as HTMLInputElement).value, 10) || 0);
  }
</script>

<div class="mb-4">
  <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="voteTimeLimitSec">
    {$LL.voteTimeLimitLabel()}
  </label>
  <TextInput
    id="voteTimeLimitSec"
    name="voteTimeLimitSec"
    type="number"
    min="0"
    max="3600"
    value={limitSec ?? 0}
    onchange={setLimit}
  />
  <div class="mt-2">
    <Checkbox bind:checked={autoEnd} id="voteTimeAutoEnd" name="voteTimeAutoEnd" label={$LL.voteTimeAutoEndLabel()} />
  </div>
</div>
