<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    name: string;
    saving: boolean;
    handleLock: (reason: string) => void;
    toggleClose: () => void;
  }

  let { name, saving, handleLock, toggleClose }: Props = $props();

  let reason = $state('');

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (reason.trim()) {
      handleLock(reason.trim());
    }
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.publicLinkLockTitle({ name })} widthClasses="md:w-1/2">
  <form class="space-y-4 pt-4 text-gray-800 dark:text-gray-200" onsubmit={submit}>
    <h2 class="break-words text-xl font-semibold">{$LL.publicLinkLockTitle({ name })}</h2>
    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="publicLinkLockReason">
        {$LL.publicLinkLockReason()}
      </label>
      <textarea
        id="publicLinkLockReason"
        bind:value={reason}
        maxlength="500"
        rows="4"
        required
        class="w-full rounded border-2 border-gray-300 bg-gray-100 p-2 text-gray-700 focus:border-indigo-500 focus:bg-white focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-200 dark:focus:border-yellow-400"
      ></textarea>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.publicLinkLockHint()}</p>
    </div>
    <div class="flex justify-end">
      <SolidButton type="submit" color="red" disabled={saving || !reason.trim()} testid="public-link-lock-save">
        {$LL.publicLinkLock()}
      </SolidButton>
    </div>
  </form>
</Modal>
