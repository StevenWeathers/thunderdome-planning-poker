<script lang="ts">
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { RetroPhaseLimits } from '../../types/retro';

  interface Props {
    // minutes for each timed phase, 0 is untimed
    phaseTimeLimits?: RetroPhaseLimits;
    // the discussion has a limit of its own only when the retro has one
    discussion?: boolean;
  }

  let {
    phaseTimeLimits = $bindable({ brainstorm: 0, group: 0, vote: 0, discuss: 0, action: 0 }),
    discussion = true,
  }: Props = $props();

  const limits = $derived([
    { phase: 'brainstorm' as const, id: 'phaseTimeLimitMin', label: $LL.retroPhaseTimeLimitMinLabel() },
    { phase: 'group' as const, id: 'groupTimeLimitMin', label: $LL.retroGroupTimeLimitMinLabel() },
    { phase: 'vote' as const, id: 'voteTimeLimitMin', label: $LL.retroVoteTimeLimitMinLabel() },
    ...(discussion
      ? [{ phase: 'discuss' as const, id: 'discussTimeLimitMin', label: $LL.retroDiscussTimeLimitMinLabel() }]
      : []),
    { phase: 'action' as const, id: 'actionTimeLimitMin', label: $LL.retroActionTimeLimitMinLabel() },
  ]);
</script>

{#each limits as limit (limit.phase)}
  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for={limit.id}>
      {limit.label}
    </label>
    <div class="control">
      <TextInput
        name={limit.id}
        bind:value={phaseTimeLimits[limit.phase]}
        id={limit.id}
        type="number"
        min="0"
        max="59"
      />
    </div>
  </div>
{/each}
