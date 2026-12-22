<script lang="ts">
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import ItemDescription from '../workitem/ItemDescription.svelte';
  import { pitchAppetiteName, pitchStateName } from './pitch';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemPitch } from '../../types/workitem';

  interface Props {
    pitch: ItemPitch;
    /** false when the project has pitches turned off, which leaves only the text there is, to be read */
    on: boolean;
    readOnly?: boolean;
    /** who can be mentioned */
    people: { id: string; name: string }[];
    projectPrefix: string;
    /** saves what is given of the pitch, answering whether it could */
    onSave: (changes: Partial<ItemPitch>) => Promise<boolean>;
    onDirty: (field: string, dirty: boolean) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { pitch, on, readOnly = false, people, projectPrefix, onSave, onDirty, xfetch, notifications }: Props = $props();

  const locked = $derived(readOnly || !on);
  // one in a sprint is bet, and stays so while it is there
  const bet = $derived(pitch.state === 'bet');

  const texts = $derived(
    [
      { field: 'solution' as const, label: $LL.pitchSolution() },
      { field: 'rabbitHoles' as const, label: $LL.pitchRabbitHoles() },
      { field: 'noGos' as const, label: $LL.pitchNoGos() },
    ].filter(text => on || pitch[text.field] !== ''),
  );
</script>

<div class="space-y-6" data-testid="pitch-panel">
  {#if on}
    <div class="flex flex-wrap items-end gap-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800">
      <div>
        <span class="block text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.pitchState()}</span>
        <span class="font-semibold text-gray-900 dark:text-white" data-testid="pitch-state">
          {pitchStateName($LL, pitch.state)}
        </span>
      </div>
      <div class="w-48">
        <label class="block text-sm font-semibold uppercase text-gray-500 dark:text-gray-400" for="pitchAppetite">
          {$LL.pitchAppetite()}
        </label>
        <SelectInput
          id="pitchAppetite"
          value={pitch.appetite}
          disabled={locked}
          onchange={(event: Event) =>
            onSave({ appetite: (event.target as HTMLSelectElement).value as ItemPitch['appetite'] })}
        >
          <option value="" disabled={bet && pitch.appetite !== ''}>{pitchAppetiteName($LL, '')}</option>
          <option value="small">{pitchAppetiteName($LL, 'small')}</option>
          <option value="big">{pitchAppetiteName($LL, 'big')}</option>
        </SelectInput>
      </div>
      {#if !locked && !bet}
        {#if pitch.state === 'shaping'}
          <HollowButton onClick={() => onSave({ state: 'ready' })} testid="pitch-ready">
            {$LL.pitchMarkReady()}
          </HollowButton>
        {:else}
          <HollowButton onClick={() => onSave({ state: 'shaping' })} testid="pitch-shaping">
            {$LL.pitchBackToShaping()}
          </HollowButton>
        {/if}
      {/if}
    </div>
  {/if}

  {#each texts as text (text.field)}
    <ItemDescription
      name={text.field}
      title={text.label}
      html={pitch[text.field]}
      {people}
      {projectPrefix}
      readOnly={locked}
      onSave={html => onSave({ [text.field]: html })}
      onDirty={dirty => onDirty(text.field, dirty)}
      {xfetch}
      {notifications}
    />
  {/each}
</div>
