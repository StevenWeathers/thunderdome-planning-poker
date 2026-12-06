<script lang="ts">
  import { Plus, X } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { criteriaProgress } from './storyData';
  import { StoryboardCriterionMaxLength, StoryboardStoryMaxCriteria } from './storyLimits';
  import type { StoryboardStory } from '../../types/storyboard';

  interface Props {
    story: StoryboardStory;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { story, sendSocketEvent }: Props = $props();

  let text = $state('');

  const criteria = $derived(story.criteria ?? []);
  const progress = $derived(criteriaProgress(story));
  const percent = $derived(progress.total === 0 ? 0 : Math.round((progress.done / progress.total) * 100));

  function add(event: Event) {
    event.preventDefault();
    const value = text.trim();
    if (value === '' || criteria.length >= StoryboardStoryMaxCriteria) {
      return;
    }
    sendSocketEvent('add_story_criterion', JSON.stringify({ storyId: story.id, text: value }));
    text = '';
  }

  const toggle = (id: string, done: boolean) =>
    sendSocketEvent('toggle_story_criterion', JSON.stringify({ criterionId: id, done }));

  function edit(id: string, previous: string, event: Event) {
    const input = event.target as HTMLInputElement;
    const value = input.value.trim();
    if (value === previous) {
      return;
    }
    if (value === '') {
      // an empty criterion is not kept, the one that was there stays
      input.value = previous;
      return;
    }
    sendSocketEvent('edit_story_criterion', JSON.stringify({ criterionId: id, text: value }));
  }

  const remove = (id: string) => sendSocketEvent('delete_story_criterion', id);

  const inputClasses = `bg-white dark:bg-gray-900 dark:focus:bg-gray-800 border-gray-200 dark:border-gray-600 border-2 appearance-none
    rounded w-full py-1 px-2 text-sm text-gray-700 dark:text-gray-300 leading-tight
    focus:outline-none focus:border-indigo-500 focus:caret-indigo-500 dark:focus:border-yellow-400 dark:focus:caret-yellow-400`;
</script>

<section
  class="flex flex-col gap-3 rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30"
  aria-labelledby="story-criteria-heading"
  data-testid="story-criteria-section"
>
  <div class="flex items-center justify-between gap-3">
    <h3 id="story-criteria-heading" class="text-lg text-gray-700 dark:text-gray-300">{$LL.storyboardCriteria()}</h3>
    {#if progress.total > 0}
      <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="criteria-progress">
        {$LL.storyboardCriteriaProgress({ done: progress.done, total: progress.total })}
      </span>
    {/if}
  </div>

  {#if progress.total > 0}
    <div
      class="h-2 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-gray-600"
      role="progressbar"
      aria-valuemin="0"
      aria-valuemax="100"
      aria-valuenow={percent}
      aria-label={$LL.storyboardCriteria()}
    >
      <div class="h-full bg-green-500 transition-all" style="width: {percent}%"></div>
    </div>
  {/if}

  <ul class="flex flex-col gap-2">
    {#each criteria as criterion (criterion.id)}
      <li class="flex items-center gap-2" data-testid="story-criterion">
        <input
          type="checkbox"
          class="h-5 w-5 shrink-0 rounded border-gray-300 text-green-600 focus:ring-indigo-500"
          checked={criterion.done}
          aria-label={criterion.text}
          data-testid="story-criterion-done"
          onchange={event => toggle(criterion.id, (event.target as HTMLInputElement).checked)}
        />
        <input
          class="{inputClasses} {criterion.done ? 'line-through opacity-70' : ''}"
          value={criterion.text}
          maxlength={StoryboardCriterionMaxLength}
          aria-label={$LL.storyboardCriterionText()}
          data-testid="story-criterion-text"
          onchange={event => edit(criterion.id, criterion.text, event)}
        />
        <button
          type="button"
          class="shrink-0 rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 dark:hover:bg-gray-700 dark:hover:text-red-300"
          aria-label={$LL.storyboardCriterionRemove({ text: criterion.text })}
          title={$LL.storyboardCriterionRemove({ text: criterion.text })}
          data-testid="story-criterion-remove"
          onclick={() => remove(criterion.id)}
        >
          <X class="h-4 w-4" aria-hidden="true" />
        </button>
      </li>
    {/each}
  </ul>

  <form class="flex items-center gap-2" onsubmit={add}>
    <input
      class={inputClasses}
      bind:value={text}
      maxlength={StoryboardCriterionMaxLength}
      placeholder={$LL.storyboardCriterionPlaceholder()}
      aria-label={$LL.storyboardCriterionPlaceholder()}
      disabled={criteria.length >= StoryboardStoryMaxCriteria}
      data-testid="story-criterion-new"
    />
    <button
      type="submit"
      class="shrink-0 rounded p-1 text-gray-600 hover:bg-gray-200 dark:text-gray-300 dark:hover:bg-gray-700"
      aria-label={$LL.storyboardCriterionAdd()}
      title={$LL.storyboardCriterionAdd()}
      data-testid="story-criterion-add"
    >
      <Plus class="h-5 w-5" aria-hidden="true" />
    </button>
  </form>
</section>
