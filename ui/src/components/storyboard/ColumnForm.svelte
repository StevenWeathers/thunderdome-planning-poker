<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import StoryColorSelector from './StoryColorSelector.svelte';
  import LL from '../../i18n/i18n-svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { ACTIVITY_NAME_MAX_LENGTH } from './activities';
  import type { ColorLegend, StoryboardActivity, StoryboardColumn } from '../../types/storyboard';
  import { onMount } from 'svelte';

  interface Props {
    toggleColumnEdit?: any;
    handleColumnRevision?: any;
    column?: StoryboardColumn | any;
    goalId?: string;
    colorLegend?: ColorLegend[];
    /** the activities of the column's goal, which it can be put in */
    activities?: StoryboardActivity[];
    sendSocketEvent?: (event: string, data: string) => void;
  }

  let {
    toggleColumnEdit = () => {},
    handleColumnRevision = () => {},
    goalId = '',
    colorLegend = [],
    activities = [],
    sendSocketEvent = () => {},
    column = $bindable({
      id: '',
      name: '',
      default_story_color: null,
      personas: [],
      stories: [],
      sort_order: '',
    }),
  }: Props = $props();

  let focusInput: any = $state();
  let columnName = $state(column.name);
  let selectedDefaultStoryColor = $state(column.default_story_color ?? '');
  const NEW_ACTIVITY = 'new';
  let selectedActivity = $state(column.activity_id ?? '');
  let newActivityName = $state('');

  $effect(() => {
    selectedActivity = column.activity_id ?? '';
    columnName = column.name;
    selectedDefaultStoryColor = column.default_story_color ?? '';
  });

  function handleSubmit(event: SubmitEvent) {
    event.preventDefault();

    const defaultStoryColor = selectedDefaultStoryColor === '' ? null : selectedDefaultStoryColor;

    const c = {
      id: column.id,
      name: columnName,
      defaultStoryColor,
    };

    handleColumnRevision(c);
    saveActivity();
    toggleColumnEdit();
  }

  function saveActivity() {
    const current = column.activity_id ?? '';
    if (selectedActivity === current) {
      return;
    }
    const set = (activityId: string) =>
      sendSocketEvent('set_column_activity', JSON.stringify({ columnId: column.id, activityId }));
    if (selectedActivity !== NEW_ACTIVITY) {
      set(selectedActivity);
    } else if (newActivityName.trim()) {
      // only a column in no activity can start one
      if (current) {
        set('');
      }
      sendSocketEvent('add_activity', JSON.stringify({ name: newActivityName.trim(), columnIds: [column.id] }));
    }
  }

  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleColumnEdit} ariaLabel={$LL.modalStoryboardColumnSettings()}>
  <form onsubmit={handleSubmit} name="addColumn">
    <div class="mb-4">
      <label class="block text-sm text-gray-700 dark:text-gray-400 font-bold mb-2" for="columnName">
        Column Name
      </label>
      <TextInput
        id="columnName"
        bind:value={columnName}
        placeholder="Enter a column name"
        name="columnName"
        bind:this={focusInput}
      />
    </div>
    <div class="mb-4">
      <label class="block text-sm text-gray-700 dark:text-gray-400 font-bold mb-2" for="columnDefaultStoryColor">
        Default Story Color
      </label>
      <div id="columnDefaultStoryColor">
        <StoryColorSelector
          bind:value={selectedDefaultStoryColor}
          {colorLegend}
          allowNone={true}
          noneLabel="No default"
        />
      </div>
    </div>
    <div class="mb-4">
      <label class="block text-sm text-gray-700 dark:text-gray-400 font-bold mb-2" for="columnActivity">
        {$LL.storyboardUserActivity()}
      </label>
      <SelectInput id="columnActivity" bind:value={selectedActivity} data-testid="column-activity">
        <option value="">{$LL.storyboardActivityNone()}</option>
        {#each activities as activity (activity.id)}
          <option value={activity.id}>{activity.name}</option>
        {/each}
        <option value={NEW_ACTIVITY}>{$LL.storyboardActivityNew()}</option>
      </SelectInput>
    </div>
    {#if selectedActivity === NEW_ACTIVITY}
      <div class="mb-4">
        <label class="block text-sm text-gray-700 dark:text-gray-400 font-bold mb-2" for="newActivityName">
          {$LL.storyboardActivityName()}
        </label>
        <TextInput
          id="newActivityName"
          name="newActivityName"
          bind:value={newActivityName}
          maxlength={ACTIVITY_NAME_MAX_LENGTH}
          required
        />
      </div>
    {/if}
    <div class="flex justify-end gap-2">
      <SolidButton type="submit">Save</SolidButton>
    </div>
  </form>
</Modal>
