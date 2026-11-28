<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import Badge from '../global/Badge.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { needsDiscussion, voteResults } from './asyncVoting';

  import type { PokerStory, PokerUser } from '../../types/poker';

  interface Props {
    story: PokerStory;
    points: Array<string>;
    users: Array<PokerUser>;
    hideVoterIdentity?: boolean;
    canManage?: boolean;
    onView: () => void;
    onRevote: () => void;
    onSavePoints: (points: string) => void;
  }

  let {
    story,
    points,
    users,
    hideVoterIdentity = false,
    canManage = false,
    onView,
    onRevote,
    onSavePoints,
  }: Props = $props();

  const CUSTOM = 'CUSTOM';

  let results = $derived(voteResults(story, points));
  // suggest the saved points, otherwise the value everyone agreed on
  let suggested = $derived(
    story.points !== '' ? story.points : !needsDiscussion(story) ? (results[0]?.value ?? '') : '',
  );
  let selected = $derived(suggested !== '' && !points.includes(suggested) ? CUSTOM : suggested);
  let custom = $derived(selected === CUSTOM ? suggested : '');

  const voterNames = (ids: Array<string>) => ids.map(id => users.find(u => u.id === id)?.name ?? '').join(', ');

  function save(e: Event) {
    e.preventDefault();
    const value = selected === CUSTOM ? custom.trim() : selected;
    if (value !== '') {
      onSavePoints(value);
    }
  }
</script>

<div class="p-4 border-b border-gray-300 dark:border-gray-700" data-testid="async-review-story" data-storyid={story.id}>
  <div class="flex flex-wrap items-center gap-2 mb-3 dark:text-white">
    <Badge label={story.type} />
    {#if story.referenceId}<span>[{story.referenceId}]</span>{/if}
    <span class="flex-1 font-bold">{story.name}</span>
    {#if needsDiscussion(story)}
      <span
        class="text-sm font-bold text-yellow-800 dark:text-yellow-400 border border-yellow-500 rounded px-2 py-1"
        data-testid="async-needs-discussion"
      >
        {$LL.asyncNeedsDiscussion()}
      </span>
    {/if}
    {#if story.points !== ''}
      <span
        class="font-bold text-green-600 dark:text-lime-400 border border-green-500 dark:border-lime-400 rounded px-2 py-1"
        data-testid="async-review-points"
      >
        {story.points}
      </span>
    {/if}
    <HollowButton color="blue" onClick={onView} testid="async-review-view">{$LL.view()}</HollowButton>
  </div>

  {#if results.length === 0}
    <p class="text-gray-600 dark:text-gray-400">{$LL.asyncNoVotes()}</p>
  {:else}
    <ul class="flex flex-wrap gap-2 mb-3">
      {#each results as result (result.value)}
        <li class="bg-gray-100 dark:bg-gray-700 dark:text-gray-200 rounded px-3 py-2" data-testid="async-result">
          <span class="font-bold">{result.value}</span> &times; {result.voterIds.length}
          {#if !hideVoterIdentity}
            <span class="block text-sm text-gray-600 dark:text-gray-400">{voterNames(result.voterIds)}</span>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  {#if canManage}
    <form class="flex flex-wrap items-center justify-end gap-2" onsubmit={save}>
      <HollowButton color="purple" onClick={onRevote} testid="async-revote">{$LL.asyncRevote()}</HollowButton>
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
      <SolidButton type="submit" testid="async-save-points">{$LL.save()}</SolidButton>
    </form>
  {/if}
</div>
