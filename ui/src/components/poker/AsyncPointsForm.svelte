<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { needsDiscussion, voteResults } from './asyncVoting';

  import type { PokerStory } from '../../types/poker';

  interface Props {
    story: PokerStory;
    points: Array<string>;
    onSave: (points: string, rationale: string) => void;
  }

  let { story, points, onSave }: Props = $props();

  const CUSTOM = 'CUSTOM';

  // suggest the saved points, otherwise the value everyone agreed on
  let suggested = $derived(
    story.points !== ''
      ? story.points
      : !needsDiscussion(story)
        ? (voteResults(story, points)[0]?.value ?? '')
        : '',
  );
  let selected = $derived(suggested !== '' && !points.includes(suggested) ? CUSTOM : suggested);
  let custom = $derived(selected === CUSTOM ? suggested : '');
  let rationale = $state('');

  function save(e: Event) {
    e.preventDefault();
    const value = selected === CUSTOM ? custom.trim() : selected;
    if (value !== '') {
      onSave(value, rationale.trim());
      rationale = '';
    }
  }
</script>

<form class="flex flex-wrap items-center gap-2" onsubmit={save}>
  <div class="w-40">
    <SelectInput
      bind:value={selected}
      id="points-{story.id}"
      name="points-{story.id}"
      aria-label="{$LL.finalPoints()}: {story.name}"
      required
    >
      <option value="" disabled>{$LL.points()}</option>
      {#each points as point}
        <option value={point}>{point}</option>
      {/each}
      <option value={CUSTOM}>{$LL.asyncCustomPoints()}</option>
    </SelectInput>
  </div>
  {#if selected === CUSTOM}
    <div class="w-24">
      <TextInput
        name="custom-points-{story.id}"
        bind:value={custom}
        aria-label={$LL.asyncCustomPoints()}
        maxlength={3}
        required
      />
    </div>
  {/if}
  <div class="w-64">
    <TextInput
      name="rationale-{story.id}"
      bind:value={rationale}
      aria-label={$LL.pokerFinalRationale()}
      placeholder={$LL.pokerFinalRationale()}
      maxlength={500}
      data-testid="async-rationale"
    />
  </div>
  <SolidButton type="submit" testid="async-save-points">{$LL.save()}</SolidButton>
</form>
