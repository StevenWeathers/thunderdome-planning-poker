<script lang="ts">
  import { Plus } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { labelColorClass, labelColorNames, useStoryData } from './storyData';
  import { StoryboardStoryMaxLabels, StoryboardLabelMaxPerBoard, StoryboardLabelNameMaxLength } from './storyLimits';
  import type { StoryboardStory } from '../../types/storyboard';

  interface Props {
    story: StoryboardStory;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { story, sendSocketEvent }: Props = $props();

  const data = useStoryData();

  let newLabel = $state('');
  // the name of a label that was made here, to give to the story once the board has it
  let pendingLabel = $state('');

  const given = $derived(story.label_ids ?? []);
  const atLimit = $derived(given.length >= StoryboardStoryMaxLabels);

  function toggle(labelId: string) {
    const next = given.includes(labelId) ? given.filter(id => id !== labelId) : [...given, labelId];
    sendSocketEvent('update_story_labels', JSON.stringify({ storyId: story.id, labelIds: next }));
  }

  // a label made here is given to the story, once the board has it, and gets the next color of the palette
  function addLabel(event: Event) {
    event.preventDefault();
    const name = newLabel.trim();
    if (name === '' || data.labels().length >= StoryboardLabelMaxPerBoard) {
      return;
    }
    const existing = data.labels().find(label => label.name.toLowerCase() === name.toLowerCase());
    if (existing) {
      if (!given.includes(existing.id)) {
        toggle(existing.id);
      }
    } else {
      pendingLabel = name;
      sendSocketEvent(
        'add_label',
        JSON.stringify({ name, color: labelColorNames[data.labels().length % labelColorNames.length] }),
      );
    }
    newLabel = '';
  }
  $effect(() => {
    if (!pendingLabel) {
      return;
    }
    const made = data.labels().find(label => label.name.toLowerCase() === pendingLabel.toLowerCase());
    if (made) {
      pendingLabel = '';
      if (!given.includes(made.id)) {
        toggle(made.id);
      }
    }
  });
</script>

<div>
  <div class="block text-gray-700 dark:text-gray-300 mb-2 text-lg" id="storyLabelsLabel">{$LL.storyboardLabels()}</div>
  <div class="flex flex-wrap gap-1.5" role="group" aria-labelledby="storyLabelsLabel" data-testid="story-labels">
    {#each data.labels() as label (label.id)}
      {@const on = given.includes(label.id)}
      <button
        type="button"
        class="rounded-full px-2.5 py-0.5 text-sm transition-opacity {labelColorClass(label.color)} {on
          ? 'ring-2 ring-offset-1 ring-indigo-500 dark:ring-yellow-400 dark:ring-offset-gray-800'
          : 'opacity-60 hover:opacity-100'}"
        aria-pressed={on}
        disabled={!on && atLimit}
        data-testid="story-label-toggle"
        onclick={() => toggle(label.id)}
      >
        {label.name}
      </button>
    {:else}
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.storyboardLabelsEmpty()}</p>
    {/each}
  </div>
  <form class="mt-2 flex items-center gap-2" onsubmit={addLabel}>
    <input
      class="bg-white dark:bg-gray-900 dark:focus:bg-gray-800 border-gray-200 dark:border-gray-600 border-2 appearance-none
                rounded w-full py-1 px-2 text-sm text-gray-700 dark:text-gray-400 leading-tight
                focus:outline-none focus:border-indigo-500 focus:caret-indigo-500 dark:focus:border-yellow-400 dark:focus:caret-yellow-400"
      bind:value={newLabel}
      maxlength={StoryboardLabelNameMaxLength}
      placeholder={$LL.storyboardLabelNew()}
      aria-label={$LL.storyboardLabelNew()}
      data-testid="story-label-new"
    />
    <button
      type="submit"
      class="shrink-0 rounded p-1 text-gray-600 hover:bg-gray-200 dark:text-gray-300 dark:hover:bg-gray-700"
      aria-label={$LL.storyboardLabelAdd()}
      title={$LL.storyboardLabelAdd()}
      data-testid="story-label-add"
    >
      <Plus class="h-5 w-5" aria-hidden="true" />
    </button>
  </form>
</div>
