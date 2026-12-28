<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { folderLabel, folderMaxDepth, folderTree, withSubfolders } from './testing';
  import LL from '../../i18n/i18n-svelte';
  import type { TestFolder } from '../../types/testing';

  interface Props {
    folders: TestFolder[];
    /** the folder being changed, none when making one */
    folder?: TestFolder;
    /** where a new folder starts */
    parentId?: string;
    onSave: (values: { name: string; parentId: string }) => void;
    onClose: () => void;
  }

  let { folders, folder, parentId = '', onSave, onClose }: Props = $props();

  // svelte-ignore state_referenced_locally
  let name = $state(folder?.name ?? '');
  // svelte-ignore state_referenced_locally
  let parent = $state(folder?.parentId ?? parentId);

  // it can't go inside itself
  const own = $derived(folder ? withSubfolders(folders, folder.id) : new Set<string>());
  const parents = $derived(folderTree(folders).filter(option => !own.has(option.id) && option.depth < folderMaxDepth));

  function submit(event: Event) {
    event.preventDefault();
    if (name.trim()) {
      onSave({ name: name.trim(), parentId: parent });
    }
  }
</script>

<Modal closeModal={onClose} ariaLabel={folder ? $LL.testFolderEdit() : $LL.testFolderCreate()}>
  <form onsubmit={submit} class="space-y-4 pt-8">
    <div>
      <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-300" for="testFolderName">
        {$LL.name()}
      </label>
      <TextInput id="testFolderName" bind:value={name} maxlength={100} required />
    </div>
    <div>
      <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-300" for="testFolderParent">
        {$LL.testFolderParent()}
      </label>
      <SelectInput id="testFolderParent" bind:value={parent}>
        <option value="">{$LL.testFolderTopLevel()}</option>
        {#each parents as option (option.id)}
          <option value={option.id}>{folderLabel(option)}</option>
        {/each}
      </SelectInput>
    </div>
    <div class="flex justify-end gap-2">
      <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={!name.trim()} testid="test-folder-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
