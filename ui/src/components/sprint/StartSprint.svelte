<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';
  import type { Sprint } from '../../types/sprint';

  interface Props {
    sprint: Sprint;
    /** the sprint last started, whose length this one is suggested to have */
    previous?: Sprint;
    /** how long it is suggested to be when there is none before it */
    defaultDays?: number;
    toggleClose: () => void;
    onStart: (startDate: string, endDate: string) => void;
  }

  let { sprint, previous, defaultDays = 14, toggleClose, onStart }: Props = $props();

  const dayLength = 86400000;

  // in the viewer's time zone
  function today() {
    const now = new Date();

    return new Date(now.getTime() - now.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
  }

  // dates alone are read as UTC, so no change of clocks gets in the way of counting days between them
  const addDays = (date: string, days: number) =>
    new Date(Date.parse(date) + days * dayLength).toISOString().slice(0, 10);

  function suggestedDays() {
    if (!previous?.startDate || !previous.endDate) {
      return defaultDays;
    }

    return Math.round((Date.parse(previous.endDate) - Date.parse(previous.startDate)) / dayLength);
  }

  let startDate = $state(untrack(() => sprint.startDate) || today());
  let endDate = $state(untrack(() => sprint.endDate || addDays(startDate, suggestedDays())));

  function onSubmit(event: Event) {
    event.preventDefault();
    onStart(startDate, endDate);
  }

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

<Modal closeModal={toggleClose} ariaLabel={$PL.sprintStart()} widthClasses="md:w-1/2">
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
      <SolidButton type="submit" testid="sprint-start-confirm">{$PL.sprintStart()}</SolidButton>
    </div>
  </form>
</Modal>
