<script lang="ts">
  import { Plus, TriangleAlert, X } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { scheduleConflicts, useStoryData } from './storyData';
  import { StoryboardStoryMaxDependencies } from './storyLimits';
  import type { StoryboardStory } from '../../types/storyboard';

  interface Props {
    story: StoryboardStory;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { story, sendSocketEvent }: Props = $props();

  const data = useStoryData();

  let choice = $state('');

  const refs = $derived(new Map(data.stories().map(ref => [ref.id, ref])));
  const waitsOn = $derived((story.depends_on ?? []).map(id => refs.get(id)).filter(ref => ref !== undefined));
  // the stories that wait on this one, for the person to see what a change to it holds up
  const blocks = $derived(
    data
      .stories()
      .filter(ref => data.storyMap().get(ref.id)?.depends_on?.includes(story.id)),
  );
  const candidates = $derived(
    data.stories().filter(ref => ref.id !== story.id && !(story.depends_on ?? []).includes(ref.id)),
  );
  const conflicts = $derived(scheduleConflicts(story, data.storyMap(), data.releases()));
  const atLimit = $derived(waitsOn.length >= StoryboardStoryMaxDependencies);

  const nameOf = (ref: { name: string }) => ref.name || $LL.storyboardDependencyUnnamed();
  const placeOf = (ref: { goal: string; column: string }) => [ref.goal, ref.column].filter(Boolean).join(' › ');

  function add(event: Event) {
    event.preventDefault();
    if (!choice || atLimit) {
      return;
    }
    sendSocketEvent('add_story_dependency', JSON.stringify({ storyId: story.id, dependsOnId: choice }));
    choice = '';
  }

  const remove = (dependsOnId: string) =>
    sendSocketEvent('delete_story_dependency', JSON.stringify({ storyId: story.id, dependsOnId }));
</script>

<section
  class="flex flex-col gap-3 rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30"
  aria-labelledby="story-dependencies-heading"
  data-testid="story-dependencies-section"
>
  <h3 id="story-dependencies-heading" class="text-lg text-gray-700 dark:text-gray-300">
    {$LL.storyboardDependencies()}
  </h3>

  {#if conflicts.length > 0}
    <p
      class="flex items-start gap-2 rounded bg-red-100 p-2 text-sm text-red-900 dark:bg-red-900/40 dark:text-red-100"
      role="status"
      data-testid="story-conflict-notice"
    >
      <TriangleAlert class="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
      {$LL.storyboardDependencyConflict({ names: conflicts.map(entry => nameOf(entry)).join(', ') })}
    </p>
  {/if}

  <div>
    <div class="mb-1 text-sm font-semibold text-gray-600 dark:text-gray-400">{$LL.storyboardDependsOn()}</div>
    {#if waitsOn.length === 0}
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.storyboardDependencyNone()}</p>
    {/if}
    <ul class="flex flex-col gap-1">
      {#each waitsOn as ref (ref.id)}
        <li class="flex items-center gap-2 text-gray-800 dark:text-gray-200" data-testid="story-dependency">
          <div class="min-w-0 flex-1 break-words">
            <span class={ref.closed ? 'line-through opacity-70' : ''} dir="auto">{nameOf(ref)}</span>
            <span class="text-sm text-gray-500 dark:text-gray-400">· {placeOf(ref)}</span>
          </div>
          <button
            type="button"
            class="shrink-0 rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 dark:hover:bg-gray-700 dark:hover:text-red-300"
            aria-label={$LL.storyboardDependencyRemove({ name: nameOf(ref) })}
            title={$LL.storyboardDependencyRemove({ name: nameOf(ref) })}
            data-testid="story-dependency-remove"
            onclick={() => remove(ref.id)}
          >
            <X class="h-4 w-4" aria-hidden="true" />
          </button>
        </li>
      {/each}
    </ul>
  </div>

  {#if blocks.length > 0}
    <div>
      <div class="mb-1 text-sm font-semibold text-gray-600 dark:text-gray-400">{$LL.storyboardBlocks()}</div>
      <ul class="flex flex-col gap-1">
        {#each blocks as ref (ref.id)}
          <li class="text-gray-800 dark:text-gray-200" data-testid="story-dependent">
            <span class={ref.closed ? 'line-through opacity-70' : ''} dir="auto">{nameOf(ref)}</span>
            <span class="text-sm text-gray-500 dark:text-gray-400">· {placeOf(ref)}</span>
          </li>
        {/each}
      </ul>
    </div>
  {/if}

  <form class="flex items-center gap-2" onsubmit={add}>
    <div class="min-w-0 flex-1">
      <SelectInput
        id="storyDependencyPick"
        name="storyDependencyPick"
        value={choice}
        aria-label={$LL.storyboardDependencyAdd()}
        disabled={atLimit}
        onchange={event => (choice = (event.target as HTMLSelectElement).value)}
      >
        <option value="">{$LL.storyboardDependencyPick()}</option>
        {#each candidates as ref (ref.id)}
          <option value={ref.id}>{nameOf(ref)} — {placeOf(ref)}</option>
        {/each}
      </SelectInput>
    </div>
    <button
      type="submit"
      class="shrink-0 rounded p-1 text-gray-600 hover:bg-gray-200 disabled:opacity-50 dark:text-gray-300 dark:hover:bg-gray-700"
      aria-label={$LL.storyboardDependencyAdd()}
      title={$LL.storyboardDependencyAdd()}
      disabled={!choice || atLimit}
      data-testid="story-dependency-add"
    >
      <Plus class="h-5 w-5" aria-hidden="true" />
    </button>
  </form>
</section>
