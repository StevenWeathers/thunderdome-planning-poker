<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import PhaseFlowSettings from './PhaseFlowSettings.svelte';
  import AnonymousItemsSetting from './AnonymousItemsSetting.svelte';
  import DiscussionPhaseSetting from './DiscussionPhaseSetting.svelte';
  import { Crown, Lock } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import GenerateCodeButton from '../forms/GenerateCodeButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { createEventDispatcher, onMount } from 'svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    toggleClose?: any;
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId?: any;
    teamId?: any;
    departmentId?: any;
    apiPrefix?: string;
    isEntityAdmin?: boolean;
    retroSettings?: any;
  }

  let {
    toggleClose = () => {},
    xfetch,
    notifications,
    organizationId = null,
    teamId = null,
    departmentId = null,
    apiPrefix = '/api',
    isEntityAdmin = false,
    retroSettings = $bindable({
      id: '',
      maxVotes: 3,
      allowMultipleVotes: false,
      brainstormVisibility: 'visible',
      phaseTimeLimits: { brainstorm: 0, group: 0, vote: 0, discuss: 0, action: 0 },
      phaseAutoAdvance: true,
      allowCumulativeVoting: false,
      anonymousItems: true,
      discussionPhase: true,
      skipPrimeDirective: false,
      templateId: null,
      joinCode: '',
      facilitatorCode: '',
    }),
  }: Props = $props();

  const dispatch = createEventDispatcher();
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
  const maxPhaseTimeLimitMin = 59;

  async function handleSubmit(event: Event) {
    event.preventDefault();
    const method = retroSettings.id !== '' ? 'PUT' : 'POST';

    // hack because of svelte bug where binding to dynamic number input doesn't keep type
    retroSettings.maxVotes = parseInt(`${retroSettings.maxVotes}`, 10);
    const phaseTimeLimits = {
      brainstorm: parseInt(`${retroSettings.phaseTimeLimits.brainstorm}`, 10) || 0,
      group: parseInt(`${retroSettings.phaseTimeLimits.group}`, 10) || 0,
      vote: parseInt(`${retroSettings.phaseTimeLimits.vote}`, 10) || 0,
      discuss: parseInt(`${retroSettings.phaseTimeLimits.discuss}`, 10) || 0,
      action: parseInt(`${retroSettings.phaseTimeLimits.action}`, 10) || 0,
    };
    retroSettings.phaseTimeLimits = phaseTimeLimits;
    if (Object.values(phaseTimeLimits).some(limit => limit > maxPhaseTimeLimitMin || limit < 0)) {
      notifications.danger('Phase Time Limit minutes must be between 0-59');
      return;
    }

    const response = await xfetch(`${apiPrefix}/retro-settings`, {
      method,
      body: retroSettings,
    });
    if (response.ok) {
      const res = await response.json();
      retroSettings = res.data;
      dispatch('updateRetroSettings', { settings: retroSettings });
      notifications.success(`Default retro settings ${method === 'PUT' ? 'updated' : 'created'}`);
      toggleClose();
    } else {
      notifications.danger(`Failed to ${method === 'PUT' ? 'update' : 'create'} default retro settings`);
    }
  }

  let focusInput: any;
  onMount(() => {
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.modalUpdateRetroSettings()}>
  <form onsubmit={handleSubmit} class="mt-6 space-y-6">
    <div>
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="maxVotes">
        {$LL.retroMaxVotesPerUserLabel()}
      </label>
      <div class="control">
        <TextInput
          name="maxVotes"
          bind:value={retroSettings.maxVotes}
          bind:this={focusInput}
          id="maxVotes"
          type="number"
          min="1"
          max="10"
          required
        />
      </div>
    </div>

    <AnonymousItemsSetting bind:checked={retroSettings.anonymousItems} />

    <DiscussionPhaseSetting bind:checked={retroSettings.discussionPhase} />

    <div>
      <Checkbox
        bind:checked={retroSettings.allowCumulativeVoting}
        id="allowCumulativeVoting"
        name="allowCumulativeVoting"
        label={$LL.allowCumulativeVotingLabel()}
      />
    </div>

    <div>
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="brainstormVisibility">
        {$LL.brainstormPhaseFeedbackVisibility()}
      </label>
      <SelectInput
        bind:value={retroSettings.brainstormVisibility}
        id="brainstormVisibility"
        name="brainstormVisibility"
      >
        {#each brainstormVisibilityOptions as item}
          <option value={item.value}>
            {item.label}
          </option>
        {/each}
      </SelectInput>
    </div>

    <PhaseFlowSettings
      bind:phaseTimeLimits={retroSettings.phaseTimeLimits}
      discussion={retroSettings.discussionPhase}
    />

    <div>
      <Checkbox
        bind:checked={retroSettings.phaseAutoAdvance}
        id="phaseAutoAdvance"
        name="phaseAutoAdvance"
        label={$LL.phaseAutoAdvanceLabel()}
      />
      <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.phaseAutoAdvanceHelp()}</p>
    </div>

    <div>
      <Checkbox
        bind:checked={retroSettings.skipPrimeDirective}
        id="skipPrimeDirective"
        name="skipPrimeDirective"
        label={`Skip Prime Directive phase`}
      />
    </div>

    <div>
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="joinCode" id="joinCodeLabel">
        {$LL.joinCodeLabelOptional()}
      </label>
      <div class="control">
        <TextInput
          name="joinCode"
          bind:value={retroSettings.joinCode}
          placeholder={$LL.joinCodePlaceholder()}
          id="joinCode"
          icon={Lock}
        />
      </div>
      <GenerateCodeButton describedBy="joinCodeLabel" onGenerate={code => (retroSettings.joinCode = code)} />
    </div>

    <div>
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="leaderCode" id="leaderCodeLabel">
        {$LL.facilitatorCodeOptional()}
      </label>
      <div class="control">
        <TextInput
          name="leaderCode"
          bind:value={retroSettings.facilitatorCode}
          placeholder={$LL.facilitatorCodePlaceholder()}
          id="leaderCode"
          icon={Crown}
        />
      </div>
      <GenerateCodeButton describedBy="leaderCodeLabel" onGenerate={code => (retroSettings.facilitatorCode = code)} />
    </div>

    <div class="text-right">
      <SolidButton type="submit">Save Settings</SolidButton>
    </div>
  </form>
</Modal>
