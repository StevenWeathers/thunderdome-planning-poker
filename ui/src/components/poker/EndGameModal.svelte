<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  const allowedReasons = [
    {
      value: 'Completed',
      label: $LL.completed(),
    },
    {
      value: 'Cancelled',
      label: $LL.cancelled(),
    },
  ];

  interface Props {
    toggleModal?: any;
    handleSubmit?: any;
    notifications: NotificationService;
    xfetch: ApiClient;
    votesHidden?: boolean;
    initialReason?: string;
    /** what ending the game now loses */
    warning?: string;
  }

  let {
    toggleModal = () => {},
    handleSubmit = (battle: any) => {},
    notifications,
    xfetch,
    votesHidden = false,
    initialReason = '',
    warning = '',
  }: Props = $props();

  // a game whose votes were never revealed can only be cancelled
  let reasons = $derived(votesHidden ? allowedReasons.filter(r => r.value === 'Cancelled') : allowedReasons);

  // only the starting value, the reason is the user's to change
  // svelte-ignore state_referenced_locally
  let endGameReason = $state(initialReason);
  let submitDisabled = $derived(() => {
    return endGameReason === '';
  });

  let focusInput: any;
  onMount(() => {
    focusInput?.focus();
  });

  const onSubmit = (e: Event) => {
    e.preventDefault();

    handleSubmit({ endGameReason });
  };
</script>

<Modal closeModal={toggleModal} ariaLabel={$LL.modalEditPokerGame()}>
  <form onsubmit={onSubmit} name="createBattle">
    <div class="text-lg font-bold mb-4 dark:text-white">{$LL.endGame()}</div>
    {#if votesHidden}
      <p class="mb-4 text-yellow-800 dark:text-yellow-400" role="alert">{$LL.asyncEndGameWarning()}</p>
    {:else if warning}
      <p class="mb-4 text-yellow-800 dark:text-yellow-400" role="alert">{warning}</p>
    {/if}
    <div class="mb-4">
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2" for="reason">
        {$LL.endGameReason()}
      </label>
      <SelectInput bind:this={focusInput} bind:value={endGameReason} id="endGameReason" name="endGameReason">
        <option value="" disabled>{$LL.endGameReasonPlaceholder()}</option>
        {#each reasons as reason}
          <option value={reason.value}>
            {reason.label}
          </option>
        {/each}
      </SelectInput>
    </div>

    <div class="text-right">
      <SolidButton type="submit" disabled={submitDisabled()}>{$LL.endGame()}</SolidButton>
    </div>
  </form>
</Modal>
