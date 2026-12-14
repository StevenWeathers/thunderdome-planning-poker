<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import ColorPicker from '../forms/ColorPicker.svelte';
  import { onMount } from 'svelte';

  interface Props {
    teamName?: string;
    color?: string;
    toggleCreate?: any;
    handleCreate?: any;
  }

  let {
    teamName = $bindable(''),
    color = $bindable('gray'),
    toggleCreate = () => {},
    handleCreate = () => {},
  }: Props = $props();

  function onSubmit(e: SubmitEvent) {
    e.preventDefault();

    handleCreate(teamName, color);
  }

  let createDisabled = $derived(teamName === '');

  let focusInput: any = $state();
  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleCreate} ariaLabel={$LL.modalCreateTeam()}>
  <form onsubmit={onSubmit} name="createTeam">
    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="teamName">
        {$LL.teamName()}
      </label>
      <TextInput
        bind:value={teamName}
        bind:this={focusInput}
        placeholder={$LL.teamNamePlaceholder()}
        id="teamName"
        name="teamName"
        required
      />
    </div>

    <div class="mb-4">
      <ColorPicker bind:value={color} name="teamColor" />
    </div>

    <div>
      <div class="text-right">
        <SolidButton type="submit" disabled={createDisabled}>
          {$LL.teamSave()}
        </SolidButton>
      </div>
    </div>
  </form>
</Modal>
