<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  interface Props {
    storyboardId: string;
    storyboardName: string;
    xfetch: any;
    notifications: any;
    router: any;
    closeModal: () => void;
  }

  let { storyboardId, storyboardName, xfetch, notifications, router, closeModal }: Props = $props();

  let name = $state('');
  let working = $state(false);
  let focusInput: any = $state();

  onMount(() => {
    name = $LL.storyboardDuplicateDefaultName({ name: storyboardName });
    focusInput?.focus();
  });

  async function handleSubmit(event: Event) {
    event.preventDefault();
    working = true;
    try {
      const res = await xfetch(`/api/storyboards/${storyboardId}/duplicate`, { method: 'POST', body: { name } });
      const result = await res.json();
      notifications.success($LL.storyboardDuplicateDone());
      closeModal();
      router.route(`${appRoutes.storyboard}/${result.data.id}`);
    } catch {
      notifications.danger($LL.storyboardDuplicateFailed());
      working = false;
    }
  }
</script>

<Modal {closeModal} ariaLabel={$LL.storyboardDuplicateTitle()}>
  <form onsubmit={handleSubmit} class="space-y-4" data-testid="duplicate-modal">
    <h2 class="text-2xl font-rajdhani text-gray-900 dark:text-white">{$LL.storyboardDuplicateTitle()}</h2>
    <p class="text-gray-600 dark:text-gray-300">{$LL.storyboardDuplicateDescription()}</p>
    <div>
      <label for="duplicate-name" class="block font-semibold mb-1 text-gray-700 dark:text-gray-300">
        {$LL.storyboardDuplicateName()}
      </label>
      <TextInput
        id="duplicate-name"
        bind:value={name}
        bind:this={focusInput}
        maxlength={256}
        required
        data-testid="duplicate-name"
      />
    </div>
    <div class="flex justify-end">
      <SolidButton type="submit" disabled={working || name.trim() === ''} testid="duplicate-run">
        {$LL.storyboardDuplicateAction()}
      </SolidButton>
    </div>
  </form>
</Modal>
