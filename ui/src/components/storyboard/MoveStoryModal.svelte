<script lang="ts">
  import { columnActivity } from './activities';
  import { requestStoryFocus } from './focusStory';
  import { announceStoryMove } from './dndAria';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { StoryboardGoal, StoryboardStory } from '../../types/storyboard';

  interface Props {
    goals: StoryboardGoal[];
    story: StoryboardStory;
    /** where the story is now */
    goalId: string;
    columnId: string;
    sendSocketEvent: (event: string, data: string) => void;
    closeModal: () => void;
  }

  let { goals, story, goalId, columnId, sendSocketEvent, closeModal }: Props = $props();

  // the dialog is opened for one story, so it starts from where that story is
  // svelte-ignore state_referenced_locally
  let targetGoalId = $state(goalId);
  // svelte-ignore state_referenced_locally
  let targetColumnId = $state(columnId);
  let position: 'top' | 'bottom' = $state('bottom');

  const targetGoal = $derived(goals.find(goal => goal.id === targetGoalId));
  const columnName = (name: string, index: number) => name || `Column ${index + 1}`;

  // a goal's own columns are the only ones to choose from, so a change of goal picks its first
  function chooseGoal() {
    targetColumnId = targetGoal?.columns[0]?.id ?? '';
  }

  function handleMove(e: Event) {
    e.preventDefault();
    const column = targetGoal?.columns.find(column => column.id === targetColumnId);
    if (!targetGoal || !column) {
      return;
    }
    requestStoryFocus(story.id);
    announceStoryMove($LL.storyboardMovedToColumn({ story: story.name, column: columnName(column.name, targetGoal.columns.indexOf(column)) }));
    // the first story of the column that isn't this one, to go in front of it
    const first = column.stories.find(other => other.id !== story.id);
    sendSocketEvent(
      'move_story',
      JSON.stringify({
        storyId: story.id,
        goalId: targetGoal.id,
        columnId: column.id,
        placeBefore: position === 'top' && first ? first.id : '',
      }),
    );
    closeModal();
  }
</script>

<Modal {closeModal} ariaLabel={$LL.storyboardMoveStory()}>
  <form onsubmit={handleMove} name="moveStory" data-testid="move-story-form">
    <h2 class="mb-4 text-2xl font-semibold leading-tight text-gray-900 dark:text-gray-200">
      {$LL.storyboardMoveStory()}
    </h2>
    <p class="mb-4 text-gray-700 dark:text-gray-300 break-words">{story.name}</p>

    <div class="mb-4">
      <label class="block mb-1 font-bold text-gray-700 dark:text-gray-300" for="moveGoal">
        {$LL.storyboardMoveGoal()}
      </label>
      <SelectInput id="moveGoal" bind:value={targetGoalId} onchange={chooseGoal} data-testid="move-goal">
        {#each goals as goal (goal.id)}
          <option value={goal.id}>{goal.name}</option>
        {/each}
      </SelectInput>
    </div>

    <div class="mb-4">
      <label class="block mb-1 font-bold text-gray-700 dark:text-gray-300" for="moveColumn">
        {$LL.storyboardMoveColumn()}
      </label>
      <SelectInput id="moveColumn" bind:value={targetColumnId} data-testid="move-column">
        {#each targetGoal?.columns ?? [] as column, index (column.id)}
          {@const activity = columnActivity(targetGoal, column)}
          <option value={column.id}>{activity ? `${activity.name} › ` : ''}{columnName(column.name, index)}</option>
        {/each}
      </SelectInput>
    </div>

    <div class="mb-6">
      <label class="block mb-1 font-bold text-gray-700 dark:text-gray-300" for="movePosition">
        {$LL.storyboardMovePosition()}
      </label>
      <SelectInput id="movePosition" bind:value={position} data-testid="move-position">
        <option value="top">{$LL.storyboardMoveTop()}</option>
        <option value="bottom">{$LL.storyboardMoveBottom()}</option>
      </SelectInput>
    </div>

    <div class="text-end">
      <SolidButton type="submit" disabled={!targetGoal || targetColumnId === ''} testid="move-story-submit">
        {$LL.storyboardMove()}
      </SolidButton>
    </div>
  </form>
</Modal>
