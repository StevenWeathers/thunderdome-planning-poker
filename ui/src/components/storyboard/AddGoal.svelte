<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import StoryColorSelector from './StoryColorSelector.svelte';
  import type { ColorLegend } from '../../types/storyboard';
  import { onMount } from 'svelte';

  const StoryboardGoalDescriptionMaxLength = 1000;

  interface Props {
    handleGoalAdd?: any;
    toggleAddGoal?: any;
    handleGoalRevision?: any;
    goalId?: string;
    goalName?: string;
    goalDescription?: string;
    goalDefaultStoryColor?: string | null;
    colorLegend?: ColorLegend[];
  }

  let {
    handleGoalAdd = () => {},
    toggleAddGoal = () => {},
    handleGoalRevision = () => {},
    goalId = '',
    goalName = $bindable(''),
    goalDescription = '',
    goalDefaultStoryColor = null,
    colorLegend = [],
  }: Props = $props();

  let focusInput: any = $state();
  let selectedDefaultStoryColor = $state('');
  let description = $state('');

  $effect(() => {
    selectedDefaultStoryColor = goalDefaultStoryColor ?? '';
    description = goalDescription;
  });

  function handleSubmit(event: Event) {
    event.preventDefault();

    const defaultStoryColor = selectedDefaultStoryColor === '' ? null : selectedDefaultStoryColor;

    if (goalId === '') {
      handleGoalAdd({
        name: goalName,
        defaultStoryColor,
        description: description.trim(),
      });
    } else {
      handleGoalRevision({
        goalId,
        name: goalName,
        defaultStoryColor,
        description: description.trim(),
      });
    }
    toggleAddGoal();
  }

  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleAddGoal} ariaLabel={$LL.modalAddStoryboardGoal()}>
  <form onsubmit={handleSubmit} name="addGoal">
    <div class="mb-4">
      <label class="block text-lg text-gray-700 dark:text-gray-300 font-bold mb-2" for="goalName">
        {$LL.storyboardGoalName()}
      </label>
      <TextInput
        id="goalName"
        bind:value={goalName}
        placeholder={$LL.storyboardGoalNamePlaceholder()}
        name="goalName"
        bind:this={focusInput}
      />
    </div>
    <div class="mb-4">
      <label class="block text-lg text-gray-700 dark:text-gray-300 font-bold mb-2" for="goalDescription">
        {$LL.storyboardGoalDescription()}
      </label>
      <textarea
        id="goalDescription"
        name="goalDescription"
        bind:value={description}
        maxlength={StoryboardGoalDescriptionMaxLength}
        rows="3"
        placeholder={$LL.storyboardGoalDescriptionPlaceholder()}
        class="block w-full px-3 py-3 text-lg rounded-lg outline-none transition-all duration-300 bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-purple-500 dark:focus:ring-purple-400"
      ></textarea>
    </div>
    <div class="mb-4">
      <label class="block text-lg text-gray-700 dark:text-gray-300 font-bold mb-2" for="goalDefaultStoryColor">
        Default Story Color
      </label>
      <div id="goalDefaultStoryColor">
        <StoryColorSelector
          bind:value={selectedDefaultStoryColor}
          {colorLegend}
          allowNone={true}
          noneLabel="No default"
        />
      </div>
    </div>
    <div class="text-right">
      <div>
        <SolidButton type="submit">{$LL.save()}</SolidButton>
      </div>
    </div>
  </form>
</Modal>
