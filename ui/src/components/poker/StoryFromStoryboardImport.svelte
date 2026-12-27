<script lang="ts">
  import SelectInput from '../forms/SelectInput.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { onMount } from 'svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    notifications: NotificationService;
    xfetch: ApiClient;
    handleImport: any;
  }

  let { notifications, xfetch, handleImport }: Props = $props();

  let selectedStoryboardIdx = $state('');
  let storyboards = $state([]);
  let storyboard = $state({
    id: '',
    goals: [],
  });
  let selectedGoalIdx: number | '' = $state('');

  function getStoryboards() {
    xfetch(`/api/users/${$user.id}/storyboards?limit=${9999}&offset=${0}`)
      .then(res => res.json())
      .then(function (result) {
        storyboards = result.data;
      })
      .catch(function () {
        notifications.danger($LL.getStoryboardsErrorMessage());
      });
  }

  function getStoryboardStories() {
    if (selectedStoryboardIdx === '') {
      return;
    }
    const storyboardId = storyboards[selectedStoryboardIdx].id;
    xfetch(`/api/storyboards/${storyboardId}`)
      .then(res => res.json())
      .then(function (result) {
        storyboard = result.data;
        if (storyboard.goals.length === 1) {
          selectedGoalIdx = 0;
        }
      })
      .catch(function () {
        notifications.danger($LL.getStoryboardErrorMessage());
      });
  }

  const importStory = (columnIdx, storyIdx) => () => {
    const selectedStory = storyboard.goals[selectedGoalIdx].columns[columnIdx].stories[storyIdx];

    handleImport({
      name: selectedStory.name,
      type: 'Story',
      link: selectedStory.link,
      description: selectedStory.content,
      storyboardStoryId: selectedStory.id,
    });
  };

  onMount(() => {
    getStoryboards();
  });
</script>

<div class="mb-4">
  <SelectInput
    id="selectedStoryboard"
    aria-label={$LL.importSelectStoryboard()}
    bind:value={selectedStoryboardIdx}
    onchange={getStoryboardStories}
  >
    <option value="" disabled>{$LL.importSelectStoryboard()}</option>
    {#each storyboards as storyboard, idx}
      <option value={idx}>{storyboard.name}</option>
    {/each}
  </SelectInput>
</div>

<div class="mb-4">
  <SelectInput
    id="selectedGoal"
    aria-label={$LL.importSelectGoal()}
    bind:value={selectedGoalIdx}
    onchange={getStoryboardStories}
    disabled={selectedStoryboardIdx === ''}
  >
    <option value="" disabled>{$LL.importSelectGoal()}</option>
    {#if selectedStoryboardIdx !== ''}
      {#each storyboard.goals as goal, idx}
        <option value={idx}>{goal.name}</option>
      {/each}
    {/if}
  </SelectInput>
</div>

{#if selectedGoalIdx !== ''}
  <div class="mb-4">
    {#each storyboard.goals[selectedGoalIdx].columns as column, cIdx}
      {#each column.stories as story, sIdx}
        {#if story.name !== ''}
          <div
            class="p-2 w-full flex flex-wrap justify-between bg-gray-200 dark:bg-gray-900 dark:text-white rounded shadow mb-2 items-center"
          >
            <div>
              {story.name}
            </div>
            <div>
              <SolidButton onClick={importStory(cIdx, sIdx)}>{$LL.jiraImportOne()}</SolidButton>
            </div>
          </div>
        {/if}
      {/each}
    {/each}
  </div>
{/if}
