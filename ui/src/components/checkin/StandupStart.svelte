<script lang="ts">
  import { Users } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    disabled?: boolean;
    onStart: (timerSeconds: number) => void;
  }

  let { disabled = false, onStart }: Props = $props();

  let open = $state(false);
  let minutes = $state(2);

  function start(event: SubmitEvent) {
    event.preventDefault();
    open = false;
    onStart(minutes * 60);
  }
</script>

<button
  type="button"
  class="inline-flex items-center gap-2 rounded-full border border-emerald-300 bg-emerald-50 px-3 py-2 text-sm font-semibold text-emerald-800 hover:bg-emerald-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-500 disabled:cursor-not-allowed disabled:opacity-50 dark:border-emerald-500/40 dark:bg-emerald-500/10 dark:text-emerald-100 dark:hover:bg-emerald-500/20"
  aria-haspopup="dialog"
  data-testid="standup-start"
  {disabled}
  onclick={() => (open = true)}
>
  <Users class="h-4 w-4" aria-hidden="true" />
  {$LL.standupStart()}
</button>

{#if open}
  <Modal closeModal={() => (open = false)} ariaLabel={$LL.standupStart()}>
    <h2 class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">{$LL.standupStart()}</h2>
    <p class="mb-4 text-sm text-gray-600 dark:text-gray-400">{$LL.standupDescription()}</p>

    <form onsubmit={start} class="space-y-4">
      <div>
        <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="standup-timer">
          {$LL.standupTimer()}
        </label>
        <select
          id="standup-timer"
          class="rounded border-2 border-gray-300 bg-white px-3 py-2 text-gray-800 dark:border-gray-600 dark:bg-gray-900 dark:text-gray-200"
          bind:value={minutes}
        >
          <option value={0}>{$LL.standupTimerOff()}</option>
          {#each [1, 2, 3, 5] as option (option)}
            <option value={option}>{$LL.standupTimerMinutes({ minutes: option })}</option>
          {/each}
        </select>
      </div>

      <SolidButton type="submit" testid="standup-begin">{$LL.standupStart()}</SolidButton>
    </form>
  </Modal>
{/if}
