<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { Sprint } from '../../types/sprint';

  interface Props {
    sprint: Sprint;
    toggleClose: () => void;
    onStart: (startDate: string, endDate: string) => void;
  }

  let { sprint, toggleClose, onStart }: Props = $props();

  // a date some days from today, in the viewer's time zone
  function day(offset: number) {
    const date = new Date();
    date.setDate(date.getDate() + offset);

    return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
  }

  let startDate = $state(untrack(() => sprint.startDate) || day(0));
  let endDate = $state(untrack(() => sprint.endDate) || day(14));

  function onSubmit(event: Event) {
    event.preventDefault();
    onStart(startDate, endDate);
  }

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.sprintStart()} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} class="space-y-4">
    <p class="text-lg font-semibold text-gray-800 dark:text-gray-200">
      {$LL.sprintStartPrompt({ name: sprint.name })}
    </p>
    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="startSprintFrom">{$LL.workItemStartDate()}</label>
        <TextInput bind:value={startDate} id="startSprintFrom" type="date" required />
      </div>
      <div>
        <label class={labelClass} for="startSprintTo">{$LL.workItemEndDate()}</label>
        <TextInput bind:value={endDate} id="startSprintTo" type="date" min={startDate || undefined} required />
      </div>
    </div>
    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" testid="sprint-start-confirm">{$LL.sprintStart()}</SolidButton>
    </div>
  </form>
</Modal>
