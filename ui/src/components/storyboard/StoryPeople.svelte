<script lang="ts">
  import { X } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { useStoryData } from './storyData';
  import type { StoryboardStory } from '../../types/storyboard';

  interface Props {
    story: StoryboardStory;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { story, sendSocketEvent }: Props = $props();

  const data = useStoryData();

  // someone who has left the storyboard and its project is still who the story is assigned to
  const unknownAssignee = $derived(
    story.assignee_id && !data.assignees().some(user => user.id === story.assignee_id) ? story.assignee_id : '',
  );

  const updateAssignee = (event: Event) => {
    sendSocketEvent(
      'update_story_assignee',
      JSON.stringify({ storyId: story.id, assigneeId: (event.target as HTMLSelectElement).value }),
    );
  };

  const updateDueDate = (dueDate: string) => {
    sendSocketEvent('update_story_due_date', JSON.stringify({ storyId: story.id, dueDate }));
  };
</script>

<div>
  <label for="storyAssignee" class="block text-gray-700 dark:text-gray-300 mb-2 text-lg">
    {$LL.storyboardAssignee()}
  </label>
  <SelectInput id="storyAssignee" name="storyAssignee" value={story.assignee_id ?? ''} onchange={updateAssignee}>
    <option value="">{$LL.storyboardUnassigned()}</option>
    {#if unknownAssignee}
      <option value={unknownAssignee}>{$LL.storyboardAssigneeUnknown()}</option>
    {/if}
    <!-- the disabled can't be given stories, one already theirs says so -->
    {#each data.assignees().filter(user => !user.memberDisabled || user.id === story.assignee_id) as user (user.id)}
      <option value={user.id}>
        {user.memberDisabled ? `${user.name} (${$LL.memberDisabled()})` : user.name}
      </option>
    {/each}
  </SelectInput>
</div>

<div>
  <label for="storyDueDate" class="block text-gray-700 dark:text-gray-300 mb-2 text-lg">
    {$LL.storyboardDueDate()}
  </label>
  <div class="flex items-center gap-2">
    <input
      id="storyDueDate"
      name="storyDueDate"
      type="date"
      class="bg-white dark:bg-gray-900 dark:focus:bg-gray-800 border-gray-200 dark:border-gray-600 border-2 appearance-none
                rounded w-full py-2 px-3 text-gray-700 dark:text-gray-400 leading-tight dark:[color-scheme:dark]
                focus:outline-none focus:border-indigo-500 focus:caret-indigo-500 dark:focus:border-yellow-400 dark:focus:caret-yellow-400"
      value={story.due_date ?? ''}
      onchange={event => updateDueDate((event.target as HTMLInputElement).value)}
    />
    {#if story.due_date}
      <button
        type="button"
        class="shrink-0 rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 dark:hover:bg-gray-700 dark:hover:text-red-300"
        aria-label={$LL.storyboardDueDateClear()}
        title={$LL.storyboardDueDateClear()}
        data-testid="story-due-clear"
        onclick={() => updateDueDate('')}
      >
        <X class="h-4 w-4" aria-hidden="true" />
      </button>
    {/if}
  </div>
</div>
