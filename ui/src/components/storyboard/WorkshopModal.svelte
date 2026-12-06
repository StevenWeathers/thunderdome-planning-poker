<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { useWorkshop } from './workshop.svelte';

  interface Props {
    sendSocketEvent: (type: string, value: string) => void;
    closeModal: () => void;
  }

  let { sendSocketEvent, closeModal }: Props = $props();

  const workshop = useWorkshop();

  const presets = [1, 3, 5, 10, 15];
  let minutes = $state(5);
  let dots = $state(5);

  const startTimer = (value: number) =>
    sendSocketEvent('start_timer', JSON.stringify({ seconds: Math.round(value * 60) }));

  const section = 'rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30';
  const heading = 'mb-2 text-lg font-bold text-gray-900 dark:text-gray-100';
  const help = 'mb-3 text-sm text-gray-600 dark:text-gray-400';
  const pill =
    'rounded-full border border-gray-300 px-3 py-1 text-sm text-gray-900 dark:text-gray-100 hover:bg-gray-200 dark:border-gray-500 dark:hover:bg-gray-600 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500';
</script>

<Modal {closeModal} widthClasses="w-full md:w-2/3 max-w-2xl" ariaLabel={$LL.storyboardWorkshop()}>
  <div class="flex flex-col gap-5 pt-6" data-testid="workshop-modal">
    <section class={section} aria-labelledby="workshop-timer-heading">
      <h2 id="workshop-timer-heading" class={heading}>{$LL.storyboardWorkshopTimerHeading()}</h2>
      <div class="mb-3 flex flex-wrap gap-2">
        {#each presets as preset (preset)}
          <button type="button" class={pill} onclick={() => startTimer(preset)} data-testid="workshop-timer-preset">
            {$LL.storyboardTimerPreset({ minutes: preset })}
          </button>
        {/each}
      </div>
      <form
        class="flex flex-wrap items-end gap-2"
        onsubmit={event => {
          event.preventDefault();
          startTimer(Number(minutes));
        }}
      >
        <div class="w-32">
          <label class="mb-1 block text-sm text-gray-700 dark:text-gray-300" for="workshopMinutes">{$LL.storyboardTimerMinutes()}</label>
          <TextInput id="workshopMinutes" name="workshopMinutes" type="number" min="1" max="240" bind:value={minutes} />
        </div>
        <SolidButton type="submit" testid="workshop-timer-start">{$LL.storyboardTimerStart()}</SolidButton>
        {#if workshop.remaining !== null}
          <SolidButton type="button" color="gray" onClick={() => sendSocketEvent('stop_timer', '')} testid="workshop-timer-stop-modal">
            {$LL.storyboardTimerStop()}
          </SolidButton>
        {/if}
      </form>
    </section>

    <section class={section} aria-labelledby="workshop-pause-heading">
      <h2 id="workshop-pause-heading" class={heading}>{$LL.storyboardPauseEditing()}</h2>
      <p class={help}>{$LL.storyboardPauseEditingHelp()}</p>
      <label class="inline-flex items-center gap-2 text-gray-800 dark:text-gray-200">
        <input
          type="checkbox"
          checked={workshop.editingPaused}
          onchange={event =>
            sendSocketEvent('set_editing_paused', JSON.stringify({ paused: (event.target as HTMLInputElement).checked }))}
          data-testid="workshop-pause-toggle"
        />
        {$LL.storyboardPauseEditing()}
      </label>
    </section>

    <section class={section} aria-labelledby="workshop-brainstorm-heading">
      <h2 id="workshop-brainstorm-heading" class={heading}>{$LL.storyboardBrainstormMode()}</h2>
      <p class={help}>{$LL.storyboardBrainstormHelp()}</p>
      <div class="flex flex-wrap items-center gap-4">
        <label class="inline-flex items-center gap-2 text-gray-800 dark:text-gray-200">
          <input
            type="checkbox"
            checked={workshop.brainstorm}
            onchange={event =>
              sendSocketEvent('set_brainstorm', JSON.stringify({ enabled: (event.target as HTMLInputElement).checked }))}
            data-testid="workshop-brainstorm-toggle"
          />
          {$LL.storyboardBrainstormMode()}
        </label>
        {#if workshop.hiddenCount > 0}
          <SolidButton type="button" onClick={() => sendSocketEvent('reveal_stories', '')} testid="workshop-brainstorm-reveal">
            {$LL.storyboardRevealStories({ count: workshop.hiddenCount })}
          </SolidButton>
        {/if}
      </div>
    </section>

    <section class={section} aria-labelledby="workshop-dots-heading">
      <h2 id="workshop-dots-heading" class={heading}>{$LL.storyboardDotVotingHeading()}</h2>
      <p class={help}>{$LL.storyboardDotVotingHelp()}</p>
      <form
        class="flex flex-wrap items-end gap-2"
        onsubmit={event => {
          event.preventDefault();
          sendSocketEvent('start_dot_voting', JSON.stringify({ dots: Number(dots) }));
        }}
      >
        <div class="w-32">
          <label class="mb-1 block text-sm text-gray-700 dark:text-gray-300" for="workshopDots">{$LL.storyboardDotsPerPerson()}</label>
          <TextInput id="workshopDots" name="workshopDots" type="number" min="1" max="20" bind:value={dots} />
        </div>
        <SolidButton type="submit" testid="workshop-dots-start">
          {workshop.dotState === 'off' ? $LL.storyboardDotVotingStart() : $LL.storyboardDotVotingRestart()}
        </SolidButton>
        {#if workshop.dotState === 'voting'}
          <SolidButton type="button" color="gray" onClick={() => sendSocketEvent('reveal_dots', '')} testid="workshop-dots-reveal">
            {$LL.storyboardDotVotingReveal()}
          </SolidButton>
        {/if}
        {#if workshop.dotState !== 'off'}
          <SolidButton type="button" color="red" onClick={() => sendSocketEvent('end_dot_voting', '')} testid="workshop-dots-end">
            {$LL.storyboardDotVotingEnd()}
          </SolidButton>
        {/if}
      </form>
    </section>

    <section class={section} aria-labelledby="workshop-share-heading">
      <h2 id="workshop-share-heading" class={heading}>{$LL.storyboardShareView()}</h2>
      <p class={help}>{$LL.storyboardShareViewHelp()}</p>
      <label class="inline-flex items-center gap-2 text-gray-800 dark:text-gray-200">
        <input
          type="checkbox"
          checked={workshop.sharing}
          onchange={event => (workshop.sharing = (event.target as HTMLInputElement).checked)}
          data-testid="workshop-share-toggle"
        />
        {$LL.storyboardShareView()}
      </label>
    </section>
  </div>
</Modal>
