<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { LL } from '../../i18n/i18n-svelte';
  import { ACTIVITY_NAME_MAX_LENGTH } from './activities';

  interface Props {
    name: string;
    save: (name: string) => void;
    close: () => void;
  }

  let { name, save, close }: Props = $props();

  let value = $state(untrack(() => name));
  let input: TextInput | undefined = $state();

  function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    if (value.trim()) {
      save(value.trim());
    }
  }

  onMount(() => input?.focus());
</script>

<Modal closeModal={close} ariaLabel={$LL.storyboardActivityRename()}>
  <form onsubmit={handleSubmit} name="activity">
    <div class="mb-4">
      <label class="block text-sm text-gray-700 dark:text-gray-400 font-bold mb-2" for="activityName">
        {$LL.storyboardActivityName()}
      </label>
      <TextInput
        id="activityName"
        name="activityName"
        bind:value
        bind:this={input}
        maxlength={ACTIVITY_NAME_MAX_LENGTH}
        required
      />
    </div>
    <div class="flex justify-end gap-2">
      <SolidButton type="submit">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
