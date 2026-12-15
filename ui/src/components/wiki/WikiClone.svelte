<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** the page's own title, which the copy is named after */
    title: string;
    /** whether pages are below it, which can be copied with it */
    hasChildren: boolean;
    saving: boolean;
    onClone: (title: string, includeChildren: boolean) => void;
    onClose: () => void;
  }

  let { title, hasChildren, saving, onClone, onClose }: Props = $props();

  // the dialog is opened for one page, so the title is only where the name starts
  let name = $state(untrack(() => $LL.wikiCloneTitle({ title })));
  let includeChildren = $state(false);
  let nameInput: { focus: () => void } | undefined;

  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    if (name.trim() && !saving) {
      onClone(name.trim(), includeChildren);
    }
  };

  onMount(() => nameInput?.focus());
</script>

<Modal closeModal={onClose} ariaLabel={$LL.wikiClone()} widthClasses="md:w-1/2">
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={submit}>
    <h2 class="text-xl font-semibold">{$LL.wikiClone()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiCloneHint()}</p>

    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiCloneTitle">
        {$LL.wikiCloneTitleLabel()}
      </label>
      <TextInput id="wikiCloneTitle" bind:this={nameInput} bind:value={name} maxlength="200" required />
    </div>

    {#if hasChildren}
      <Checkbox id="wikiCloneChildren" bind:checked={includeChildren} label={$LL.wikiCloneChildren()} />
    {/if}

    <div class="flex justify-end gap-2">
      <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving || !name.trim()} testid="wiki-clone-submit">
        {$LL.wikiClone()}
      </SolidButton>
    </div>
  </form>
</Modal>
