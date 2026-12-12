<script lang="ts">
  import { run } from 'svelte/legacy';

  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { getNextStory } from './storyProgress';

  interface Props {
    sendSocketEvent?: any;
    planId?: string;
    points?: any;
    votingLocked?: boolean;
    highestVote?: string;
    plans?: Array<{ id: string; points: string; active?: boolean; skipped?: boolean }>;
  }

  let {
    sendSocketEvent = () => {},
    planId = '',
    points = [],
    votingLocked = true,
    highestVote = '',
    plans = [],
  }: Props = $props();

  let nextStory = $derived(getNextStory(plans, planId));
  let startNext = false;

  let customPointValue = $state(false);
  let pointsSelect: SelectInput | undefined = $state();
  let form: HTMLFormElement | undefined = $state();

  export function focusFinalPoints() {
    pointsSelect?.focus();
  }

  // Enter saves from the points field, which a select doesn't do on its own
  function saveOnEnter(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault();
      form?.requestSubmit();
    }
  }

  let planPoints = $state('');
  run(() => {
    planPoints = highestVote;
  });
  let customPlanPoints = $state('');
  let rationale = $state('');

  const toggleCustomPointValue = () => {
    if (planPoints === 'CUSTOM') {
      customPointValue = true;
    } else {
      customPointValue = false;
    }
  };

  const endPlanVoting = () => {
    sendSocketEvent('end_voting', planId);
  };

  const skipPlan = () => {
    sendSocketEvent('skip_plan', planId);
  };

  const restartVoting = () => {
    sendSocketEvent('activate_plan', planId);
  };

  function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    const nextId = startNext ? nextStory?.id : undefined;
    startNext = false;

    sendSocketEvent(
      'finalize_plan',
      JSON.stringify({
        planId,
        planPoints: customPlanPoints === '' ? planPoints : customPlanPoints,
        rationale: rationale.trim(),
      }),
    );
    if (nextId) {
      // the socket delivers events in order, so the save lands before the next story activates
      sendSocketEvent('activate_plan', nextId);
    }

    planPoints = '';
    customPlanPoints = '';
    rationale = '';
    toggleCustomPointValue();
  }
</script>

{#if planId != ''}
  <div
    class="mb-4 rounded-lg bg-white dark:bg-gray-800 shadow-lg p-4 lg:mb-6"
    data-testId="votingControls"
  >
    <div class="flex flex-wrap items-center gap-2">
      <SolidButton
        color="blue"
        onClick={skipPlan}
        testid="voting-skip"
        options={{ 'aria-keyshortcuts': 's', title: `${$LL.planSkip()} (s)` }}
      >
        {$LL.planSkip()}
      </SolidButton>
      {#if !votingLocked}
        <SolidButton
          onClick={endPlanVoting}
          testid="voting-finish"
          options={{ 'aria-keyshortcuts': 'r', title: `${$LL.votingFinish()} (r)` }}
        >
          {$LL.votingFinish()}
        </SolidButton>
      {:else}
        <SolidButton
          color="blue"
          onClick={restartVoting}
          testid="voting-restart"
          options={{ 'aria-keyshortcuts': 'v', title: `${$LL.votingRestart()} (v)` }}
        >
          {$LL.votingRestart()}
        </SolidButton>
      {/if}
    </div>
    {#if votingLocked}
      <form bind:this={form} onsubmit={handleSubmit} name="savePlanPoints" class="mt-4">
        <legend class="text-xl mb-2 font-semibold leading-tight dark:text-gray-300">
          {$LL.finalPoints()}
        </legend>
        {#if highestVote !== ''}
          <p class="mb-2 text-sm text-gray-600 dark:text-gray-400" data-testid="voting-suggested">
            {$LL.suggestedFinalPoints({ points: highestVote })}
          </p>
        {/if}
        <div class="flex flex-wrap items-start gap-2">
          <div class="w-40">
            <SelectInput
              bind:this={pointsSelect}
              name="planPoints"
              bind:value={planPoints}
              onchange={toggleCustomPointValue}
              onkeydown={saveOnEnter}
              aria-keyshortcuts="f"
              required
            >
              <option value="" disabled>
                {$LL.points()}
              </option>
              {#each points as point}
                <option value={point}>{point}</option>
              {/each}
              <option value="CUSTOM">{$LL.custom()}</option>
            </SelectInput>
            {#if customPointValue}
              <TextInput
                name="customPlanPoints"
                bind:value={customPlanPoints}
                placeholder={$LL.customPointValuePlaceholder()}
                id="customPlanPoints"
                class="mt-2"
              />
            {/if}
          </div>
          <div class="min-w-48 flex-1">
            <TextInput
              name="rationale"
              bind:value={rationale}
              placeholder={$LL.pokerFinalRationale()}
              aria-label={$LL.pokerFinalRationale()}
              id="finalRationale"
              maxlength={500}
              onkeydown={saveOnEnter}
            />
          </div>
          <div class="flex gap-2">
            <SolidButton additionalClasses="h-full" type="submit" testid="voting-save">
              {$LL.save()}
            </SolidButton>
            {#if nextStory}
              <SolidButton
                color="blue"
                additionalClasses="h-full"
                type="submit"
                onClick={() => (startNext = true)}
                testid="voting-save-next"
              >
                {$LL.saveAndStartNext()}
              </SolidButton>
            {/if}
          </div>
        </div>
      </form>
    {/if}
  </div>
{/if}
