<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import ColorPicker from '../forms/ColorPicker.svelte';
  import { onMount } from 'svelte';

  interface Props {
    toggleCreate?: any;
    handleCreate?: any;
    departmentName?: string;
    color?: string;
  }

  let {
    toggleCreate = () => {},
    handleCreate = () => {},
    departmentName = $bindable(''),
    color = $bindable('gray'),
  }: Props = $props();

  function onSubmit(e: SubmitEvent) {
    e.preventDefault();

    handleCreate(departmentName, color);
  }

  let createDisabled = $derived(departmentName === '');

  let focusInput: any = $state();
  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleCreate} ariaLabel={$LL.modalCreateDepartment()}>
  <form onsubmit={onSubmit} name="createDepartment">
    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="departmentName">
        {$LL.departmentName()}
      </label>
      <TextInput
        bind:value={departmentName}
        bind:this={focusInput}
        placeholder={$LL.departmentNamePlaceholder()}
        id="departmentName"
        name="departmentName"
        required
      />
    </div>

    <div class="mb-4">
      <ColorPicker bind:value={color} name="departmentColor" />
    </div>

    <div>
      <div class="text-right">
        <SolidButton type="submit" disabled={createDisabled}>
          {$LL.departmentSave()}
        </SolidButton>
      </div>
    </div>
  </form>
</Modal>
