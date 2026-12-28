<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import GenerateCodeButton from '../forms/GenerateCodeButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import PhaseFlowSettings from './PhaseFlowSettings.svelte';
  import AnonymousItemsSetting from './AnonymousItemsSetting.svelte';
  import DiscussionPhaseSetting from './DiscussionPhaseSetting.svelte';
  import SprintPicker from './SprintPicker.svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RetroPhaseLimits } from '../../types/retro';
  import type { SprintChoice } from '../../types/sprint';
  import { Crown, Lock } from '@lucide/svelte';
  import { onMount, untrack } from 'svelte';

  interface Props {
    toggleEditRetro?: any;
    handleRetroEdit?: any;
    retroName?: string;
    joinCode?: string;
    facilitatorCode?: string;
    maxVotes?: string;
    brainstormVisibility?: string;
    phaseAutoAdvance?: boolean;
    phaseTimeLimits?: RetroPhaseLimits;
    allowCumulativeVoting?: boolean;
    hideVotesDuringVoting?: boolean;
    anonymousItems?: boolean;
    discussionPhase?: boolean;
    // the phase the retro is in, a retro keeps its discussion while it is in it
    phase?: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    teamId?: string;
    /** the sprint the retro is of, when the user may see it */
    sprint?: SprintChoice;
  }

  let {
    toggleEditRetro = () => {},
    handleRetroEdit = () => {},
    retroName = $bindable(''),
    joinCode = $bindable(''),
    facilitatorCode = $bindable(''),
    maxVotes = $bindable('3'),
    brainstormVisibility = $bindable('visible'),
    phaseAutoAdvance = $bindable(true),
    hideVotesDuringVoting = $bindable(false),
    anonymousItems = $bindable(false),
    discussionPhase = $bindable(true),
    phase = '',
    phaseTimeLimits = { brainstorm: 0, group: 0, vote: 0, discuss: 0, action: 0 },
    allowCumulativeVoting = $bindable(false),
    xfetch,
    notifications,
    teamId = '',
    sprint,
  }: Props = $props();

  let sprintId = $state(untrack(() => sprint?.id ?? ''));
  const openedSprintId = untrack(() => sprint?.id ?? '');

  // edited on a copy so closing the form leaves the retro as it was
  let limits = $state(untrack(() => ({ ...phaseTimeLimits })));

  const brainstormVisibilityOptions = [
    {
      label: $LL.brainstormVisibilityLabelVisible(),
      value: 'visible',
    },
    {
      label: $LL.brainstormVisibilityLabelHidden(),
      value: 'hidden',
    },
  ];

  function saveRetro(e: Event) {
    e.preventDefault();

    const retro = {
      retroName,
      joinCode,
      facilitatorCode,
      maxVotes: parseInt(maxVotes, 10),
      brainstormVisibility,
      phase_auto_advance: phaseAutoAdvance,
      hideVotesDuringVoting,
      anonymousItems,
      discussionPhase,
      phaseTimeLimits: {
        brainstorm: parseInt(`${limits.brainstorm}`, 10) || 0,
        group: parseInt(`${limits.group}`, 10) || 0,
        vote: parseInt(`${limits.vote}`, 10) || 0,
        discuss: parseInt(`${limits.discuss}`, 10) || 0,
        action: parseInt(`${limits.action}`, 10) || 0,
      },
      allowCumulativeVoting,
    };

    // the sprint is only sent when it was changed here, so one that can't be seen is left alone
    handleRetroEdit({ ...retro, ...(sprintId === openedSprintId ? {} : { sprintId }) });
  }

  let focusInput: any;
  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleEditRetro} widthClasses="md:w-2/3 lg:w-3/5 xl:w-1/2" ariaLabel={$LL.modalEditRetro()}>
  <form onsubmit={saveRetro} name="createRetro">
    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="retroName">
        {$LL.retroName()}
      </label>
      <div class="control">
        <TextInput
          name="retroName"
          bind:value={retroName}
          bind:this={focusInput}
          placeholder={$LL.retroNamePlaceholder()}
          id="retroName"
          required
        />
      </div>
    </div>

    <SprintPicker bind:value={sprintId} current={sprint} {teamId} {xfetch} {notifications} />

    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="joinCode" id="joinCodeLabel">
        {$LL.passCode()}
      </label>
      <div class="control">
        <TextInput
          name="joinCode"
          bind:value={joinCode}
          placeholder={$LL.optionalPasscodePlaceholder()}
          id="joinCode"
          icon={Lock}
        />
      </div>
      <GenerateCodeButton describedBy="joinCodeLabel" onGenerate={code => (joinCode = code)} />
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="facilitatorCode" id="facilitatorCodeLabel">
        {$LL.facilitatorCodeOptional()}
      </label>
      <div class="control">
        <TextInput
          name="facilitatorCode"
          bind:value={facilitatorCode}
          placeholder={$LL.facilitatorCodePlaceholder()}
          id="facilitatorCode"
          icon={Crown}
        />
      </div>
      <GenerateCodeButton describedBy="facilitatorCodeLabel" onGenerate={code => (facilitatorCode = code)} />
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="maxVotes">
        {$LL.retroMaxVotesPerUserLabel()}
      </label>
      <div class="control">
        <TextInput name="retroName" bind:value={maxVotes} id="maxVotes" type="number" min="1" max="10" required />
      </div>
    </div>
    <div class="mb-4">
      <AnonymousItemsSetting bind:checked={anonymousItems} />
    </div>

    <div class="mb-4">
      <DiscussionPhaseSetting bind:checked={discussionPhase} disabled={phase === 'discuss'} />
    </div>

    <PhaseFlowSettings bind:phaseTimeLimits={limits} discussion={discussionPhase} />
    />

    <div class="mb-4">
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="brainstormVisibility">
        {$LL.brainstormPhaseFeedbackVisibility()}
      </label>
      <SelectInput bind:value={brainstormVisibility} id="brainstormVisibility" name="brainstormVisibility">
        {#each brainstormVisibilityOptions as item}
          <option value={item.value}>
            {item.label}
          </option>
        {/each}
      </SelectInput>
    </div>

    <div class="mb-4">
      <Checkbox
        bind:checked={phaseAutoAdvance}
        id="phaseAutoAdvance"
        name="phaseAutoAdvance"
        label={$LL.phaseAutoAdvanceLabel()}
      />
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.phaseAutoAdvanceHelp()}</p>
    </div>

    <div class="mb-4">
      <Checkbox
        bind:checked={allowCumulativeVoting}
        id="allowCumulativeVoting"
        name="allowCumulativeVoting"
        label={$LL.allowCumulativeVotingLabel()}
      />
    </div>

    <div class="mb-4">
      <Checkbox
        bind:checked={hideVotesDuringVoting}
        id="hideVotesDuringVoting"
        name="hideVotesDuringVoting"
        label={`Hide Votes During Voting Phase`}
      />
    </div>

    <div class="text-right">
      <SolidButton type="submit">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
