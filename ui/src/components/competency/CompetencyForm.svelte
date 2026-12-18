<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';

  import type { Competency } from '../../types/competency';

  interface Props {
    competency: Competency | null;
    toggleClose: () => void;
    save: (input: Omit<Competency, 'id'>) => void;
  }

  let { competency, toggleClose, save }: Props = $props();

  // the form is mounted anew for each competency
  // svelte-ignore state_referenced_locally
  let name = $state(competency?.name ?? '');
  // svelte-ignore state_referenced_locally
  let description = $state(competency?.description ?? '');
  // svelte-ignore state_referenced_locally
  let levels = $state<string[]>(competency ? [...competency.levels] : ['', '']);

  function submit(event: Event) {
    event.preventDefault();
    save({ name, description, levels });
  }

  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';
  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
</script>

<Modal closeModal={toggleClose} ariaLabel={competency ? $LL.competencyEdit() : $LL.competencyAdd()}>
  <form class="space-y-3 pt-6" onsubmit={submit}>
    <div>
      <label class={labelClass} for="competencyName">{$LL.competencyName()}</label>
      <TextInput id="competencyName" bind:value={name} maxlength="128" required />
    </div>
    <div>
      <label class={labelClass} for="competencyDescription">{$LL.competencyDescription()}</label>
      <textarea class={fieldClass} id="competencyDescription" rows="2" maxlength="2000" bind:value={description}
      ></textarea>
    </div>
    {#each levels as _, i}
      <div>
        <label class={labelClass} for="competencyLevel{i}">{$LL.competencyLevel()} {i + 1}</label>
        <textarea class={fieldClass} id="competencyLevel{i}" rows="2" maxlength="2000" bind:value={levels[i]} required
        ></textarea>
      </div>
    {/each}
    <div class="flex gap-2">
      {#if levels.length < 10}
        <HollowButton color="blue" onClick={() => levels.push('')}>{$LL.competencyLevelAdd()}</HollowButton>
      {/if}
      {#if levels.length > 1}
        <HollowButton color="red" onClick={() => levels.pop()}>{$LL.competencyLevelRemove()}</HollowButton>
      {/if}
    </div>
    <div class="text-right">
      <SolidButton type="submit">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
